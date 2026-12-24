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

func TestChallengeAnubis(t *testing.T) {
	// The words are the site's to change and translate; the ids are Anubis's.
	page := `<html><head><title>Un instant</title><script id="anubis_version" type="application/json">"1.27"</script>` +
		`<script id="anubis_challenge" type="application/json">{"rules":{"algorithm":"fast"}}</script></head><body><h1>Un instant</h1><p>` +
		strings.Repeat("Your browser is given a small calculation before the page opens. ", 15) + `</p></body></html>`
	if !Challenge(200, []byte(page)) {
		t.Error("an Anubis proof-of-work page is a challenge")
	}
	post := `<html><body><article><h1>How Anubis works</h1><p>` +
		strings.Repeat("The page carries an element named anubis_challenge that the script reads. ", 40) + `</p></article></body></html>`
	if Challenge(200, []byte(post)) {
		t.Error("an article about Anubis is not one")
	}
}

func TestNeedsJSNotices(t *testing.T) {
	links := `<p><a href="/help">Help Center</a> <a href="/tos">Terms of Service</a> <a href="/privacy">Privacy Policy</a> <a href="/cookies">Cookie Policy</a> <a href="/ads">Ads info</a></p>`
	for name, tc := range map[string]struct {
		body string
		want bool
	}{
		"X": {`<h1>JavaScript is not available.</h1><p>We’ve detected that JavaScript is disabled in this browser. ` +
			`Please enable JavaScript or switch to a supported browser to continue. You can see a list of supported browsers in our Help Center.</p>` + links, true},
		"SoundCloud": {`<p>Your current browser isn't compatible with SoundCloud. Please download one of our supported browsers. Need help? ` +
			`Chrome, Firefox, Safari, Edge. Sorry! Something went wrong. Is your network connection unstable or browser outdated?</p>` + links, true},
		"typographic apostrophe": {`<p>Your browser isn’t supported.</p>` + strings.Repeat(links, 3), true},
		"an article that says so": {`<article><h1>Why pages say JavaScript is not available</h1><p>` +
			strings.Repeat("The notice shows when a page is all scripts and the reader runs none. ", 20) + `</p></article>`, false},
		"only in a script": {`<p>` + strings.Repeat("The orchard opens at nine every day in May. ", 8) +
			`</p><script>var m = "Your browser is not supported";</script>`, false},
	} {
		if got := NeedsJS([]byte("<html><body>"+tc.body+"</body></html>"), "text/html"); got != tc.want {
			t.Errorf("%s: NeedsJS = %v", name, got)
		}
	}
}

func TestChallengeVendors(t *testing.T) {
	words := strings.Repeat("Sign in to post a review of this paper. ", 4)
	for name, tc := range map[string]struct {
		page string
		want bool
	}{
		"Fastly":                    {`<title>Client Challenge</title><script src="/_fs-ch-1T1wmsGa/script.js"></script><p>A required part of this site couldn’t load.</p>`, true},
		"Turnstile":                 {`<title>Verifying your browser</title><script src="https://challenges.cloudflare.com/turnstile/v0/api.js"></script><p>Complete the check below.</p>`, true},
		"Turnstile on a login form": {`<script src="https://challenges.cloudflare.com/turnstile/v0/api.js"></script><form><input type="password"></form><p>` + words + `</p>`, false},
		"redirect check":            {`<title>Checking your browser - reCAPTCHA</title><p>Checking your browser before accessing example.gov ...</p>`, true},
	} {
		if got := Challenge(200, []byte("<html>"+tc.page+"</html>")); got != tc.want {
			t.Errorf("%s: Challenge = %v", name, got)
		}
	}
}

func TestNeedsJSSearchPage(t *testing.T) {
	// Google answers a client without scripts with a notice in the reader's language.
	page := `<html><body><noscript><meta content="0;url=/httpservice/retry/enablejs?sei=x" http-equiv="refresh"></noscript><p>` +
		strings.Repeat("თუ წვდომა გიჭირთ, გთხოვთ დააწკაპუნეთ აქ. ", 6) + `</p></body></html>`
	short := `<html><body><noscript><meta content="0;url=/httpservice/retry/enablejs?sei=x" http-equiv="refresh"></noscript>` +
		`<p>If you're having trouble accessing Google Search, please click here, or send feedback, and we will look into it.</p></body></html>`
	if !NeedsJS([]byte(page), "text/html") || !NeedsJS([]byte(short), "text/html") {
		t.Error("a search page that redirects readers without scripts needs them")
	}
}

func TestThin(t *testing.T) {
	markup := strings.Repeat(`<div class="grid__cell" data-a="1"><span></span></div>`, 2500)
	for name, tc := range map[string]struct {
		body string
		want bool
	}{
		"an app's page":  {"<html><body><h1>keyboard</h1><p>skip to main content</p>" + markup + "</body></html>", true},
		"a short page":   {"<html><body><h1>About</h1><p>We sell keyboards.</p></body></html>", false},
		"a long article": {"<html><body><p>" + strings.Repeat("The valley holds forty kinds of songbird. ", 60) + "</p>" + markup + "</body></html>", false},
	} {
		if got := Thin([]byte(tc.body), "text/html"); got != tc.want {
			t.Errorf("%s: Thin = %v", name, got)
		}
	}
	if Thin([]byte(strings.Repeat("a,b,c\n", 40000)), "text/csv") {
		t.Error("a data file is not a thin page")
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
