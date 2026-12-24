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

func TestServedMarkdownLinkEvasions(t *testing.T) {
	const from = "https://docs.example.com/v2/start.md"
	for in, want := range map[string]string{
		"[a](https://good.example@evil.example/x)":                  "[a](https://evil.example/x)",
		"[a](https://docs.example.com/x?utm_source=llm&p=1)":        "[a](https://docs.example.com/x?p=1)",
		"[a](/" + strings.Repeat("x", maxLinkLen) + ")":             "[a]()",
		"<A HREF = 'JavaScript:x()'>a</A>":                          "<A HREF = ''>a</A>",
		"<form action=javascript:x()>":                              "<form action=>",
		"<javascript:alert(1)> <https://ok.example/a>":              "<> <https://ok.example/a>",
		"[a](\n  javascript:alert(1))":                              "[a](\n  )",
		"[a](&#106;avascript:alert(1)) [b](javascript&colon;x)":     "[a]() [b]()",
		"> [r]:javascript:x()":                                      "> [r]:",
		"- [r]: /guide":                                             "- [r]: https://docs.example.com/guide",
		`<a href=" javascript:x()">a</a>`:                           `<a href=" ">a</a>`,
		"1. [r]: javascript:x()":                                    "1. [r]: ",
		"[Note]: see below. [^1]: A footnote/aside.":                "[Note]: see below. [^1]: A footnote/aside.",
		"``` a`b\n[a](javascript:x())\n":                            "``` a`b\n[a]()\n",
		"```\n``` no\n[a](/kept)\n```\n[a](/b)\n":                   "```\n``` no\n[a](/kept)\n```\n[a](https://docs.example.com/b)\n",
		"````\n```\n[a](/kept)\n````\n":                             "````\n```\n[a](/kept)\n````\n",
		"1. Run\n\n    ```html\n    <a href=\"/about\">\n    ```\n": "1. Run\n\n    ```html\n    <a href=\"/about\">\n    ```\n",
		"text\n\n    ```\n\n[a](javascript:x())\n":                  "text\n\n    ```\n\n[a]()\n",
	} {
		if got := string(ServedMarkdown([]byte(in), from)); got != want {
			t.Errorf("%.70q\n got %.90q\nwant %.90q", in, got, want)
		}
	}
	long := "https://docs.example.com/" + strings.Repeat("d", 400) + "/"
	if got := ServedMarkdown([]byte(strings.Repeat("[](a)", 80_000)), long); len(got) > MaxBytes {
		t.Errorf("400 KB of links grew to %d bytes", len(got))
	}
	tag := `<link rel="alternate" type="text/markdown" href="/` + strings.Repeat("a", maxLinkLen) + `.md">`
	if got := MarkdownLink([]byte("<html><head>"+tag+"</head></html>"), "text/html", from); got != "" {
		t.Errorf("an overlong address: %.60q", got)
	}
}
