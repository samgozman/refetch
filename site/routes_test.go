package site

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
)

func TestGitHubFile(t *testing.T) {
	const raw = "https://github.com/ada/tools/raw/main/cmd/run.go"
	for u, want := range map[string]string{
		"https://github.com/ada/tools/blob/main/cmd/run.go":             raw,
		"https://github.com/ada/tools/blob/main/cmd/run.go?plain=1#L10": raw,
		"https://www.github.com/ada/tools/blob/feat/x/README.md":        "https://github.com/ada/tools/raw/feat/x/README.md",
		"https://github.com/ada/tools/tree/main/cmd":                    "",
		"https://github.com/ada/tools/blob/main":                        "",
		"https://gist.github.com/ada/tools/blob/main/a.go":              "",
		"https://github.com/ada/tools/issues/1":                         "",
	} {
		r := ForURL(u)
		if (r != nil) != (want != "") {
			t.Errorf("ForURL(%s) = %v", u, r != nil)
			continue
		}
		if r == nil {
			continue
		}
		var asked []string
		_, _ = r.Read(t.Context(), fakeGet(nil, &asked))
		if r.Name != "GitHub raw file" || len(asked) != 1 || asked[0] != want {
			t.Errorf("ForURL(%s): %s asked %v", u, r.Name, asked)
		}
	}
	var asked []string
	code := "package main\n\n// Use ``` for a block.\nfunc main() {}\n"
	md, err := ForURL("https://github.com/ada/tools/blob/main/cmd/run.go").Read(t.Context(), fakeGet(map[string]string{raw: code}, &asked))
	if err != nil || md != "# cmd/run.go\n\n````go\n"+code+"````" {
		t.Errorf("err %v:\n%s", err, md)
	}
	const doc = "https://github.com/ada/tools/raw/main/docs/Guide.MD"
	md, err = ForURL("https://github.com/ada/tools/blob/main/docs/Guide.MD").Read(t.Context(), fakeGet(map[string]string{doc: "# Guide\n\nText.\n"}, &asked))
	if err != nil || md != "# Guide\n\nText." {
		t.Errorf("a Markdown file is its own text: %v\n%s", err, md)
	}
}

func TestHackerNews(t *testing.T) {
	const api = "https://hn.algolia.com/api/v1/items/8863"
	for u, want := range map[string]bool{
		"https://news.ycombinator.com/item?id=8863":          true,
		"https://news.ycombinator.com/item?id=8863&p=2":      true,
		"https://news.ycombinator.com/item?id=x":             false,
		"https://news.ycombinator.com/":                      false,
		"https://news.ycombinator.com/user?id=8863":          false,
		"https://news.ycombinator.com.example.com/item?id=1": false,
	} {
		if got := ForURL(u) != nil; got != want {
			t.Errorf("ForURL(%s) = %v", u, got)
		}
	}
	thread := `{"id":8863,"type":"story","title":"My YC app: Dropbox","url":"http://www.getdropbox.com/u/2/screencast.html","author":"dhouston","points":104,
		"created_at":"2007-04-04T19:16:40.000Z","text":null,"children":[
		{"author":"BrandonM","created_at":"2007-04-05T15:16:54.000Z","text":"<p>I have a few qualms:</p><p>1. You can build it <i>yourself</i> with <a href=\"http://curl.se/\">curl</a>.</p>","children":[
			{"author":"dhouston","created_at":"2007-04-05T16:49:00.000Z","text":"We&#x27;re in a similar space.","children":[]}]},
		{"author":null,"text":null,"children":[{"author":"ada","created_at":"2007-04-06T01:00:00.000Z","text":"Under a deleted comment.","children":[]}]}]}`
	var asked []string
	md, err := ForURL("https://news.ycombinator.com/item?id=8863").Read(t.Context(), fakeGet(map[string]string{api: thread}, &asked))
	if err != nil || len(asked) != 1 {
		t.Fatal(err, asked)
	}
	for _, want := range []string{
		"# My YC app: Dropbox\n\nhttp://www.getdropbox.com/u/2/screencast.html\n\n104 points by dhouston · 2007-04-04 · 3 comments",
		"\n**BrandonM** · 2007-04-05\n\nI have a few qualms:\n\n1. You can build it _yourself_ with [curl](http://curl.se/).",
		"\n> **dhouston** · 2007-04-05\n>\n> We're in a similar space.",
		"\n> **ada** · 2007-04-06\n>\n> Under a deleted comment.",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("lacks %q:\n%s", want, md)
		}
	}
	if _, err := ForURL("https://news.ycombinator.com/item?id=8863").Read(t.Context(), fakeGet(map[string]string{api: `{"id":0}`}, &asked)); err == nil {
		t.Error("an empty answer is no thread")
	}
}

