package main

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/samgozman/refetch/config"
	"github.com/samgozman/refetch/fetch"
)

// previewPages is a live page that fails and what the site answers a link
// preview with.
type previewPages struct {
	archiveFake
	preview    fetch.Page
	previewErr error
	previews   int
}

func (f *previewPages) Preview(context.Context, string) (fetch.Page, error) {
	f.previews++
	return f.preview, f.previewErr
}

func previewed(outcome string, status int, body string) fetch.Page {
	a := fetch.Attempt{URL: pageURL, Host: "news.example.com", Client: fetch.ClientPreview, Outcome: outcome, Status: status}
	return fetch.Page{Body: []byte(body), ContentType: "text/html", URL: pageURL, Last: a, Attempts: []fetch.Attempt{a}}
}

func TestPreviewAfterABlock(t *testing.T) {
	const body = `<html><body><h1>Notes for previews</h1><p>Shared notebooks are on every plan, and here is all of the text about them.</p></body></html>`
	for name, tc := range map[string]struct {
		outcome string
		status  int
		off     bool
		asked   bool
	}{
		"refused":       {fetch.OutcomeRefused, 403, false, true},
		"challenge":     {fetch.OutcomeChallenge, 403, false, true},
		"missing page":  {fetch.OutcomeError, 404, false, false},
		"timeout":       {fetch.OutcomeTimeout, 0, false, false},
		"robots.txt":    {fetch.OutcomeDisallowed, 0, false, false},
		"turned off":    {fetch.OutcomeRefused, 403, true, false},
		"a script page": {fetch.OutcomeNeedsJS, 200, false, false},
	} {
		fk := &previewPages{preview: previewed(fetch.OutcomeOK, 200, body)}
		fk.live, fk.liveErr = liveFail(tc.outcome, tc.status, "it failed")
		fr := &fetcher{f: fk, renderOff: true, preview: fk}
		if tc.off {
			fr.preview = nil
		}
		text, err := fetchPage(t.Context(), fr, t.TempDir(), fetchInput{URL: pageURL})
		if asked := fk.previews == 1; asked != tc.asked || (err == nil) != tc.asked {
			t.Errorf("%s: asked for the preview %d times, err %v", name, fk.previews, err)
		}
		if tc.asked && (!strings.Contains(text, "(HTTP 200, link preview)") || !strings.Contains(text, "Read from the link preview the site serves to chat apps, not the page as a browser shows it") ||
			!strings.Contains(text, "# Notes for previews")) {
			t.Errorf("%s:\n%s", name, text)
		}
	}
}

func TestPreviewFailureLeavesTheReason(t *testing.T) {
	fk := &previewPages{preview: previewed(fetch.OutcomeRefused, 403, ""), previewErr: errors.New("refused (HTTP 403, link_preview client)")}
	fk.live, fk.liveErr = liveFail(fetch.OutcomeChallenge, 403, "challenge page (HTTP 403, chrome_like client)")
	fk.cdx, fk.snap = cdxFound, snapshot
	fr := &fetcher{f: fk, renderOff: true, preview: fk}
	_, err := fetchPage(t.Context(), fr, t.TempDir(), fetchInput{URL: pageURL})
	if err == nil || !strings.Contains(err.Error(), "could not read "+pageURL+": challenge page (HTTP 403") || !strings.Contains(err.Error(), "link preview: refused (HTTP 403)") ||
		!strings.Contains(err.Error(), "needs a real browser") {
		t.Errorf("hand-off: %v", err)
	}
	fr.archive = true
	p, err := fr.get(t.Context(), pageURL, renderAuto)
	if err != nil || p.Last.Client != archiveClient || !slices.ContainsFunc(p.Attempts, func(a fetch.Attempt) bool { return a.Client == fetch.ClientPreview }) {
		t.Errorf("the archive comes after the preview: %v, %+v", err, p.Attempts)
	}
}

func TestPreviewSetting(t *testing.T) {
	cfg := config.Default()
	if fr := newFetcherWith(cfg, nil, "cli", nil); fr.preview == nil {
		t.Error("link previews are on by default")
	}
	cfg.LinkPreview = "off"
	if fr := newFetcherWith(cfg, nil, "cli", nil); fr.preview != nil {
		t.Error(`link_preview = "off" leaves the step on`)
	}
	cfg = config.Default()
	cfg.Impersonate = "off"
	if fr := newFetcherWith(cfg, nil, "cli", nil); fr.preview != nil {
		t.Error(`impersonate = "off" means under refetch's own name only`)
	}
}
