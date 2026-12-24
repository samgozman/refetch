package fetch

import (
	"bytes"
	"context"
	"net/url"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// previewAgents are what Slack and iMessage call themselves when they fetch
// a link for its preview. Sites that block browsers they do not trust serve
// one, the other or both (Dec 2026: 5 of 15 blocked sites, Glassdoor only
// the first and eBay only the second).
var previewAgents = []string{
	"Slackbot-LinkExpanding 1.0 (+https://api.slack.com/robots)",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_11_1) AppleWebKit/601.2.4 (KHTML, like Gecko) Version/9.0.1 Safari/601.2.4 facebookexternalhit/1.1 Facebot Twitterbot/1.0",
}

// Preview fetches rawURL as a chat app does to preview a link, for a page
// that Get was kept from. A preview of only a title counts as refused.
func (f *Fetcher) Preview(ctx context.Context, rawURL string) (Page, error) {
	if _, err := parseURL(rawURL); err != nil {
		return Page{}, err
	}
	var p Page
	err := f.disallowed(ctx, &p, rawURL)
	if err != nil {
		return p, err
	}
	get := f.preview
	if get == nil {
		get = func(ctx context.Context, u, agent string) (reply, error) {
			return plainGet(ctx, u, agent, f.timeout(), false)
		}
	}
	for _, agent := range previewAgents {
		err = f.tryWith(ctx, &p, ClientPreview, func(ctx context.Context, u string) (reply, error) { return get(ctx, u, agent) }, rawURL)
		if err == nil || ctx.Err() != nil {
			break
		}
	}
	return p, err
}

// MarkdownLink is the address of the Markdown version an HTML page names in
// a <link rel="alternate" type="text/markdown">, as docs sites do, or "".
// Only one on the page's own scheme and host counts, and not llms.txt, which
// is about the whole site.
func MarkdownLink(body []byte, contentType, pageURL string) string {
	page, err := url.Parse(pageURL)
	if err != nil || !isHTML(body, contentType) || !bytes.Contains(body, []byte("text/markdown")) {
		return ""
	}
	doc, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return ""
	}
	base := baseOf(doc, page)
	for n := range doc.Descendants() {
		if n.DataAtom != atom.Link || attr(n, "type") != "text/markdown" || attr(n, "href") == "" ||
			!strings.Contains(" "+strings.ToLower(attr(n, "rel"))+" ", " alternate ") {
			continue
		}
		u, err := base.Parse(attr(n, "href"))
		if err == nil && u.Scheme == page.Scheme && u.Host == page.Host && !strings.HasSuffix(u.Path, "/llms.txt") && len(u.String()) <= maxLinkLen {
			return u.String()
		}
	}
	return ""
}