func TestYouTubeTranscript(t *testing.T) {
	page, err := os.ReadFile("testdata/youtube_watch.html")
	if err != nil {
		t.Fatal(err)
	}
	const track = "https://www.youtube.com/api/timedtext?v=jNQXAC9IVRw&lang=en"
	player := `{"captions":{"playerCaptionsTracklistRenderer":{"captionTracks":[
		{"baseUrl":"https://www.youtube.com/api/timedtext?v=jNQXAC9IVRw&lang=de","languageCode":"de","name":{"runs":[{"text":"Deutsch"}]}},
		{"baseUrl":"` + track + `&kind=asr","languageCode":"en","kind":"asr"},
		{"baseUrl":"` + track + `","languageCode":"en","name":{"runs":[{"text":"English"}]}}]}}}`
	captions := `<?xml version="1.0" encoding="utf-8" ?><timedtext format="3"><body>
		<p t="1200" d="2160">All right, so here we are,</p><p t="3400" d="1000"><s>in</s><s t="200"> front</s> of the
elephants &amp; it&#39;s cool</p><p t="41000" d="900">and that's   it</p><p t="3725000" d="900">[end]</p></body></timedtext>`
	read := func(post Poster, pages map[string]string) string {
		r := ForPage("https://www.youtube.com/watch?v=jNQXAC9IVRw", page)
		r.Post = post
		var asked []string
		md, err := r.Read(t.Context(), fakeGet(pages, &asked))
		if err != nil {
			t.Fatal(err)
		}
		return md
	}
	var sent string
	post := func(_ context.Context, u, agent string, body []byte) ([]byte, error) {
		sent = u + " " + agent + " " + string(body)
		return []byte(player), nil
	}
	md := read(post, map[string]string{track: captions})
	for _, want := range []string{
		"## Transcript (en)\n\n[0:01] All right, so here we are, in front of the elephants & it's cool\n\n[0:41] and that's it\n\n[1:02:05] [end]",
		"## Description\n\nMicroplastics",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("lacks %q:\n%s", want, md)
		}
	}
	if strings.Contains(md, "No transcript") || !strings.Contains(sent, `"videoId":"jNQXAC9IVRw"`) || !strings.HasPrefix(sent, "https://www.youtube.com/youtubei/v1/player") {
		t.Errorf("sent %q\n%s", sent, md)
	}
	for name, tc := range map[string]struct {
		post  Poster
		pages map[string]string
	}{
		"the API fails":    {func(context.Context, string, string, []byte) ([]byte, error) { return nil, errors.New("HTTP 403") }, nil},
		"no tracks":        {func(context.Context, string, string, []byte) ([]byte, error) { return []byte(`{}`), nil }, nil},
		"captions missing": {post, nil},
		"empty captions":   {post, map[string]string{track: "<timedtext></timedtext>"}},
		"a track elsewhere": {func(context.Context, string, string, []byte) ([]byte, error) {
			return []byte(`{"captions":{"playerCaptionsTracklistRenderer":{"captionTracks":[{"baseUrl":"https://evil.example/x","languageCode":"en"}]}}}`), nil
		}, map[string]string{"https://evil.example/x": captions}},
	} {
		if md := read(tc.post, tc.pages); !strings.Contains(md, "No transcript") || !strings.Contains(md, "## Description") || strings.Contains(md, "## Transcript") {
			t.Errorf("%s:\n%.300s", name, md)
		}
	}
}
