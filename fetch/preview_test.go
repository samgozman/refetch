package fetch

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

func TestPreview(t *testing.T) {
	const u = "https://shop.example.com/shoes"
	full := "<html><body><h1>Shoes</h1><p>" + strings.Repeat("Every pair of shoes in the shop, with its price. ", 10) + "</p></body></html>"
	for name, tc := range map[string]struct {
		slack, message page
		want           []string
		ok             bool
	}{
		"the first is served":  {page{status: 200, body: full}, page{status: 200, body: full}, []string{OutcomeOK}, true},
		"the second is served": {page{status: 403, body: "denied"}, page{status: 200, body: full}, []string{OutcomeRefused, OutcomeOK}, true},
		"neither":              {page{status: 403, body: "denied"}, page{status: 403, body: "denied"}, []string{OutcomeRefused, OutcomeRefused}, false},
		"a title and no page":  {page{status: 200, body: "<title>Shoes</title>"}, page{status: 200, body: "<title>Shoes</title><h1>Shoes</h1>"}, []string{OutcomeRefused, OutcomeRefused}, false},
	} {
		var agents []string
		f := &Fetcher{preview: func(_ context.Context, url, agent string) (reply, error) {
			agents = append(agents, agent)
			p := tc.message
			if strings.HasPrefix(agent, "Slackbot-LinkExpanding ") {
				p = tc.slack
			}
			return reply{p.status, []byte(p.body), "text/html", "", url}, nil
		}}
		p, err := f.Preview(t.Context(), u)
		var got []string
		for _, a := range p.Attempts {
			got = append(got, a.Outcome)
			if a.Client != ClientPreview {
				t.Errorf("%s: client %s", name, a.Client)
			}
		}
		if strings.Join(got, " ") != strings.Join(tc.want, " ") || (err == nil) != tc.ok || len(agents) != len(tc.want) {
			t.Errorf("%s: %v, err %v, agents %q", name, got, err, agents)
		}
		if tc.ok && !strings.Contains(string(p.Body), "Every pair") {
			t.Errorf("%s: body %.80q", name, p.Body)
		}
	}
	f := &Fetcher{RespectRobots: true, plain: fake(map[string]page{"https://shop.example.com/robots.txt": {status: http.StatusOK, body: "User-agent: *\nDisallow: /"}}, nil)}
	if p, err := f.Preview(t.Context(), u); err == nil || p.Last.Outcome != OutcomeDisallowed {
		t.Errorf("robots.txt: %v, %+v", err, p.Last)
	}
}

func TestMarkdownLink(t *testing.T) {
	const page = "https://docs.example.com/guide/start?x=1"
	for tag, want := range map[string]string{
		`<link rel="alternate" type="text/markdown" href="/guide/start.md">`:                             "https://docs.example.com/guide/start.md",
		`<link type="text/markdown" title="LLM" rel="alternate nofollow" href="start.md">`:               "https://docs.example.com/guide/start.md",
		`<link rel="alternate" type="text/markdown" href="https://www.docs.example.com/guide/start.md">`: "",
		`<link rel="alternate" type="text/markdown" href="https://evil.example.net/x.md">`:               "",
		`<link rel="alternate" type="text/markdown" href="http://docs.example.com/guide/start.md">`:      "",
		`<link rel="alternate" type="text/markdown" href="/llms.txt">`:                                   "",
		`<link rel="alternate" type="application/rss+xml" href="/feed.xml">`:                             "",
		`<link rel="stylesheet" type="text/markdown" href="/a.md">`:                                      "",
		`<link rel="alternate" type="text/markdown">`:                                                    "",
	} {
		if got := MarkdownLink([]byte("<html><head><title>x</title>"+tag+"</head><body><p>hi</p></body></html>"), "text/html", page); got != want {
			t.Errorf("%s: %q, want %q", tag, got, want)
		}
	}
	if got := MarkdownLink([]byte(`Docs sites add <link rel="alternate" type="text/markdown" href="/a.md"> to a page.`), "text/plain", page); got != "" {
		t.Errorf("plain text has no links: %q", got)
	}
}

func TestServedMarkdownLinks(t *testing.T) {
	md := "See [the guide](/guide/setup), [next](./next.md#top \"Next\"), [top](#top), ![logo](/logo.png) and [the API](https://api.example.com/).\n" +
		"[Run](javascript:alert(1)) [open](data:text/html,x) [mail](mailto:a@example.com) <a href=\"javascript:x()\">y</a>\n" +
		"```md\n[kept](/as/written)\n```\n[ref]: /guide/ref\n"
	want := "See [the guide](https://docs.example.com/guide/setup), [next](https://docs.example.com/v2/next.md#top \"Next\"), [top](#top), ![logo](https://docs.example.com/logo.png) and [the API](https://api.example.com/).\n" +
		"[Run]() [open]() [mail](mailto:a@example.com) <a href=\"\">y</a>\n" +
		"```md\n[kept](/as/written)\n```\n[ref]: https://docs.example.com/guide/ref\n"
	if got := ServedMarkdown([]byte(md), "https://docs.example.com/v2/start.md"); string(got) != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}
