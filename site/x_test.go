package site

import (
	"strings"
	"testing"
)

func TestXURLs(t *testing.T) {
	const ask = "https://publish.x.com/oembed?dnt=1&omit_script=1&url="
	for raw, want := range map[string]string{
		"https://x.com/jack/status/20":                      ask + "https%3A%2F%2Fx.com%2Fjack%2Fstatus%2F20",
		"https://www.x.com/jack/status/20?s=46&t=abc":       ask + "https%3A%2F%2Fx.com%2Fjack%2Fstatus%2F20",
		"https://twitter.com/jack/statuses/20/photo/1":      ask + "https%3A%2F%2Fx.com%2Fjack%2Fstatus%2F20",
		"https://mobile.twitter.com/jack/status/20#replies": ask + "https%3A%2F%2Fx.com%2Fjack%2Fstatus%2F20",
		"https://x.com/i/web/status/20":                     ask + "https%3A%2F%2Fx.com%2Fi%2Fstatus%2F20",
		"https://x.com/jack":                                "",
		"https://x.com/jack/status/abc":                     "",
		"https://x.com/i/spaces/20":                         "",
		"https://notx.com/jack/status/20":                   "",
		"https://x.com.example.com/jack/status/20":          "",
	} {
		r := ForURL(raw)
		if (r != nil) != (want != "") {
			t.Errorf("ForURL(%s) = %v", raw, r != nil)
			continue
		}
		if r == nil {
			continue
		}
		var asked []string
		_, _ = r.Read(t.Context(), fakeGet(nil, &asked))
		if r.Name != "X oEmbed API" || len(asked) != 1 || asked[0] != want {
			t.Errorf("ForURL(%s): %s asked %v, want %s", raw, r.Name, asked, want)
		}
	}
}

func TestX(t *testing.T) {
	const ask = "https://publish.x.com/oembed?dnt=1&omit_script=1&url=https%3A%2F%2Fx.com%2Fada%2Fstatus%2F20"
	var asked []string
	read := func(body string) (string, error) {
		return ForURL("https://x.com/ada/status/20").Read(t.Context(), fakeGet(map[string]string{ask: body}, &asked))
	}
	md, err := read(`{"url":"https:\/\/x.com\/ada\/status\/20","author_name":"Ada <b>L<\/b>","html":"\u003Cblockquote class=\"twitter-tweet\"\u003E\u003Cp lang=\"en\"\u003EThe orchard opens in May.\u003Cbr\u003E\u003Cbr\u003EIt&#39;s free \u003Ca href=\"https:\/\/t.co\/x1\"\u003Epic.twitter.com\/x1\u003C\/a\u003E\u003C\/p\u003E&mdash; Ada (@ada) \u003Ca href=\"https:\/\/x.com\/ada\/status\/20?ref_src=twsrc%5Etfw\"\u003EMarch 21, 2026\u003C\/a\u003E\u003C\/blockquote\u003E\n\n"}`)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"The orchard opens in May.", "It's free [pic.twitter.com/x1](https://t.co/x1)", "Ada (@ada)", "March 21, 2026", "Replies, counts and the rest of a long post are not included."} {
		if !strings.Contains(md, want) {
			t.Errorf("lacks %q:\n%s", want, md)
		}
	}
	for _, body := range []string{`{"html":""}`, `<html>`} {
		if md, err := read(body); err == nil {
			t.Errorf("%s: read as %q", body, md)
		}
	}
}
