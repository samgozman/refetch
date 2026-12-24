package main

import (
	"bytes"
	"cmp"
	"context"
	"strings"
	"time"

	"github.com/samgozman/refetch/fetch"
	"github.com/samgozman/refetch/render"
)

const (
	previewBudget = 10 * time.Second // both agents of a link preview together
	servedBudget  = 8 * time.Second  // a page's Markdown version
)

// viaPreview reads url as a chat app previewing the link does. On failure p
// and the live error come back with the attempts added, so the hand-off
// still explains the live failure.
func (fr *fetcher) viaPreview(ctx context.Context, url string, p fetch.Page, liveErr error) (fetch.Page, error) {
	ctx, cancel := context.WithTimeout(ctx, previewBudget)
	defer cancel()
	got, err := fr.preview.Preview(ctx, url)
	p.Attempts = append(p.Attempts, got.Attempts...)
	if err != nil {
		return p, liveErr
	}
	got.Attempts, got.Via = p.Attempts, "link preview the site serves to chat apps"
	return got, nil
}

// servedMarkdown swaps a page an HTTP client read for the Markdown version
// it links to: what the site wrote, where converting the page can lose the
// code samples its scripts lay out. The page stays if it is a wall of some
// kind, or its Markdown is missing or a stub. Via leaves out the address,
// which the site controls and which would reach Claude outside the fence.
func (fr *fetcher) servedMarkdown(ctx context.Context, rawURL string, p fetch.Page) fetch.Page {
	page := cmp.Or(p.URL, rawURL)
	link := fetch.MarkdownLink(p.Body, p.ContentType, page)
	if link == "" || p.Via != "" || p.Last.Client == render.Client {
		return p
	}
	own := pageText(p, rawURL, formatMarkdown, false)
	if pageNote(p, rawURL, own) != "" {
		return p
	}
	ctx, cancel := context.WithTimeout(ctx, servedBudget)
	defer cancel()
	got, err := fr.f.Get(ctx, link)
	plain := strings.HasPrefix(got.ContentType, "text/markdown") || strings.HasPrefix(got.ContentType, "text/plain")
	start := bytes.ToLower(bytes.TrimSpace(got.Body[:min(len(got.Body), 512)]))
	isPage := bytes.HasPrefix(start, []byte("<!doctype")) || bytes.HasPrefix(start, []byte("<html"))
	if err != nil || !plain || isPage || len(got.Body) < len(own)/2 {
		return p
	}
	p.Body, p.ContentType, p.Via = fetch.ServedMarkdown(got.Body, link), fetch.TypeMarkdown, "Markdown version the site links to"
	return p
}
