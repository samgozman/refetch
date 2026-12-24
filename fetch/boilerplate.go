package fetch

import (
	"slices"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// furniture are class and id names of site navigation, banners, footers,
// sidebars, ads and cookie notices, matched whole: "ad" is not "add-to-cart".
var furniture = map[string]bool{
	"header": true, "site-header": true, "footer": true, "site-footer": true, "navbar": true, "nav": true,
	"navigation": true, "menu": true, "sidebar": true, "aside": true, "breadcrumb": true, "breadcrumbs": true,
	"modal": true, "popup": true, "overlay": true, "ad": true, "ads": true, "advert": true, "advertisement": true,
	"social": true, "social-links": true, "social-media": true, "share": true, "sharing": true, "widget": true,
	"cookie": true, "cookies": true, "cookie-banner": true, "cookie-consent": true, "cookie-notice": true,
	"lang-selector": true, "language": true, "language-selector": true, "skip-link": true,
}

// pageRoles are ARIA landmarks that hold the site's furniture.
var pageRoles = map[string]bool{"banner": true, "navigation": true, "contentinfo": true, "complementary": true}

// markBoilerplate fills drop with the site's furniture under n and reports
// whether n is or holds the content: <main>, <article>, role="main", an
// element named main, or the <h1>. Furniture that holds the content stays,
// and so does a <header> or <footer> inside an article, which is the
// article's own byline or notes.
func (m *markdown) markBoilerplate(n *html.Node, inArticle bool, depth int) bool {
	if n.Type != html.ElementNode && n.Type != html.DocumentNode || skipped(n) || hidden(n) || depth > maxDepth {
		return false
	}
	content := n.DataAtom == atom.Main || n.DataAtom == atom.Article || n.DataAtom == atom.H1 ||
		attr(n, "role") == "main" || strings.EqualFold(attr(n, "id"), "main")
	inner := inArticle || n.DataAtom == atom.Main || n.DataAtom == atom.Article
	holds := false
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		holds = m.markBoilerplate(c, inner, depth+1) || holds
	}
	if !content && !holds && isFurniture(n, inArticle) {
		m.drop[n] = true
	}
	return content || holds
}

func isFurniture(n *html.Node, inArticle bool) bool {
	switch n.DataAtom {
	case atom.Nav:
		return true
	case atom.Aside:
		return !inArticle || !asideContent(n)
	case atom.Header, atom.Footer:
		return !inArticle
	case atom.Html, atom.Body:
		return false
	case atom.A: // "Skip to content": a keyboard shortcut to the content, not part of it
		return strings.HasPrefix(attr(n, "href"), "#") && strings.HasPrefix(strings.ToLower(textPrefix(n, 16)), "skip to")
	default:
	}
	if role := attr(n, "role"); pageRoles[role] {
		return !inArticle || role == "navigation" || role == "complementary"
	}
	if strings.Contains(strings.ToLower(attr(n, "aria-label")), "cookie") {
		return true
	}
	names := append(strings.Fields(attr(n, "class")), attr(n, "id"))
	for _, name := range names {
		name = strings.ToLower(name)
		if furniture[name] && (!inArticle || !articleOwn[name]) {
			return true
		}
	}
	return false
}

// calloutNames are classes and labels docs sites give a note set off from
// the text around it.
var calloutNames = []string{"note", "tip", "caution", "warning", "danger", "important", "callout", "admonition"}

// Limits of asideContent: the least text that reads as prose, and the
// elements looked at.
const (
	minAsideProse = 80
	maxAsideNodes = 2000
)

// asideContent reports whether an <aside> inside the content is part of it,
// as docs sites write callouts and code samples, rather than related links
// or a signup form: it is named a callout, holds code, or is prose, with no
// form and under a third of its text in links.
func asideContent(n *html.Node) bool {
	if attr(n, "role") == "note" {
		return true
	}
	for name := range strings.FieldsSeq(strings.ToLower(attr(n, "class") + " " + attr(n, "aria-label"))) {
		if slices.Contains(calloutNames, name) {
			return true
		}
	}
	text, linked, seen := 0, 0, 0
	for d := range n.Descendants() {
		seen++
		if seen > maxAsideNodes {
			break
		}
		switch {
		case d.DataAtom == atom.Pre:
			return true
		case d.DataAtom == atom.Form:
			return false
		case d.Type == html.TextNode && !skipped(d.Parent):
			size := len(oneLineText(d.Data))
			text += size
			if d.Parent.DataAtom == atom.A || d.Parent.Parent != nil && d.Parent.Parent.DataAtom == atom.A {
				linked += size
			}
		}
	}
	return text >= minAsideProse && linked*3 < text
}

// articleOwn are furniture names that, inside an article, are the
// article's own header or footer.
var articleOwn = map[string]bool{"header": true, "footer": true}

// textPrefix is about the first n bytes of an element's text, leading space
// left out, read without walking the rest of it.
func textPrefix(n *html.Node, size int) string {
	var b strings.Builder
	for d := n.FirstChild; d != nil && b.Len() < size; {
		if d.Type == html.TextNode {
			t := d.Data
			if b.Len() == 0 {
				t = strings.TrimLeft(t, " \t\n\r")
			}
			b.WriteString(t[:min(len(t), size-b.Len())])
		}
		if d.FirstChild != nil && d.Type == html.ElementNode {
			d = d.FirstChild
			continue
		}
		for d != n && d.NextSibling == nil {
			d = d.Parent
		}
		if d == n {
			break
		}
		d = d.NextSibling
	}
	return b.String()
}
