package fetch

import (
	"bytes"
	"net/http"
	"regexp"
	"slices"
	"strings"
)

// challengeMarkers: Cloudflare, DataDome, PerimeterX, Imperva, Akamai, Reddit, Anubis (its ids, as sites reword it).
var challengeMarkers = []string{
	"challenge-platform", "cf-browser-verification", "cf_chl_", "<title>just a moment...</title>",
	"attention required! | cloudflare", "captcha-delivery.com", "px-captcha", "_incapsula_resource",
	"/_sec/cp_challenge", "enable javascript and cookies to continue",
	"prove your humanity", `id="anubis_challenge"`, `id="anubis_version"`,
	"/_fs-ch-", "checking your browser before accessing", // Fastly's challenge; a redirect check (ClinicalTrials.gov)
}

// turnstile is Cloudflare's widget, a challenge by itself on a page with no login form.
const turnstile = "challenges.cloudflare.com/turnstile"

const maxChallengeText = 2000

// Challenge reports a bot challenge in place of the page: HTTP 503, HTTP 202 (AWS WAF), or a page with
// little text carrying a challenge marker, as bot managers inject their scripts into real pages too.
func Challenge(status int, body []byte) bool {
	if status == http.StatusServiceUnavailable || status == http.StatusAccepted {
		return true
	}
	if len(body) > 256<<10 {
		return false
	}
	lower := strings.ToLower(string(body))
	widget := strings.Contains(lower, turnstile) && !strings.Contains(lower, `type="password"`)
	if !widget && !slices.ContainsFunc(challengeMarkers, func(m string) bool { return strings.Contains(lower, m) }) {
		return false
	}
	return len([]rune(Text(body, "text/html"))) < maxChallengeText
}

// blockMarkers: Cloudflare, Imperva, F5 BIG-IP (served with HTTP 200).
var blockMarkers = []string{
	"sorry, you have been blocked", "request unsuccessful. incapsula incident id",
	"the requested url was rejected. please consult with your administrator",
}

// BlockPage reports a firewall's refusal page, which neither headless Chrome nor waiting gets past.
func BlockPage(body []byte) bool {
	if len(body) > 256<<10 {
		return false
	}
	lower := strings.ToLower(string(body))
	akamai := strings.Contains(lower, "you don't have permission to access") && strings.Contains(lower, "reference #")
	if !akamai && !slices.ContainsFunc(blockMarkers, func(m string) bool { return strings.Contains(lower, m) }) {
		return false
	}
	return len([]rune(Text(body, "text/html"))) < maxChallengeText
}

var mountPoint = regexp.MustCompile(`(?i)<div[^>]+id=["']?(root|app|__next|__nuxt|svelte|main)["']?[^>]*>\s*</div>|<app-root[^>]*>\s*</app-root>`)

var jsNotices = []string{
	"enable javascript", "javascript is required", "requires javascript", "javascript is disabled",
	"javascript must be enabled", "turn on javascript",
}

// wallNotices are looked for only in the text a page shows: scripts carry them for other browsers.
var wallNotices = []string{
	"javascript is not available", "javascript is disabled in", "browser isn't compatible", "browser is not compatible",
	"browser isn't supported", "browser is not supported", "unsupported browser",
}

// noScriptRedirect is where Google sends a reader without scripts, whatever the notice's language.
const noScriptRedirect = "/httpservice/retry/enablejs"

const maxNoticeText = 1000 // the longest page taken for such a notice and its links

// NeedsJS reports a JavaScript-only shell: under 200 characters of text plus an empty mount point, an
// enable-JavaScript notice or over 100 KB of markup; under 100 plus a script; or a notice that the
// browser will not do (X, SoundCloud).
func NeedsJS(body []byte, contentType string) bool {
	if contentType != "" && !strings.Contains(contentType, "html") {
		return false
	}
	shown := Text(body, "text/html")
	text := len([]rune(shown))
	if text >= 200 {
		shown = strings.ToLower(strings.ReplaceAll(shown, "’", "'"))
		return text < maxNoticeText && (bytes.Contains(body, []byte(noScriptRedirect)) ||
			slices.ContainsFunc(wallNotices, func(n string) bool { return strings.Contains(shown, n) }))
	}
	if bytes.Contains(body, []byte(noScriptRedirect)) {
		return true
	}
	if len(body) > shellBytes || mountPoint.Match(body) || (text < 100 && bytes.Contains(bytes.ToLower(body), []byte("<script"))) {
		return true
	}
	lower := strings.ToLower(string(body))
	for _, n := range jsNotices {
		if strings.Contains(lower, n) {
			return true
		}
	}
	return false
}

const (
	shellBytes = 100 << 10
	thinText   = 1500
)

// Thin reports an HTML page of over 100 KB that shows under thinText characters: an app a browser
// may fill in (Dec 2026: Target's search showed 326, Flickr's Explore 273, Airbnb's 1,246).
func Thin(body []byte, contentType string) bool {
	return len(body) > shellBytes && isHTML(body, contentType) && len([]rune(Text(body, "text/html"))) < thinText
}

// EmptyRendered reports a headless Chrome DOM with under 20 characters of text, or under 200 in over 100 KB.
func EmptyRendered(dom []byte) bool {
	text := len([]rune(strings.TrimSpace(Text(dom, "text/html"))))
	return text < 20 || (text < minTrimmed && len(dom) > shellBytes)
}

// ErrorPage reports a short page with an HTTP error status; some sites send their real, long ones with a 403.
func ErrorPage(status int, body []byte) bool {
	return status >= http.StatusBadRequest && len([]rune(Text(body, "text/html"))) < maxChallengeText
}

// Blocked reports an anti-bot refusal: HTTP 403 or 429, or a challenge.
func Blocked(status int, body []byte) bool {
	return status == http.StatusForbidden || status == http.StatusTooManyRequests || Challenge(status, body)
}
