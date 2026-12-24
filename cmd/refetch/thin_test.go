package main

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/samgozman/refetch/render"
)

func TestThinPageGoesToChrome(t *testing.T) {
	thin := "<html><body><h1>keyboard</h1><p>" + strings.Repeat("Skip to main content, sign in, or find a store near you. ", 5) + "</p>" + strings.Repeat(`<div class="c"><span></span></div>`, 4000) + "</body></html>"
	filled := "<html><body><h1>keyboard</h1><p>" + strings.Repeat("Every keyboard in the shop. ", 40) + "</p></body></html>"
	for name, tc := range map[string]struct {
		page     string
		r        *fakeRenderer
		mode     renderMode
		off      bool
		chrome   bool   // Chrome's page is the result
		attempts string // the outcomes, in order
	}{
		"Chrome fills it in":   {thin, &fakeRenderer{dom: filled}, renderAuto, false, true, "ok ok"},
		"Chrome shows no more": {thin, &fakeRenderer{dom: thin}, renderAuto, false, false, "ok no_gain"},
		"Chrome fails":         {thin, &fakeRenderer{err: render.ErrTimeout}, renderAuto, false, false, "ok timeout"},
		"no Chrome":            {thin, &fakeRenderer{err: render.ErrNoChrome}, renderAuto, false, false, "ok"},
		"render: false":        {thin, &fakeRenderer{dom: filled}, renderNever, false, false, "ok"},
		`render = "off"`:       {thin, &fakeRenderer{dom: filled}, renderAuto, true, false, "ok"},
		"a page with its text": {article, &fakeRenderer{dom: filled}, renderAuto, false, false, "ok"},
	} {
		fr := &fetcher{f: &fakePages{page: okPage(tc.page)}, r: tc.r, renderOff: tc.off}
		p, err := fr.get(t.Context(), pageURL, tc.mode)
		var got []string
		for _, a := range p.Attempts {
			got = append(got, a.Outcome)
		}
		if err != nil || (p.Last.Client == render.Client) != tc.chrome || strings.Join(got, " ") != tc.attempts {
			t.Errorf("%s: err %v, last %s, attempts %v", name, err, p.Last.Client, got)
		}
		if tc.chrome != strings.Contains(string(p.Body), "Every keyboard") {
			t.Errorf("%s: body %.60q", name, p.Body)
		}
		if note := renderNote(p); (note != "") != (name == "Chrome fails") {
			t.Errorf("%s: note %q", name, note)
		}
	}
}

// postPages is urlPages with YouTube's app API.
type postPages struct {
	urlPages
	player string
	posted []string
}

func (f *postPages) PostJSON(_ context.Context, u, _ string, _ []byte) ([]byte, error) {
	f.posted = append(f.posted, u)
	if f.player == "" {
		return nil, errors.New("HTTP 403")
	}
	return []byte(f.player), nil
}

func TestRoutesCanPost(t *testing.T) {
	const watch = "https://www.youtube.com/watch?v=jNQXAC9IVRw"
	page, err := os.ReadFile("../../site/testdata/youtube_watch.html")
	if err != nil {
		t.Fatal(err)
	}
	fp := &postPages{player: `{"captions":{"playerCaptionsTracklistRenderer":{"captionTracks":[{"baseUrl":"https://www.youtube.com/api/timedtext?v=jNQXAC9IVRw","languageCode":"en"}]}}}`}
	fp.pages = map[string]string{
		watch:                                    string(page),
		"https://www.youtube.com/api/timedtext?": `<timedtext><body><p t="1200">All right, so here we are.</p></body></timedtext>`,
	}
	text, err := fetchPage(t.Context(), &fetcher{f: fp, r: &fakeRenderer{err: render.ErrNoChrome}}, t.TempDir(), fetchInput{URL: watch})
	if err != nil || !strings.Contains(text, "## Transcript (en)\n\n[0:01] All right, so here we are.") || len(fp.posted) != 1 {
		t.Errorf("err %v, posted %v\n%.900s", err, fp.posted, text)
	}
}
