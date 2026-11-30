package fetch

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDetectFixtures(t *testing.T) {
	cases := map[string]struct{ challenge, needsJS bool }{
		"cloudflare-challenge.html": {challenge: true},
		"datadome-captcha.html":     {challenge: true},
		"react-shell.html":          {needsJS: true},
		"next-shell.html":           {needsJS: true},
		"angular-shell.html":        {needsJS: true},
		"pow-challenge.html":        {needsJS: true},
		"humanity-check.html":       {challenge: true},
		"app-shell-login.html":      {needsJS: true},
		"small-article.html":        {},
		"tiny-page.html":            {},
	}
	for name, want := range cases {
		body, err := os.ReadFile(filepath.Join("testdata", name))
		if err != nil {
			t.Fatal(err)
		}
		if got := Challenge(200, body); got != want.challenge {
			t.Errorf("%s: Challenge = %v", name, got)
		}
		if got := !Challenge(200, body) && NeedsJS(body, "text/html; charset=utf-8"); got != want.needsJS {
			t.Errorf("%s: NeedsJS = %v", name, got)
		}
	}
	if !Challenge(202, nil) {
		t.Error("an empty 202 to a GET is a challenge")
	}
	article := []byte(`<html><head><title>Is Google Making Us Stupid?</title></head><body><article><p>` +
		strings.Repeat("Over the past few years I've had an uncomfortable sense that someone has been tinkering with my brain. ", 30) +
		`</p></article><script>(function(){var s=document.createElement('script');s.src='/cdn-cgi/challenge-platform/scripts/precursor/main.js';` +
		`document.head.appendChild(s);})();</script><script src="/_Incapsula_Resource?SWJIYLWA=abc"></script></body></html>`)
	if Challenge(200, article) {
		t.Error("an article with a bot manager's injected script is a challenge")
	}
	rendered := []byte(`<html><body><div id="root"><h1>Secret word: elder</h1><p>Rendered after load.</p></div><script>render()</script></body></html>`)
	if EmptyRendered(rendered) || !EmptyRendered([]byte(`<html><body><div id="root"></div><script>x()</script></body></html>`)) {
		t.Error("EmptyRendered misclassifies")
	}
	if NeedsJS([]byte(`{"id":"root"}`), "application/json") {
		t.Error("JSON is never a JavaScript shell")
	}
}

func TestBlockPage(t *testing.T) {
	for name, want := range map[string]bool{
		"cloudflare-block.html": true, "imperva-block.html": true, "f5-rejected.html": true,
		"cloudflare-challenge.html": false, "datadome-captcha.html": false, "small-article.html": false,
	} {
		body, err := os.ReadFile(filepath.Join("testdata", name))
		if err != nil {
			t.Fatal(err)
		}
		if got := BlockPage(body); got != want {
			t.Errorf("%s: BlockPage = %v", name, got)
		}
	}
	akamai := []byte(`<HTML><HEAD><TITLE>Access Denied</TITLE></HEAD><BODY><H1>Access Denied</H1>` +
		`You don't have permission to access "http://www.example.com/" on this server.<P>Reference #18.4f2e1302.1796013251.1a2b3c</BODY></HTML>`)
	if !BlockPage(akamai) {
		t.Error("Akamai's Access Denied is a block page")
	}
	article := []byte(`<html><body><article><h1>Why sites say "Sorry, you have been blocked"</h1><p>` +
		strings.Repeat("A firewall shows that page when a request looks automated, and the reader sees nothing else. ", 40) +
		`</p></article></body></html>`)
	if BlockPage(article) {
		t.Error("an article quoting a block page is not one")
	}
}

func TestBlockPageOutcome(t *testing.T) {
	const u = "https://www.example.co.il/"
	body, err := os.ReadFile(filepath.Join("testdata", "f5-rejected.html"))
	if err != nil {
		t.Fatal(err)
	}
	f := &Fetcher{chrome: fake(map[string]page{u: {status: 200, body: string(body)}}, nil)}
	p, err := f.Get(t.Context(), u)
	if err == nil || p.Attempts[0].Outcome != OutcomeRefused {
		t.Errorf("an F5 rejection served with HTTP 200: err = %v, attempts = %+v", err, p.Attempts)
	}
}

func TestNeedsJSOutcome(t *testing.T) {
	const u = "https://app.example.com/"
	shell, err := os.ReadFile(filepath.Join("testdata", "react-shell.html"))
	if err != nil {
		t.Fatal(err)
	}
	f := &Fetcher{chrome: fake(map[string]page{u: {status: 200, body: string(shell)}}, nil)}
	p, err := f.Get(t.Context(), u)
	if err == nil || p.Last.Outcome != OutcomeNeedsJS || len(p.Attempts) != 1 {
		t.Errorf("err = %v, attempts = %+v", err, p.Attempts)
	}
}

func TestNotText(t *testing.T) {
	for _, tc := range []struct {
		ct, body, want string
	}{
		{"text/html; charset=utf-8", "<p>hi</p>", ""},
		{"text/plain", "hello", ""},
		{"application/json", `{"a":1}`, ""},
		{"application/rss+xml", "<rss/>", ""},
		{"application/pdf", "%PDF-1.7", "application/pdf"},
		{"text/plain", "%PDF-1.4 mislabeled", "application/pdf"},
		{"image/png; q=1", "\x89PNG", "image/png"},
		{"application/octet-stream", "\x00\x01", "application/octet-stream"},
		{"", "<!doctype html><p>no type</p>", ""},
		{"", "%PDF-1.7", "application/pdf"},
		{"", "\x89PNG\r\n\x1a\n", "image/png"},
	} {
		if got := NotText(tc.ct, []byte(tc.body)); got != tc.want {
			t.Errorf("NotText(%q, %q) = %q, want %q", tc.ct, tc.body, got, tc.want)
		}
	}
}
