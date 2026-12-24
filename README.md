# refetch

**When Claude Code's WebFetch gets blocked, refetch reads the page.**

[![CI](https://github.com/samgozman/refetch/actions/workflows/ci.yml/badge.svg)](https://github.com/samgozman/refetch/actions/workflows/ci.yml)
![codecov](https://codecov.io/gh/samgozman/refetch/graph/badge.svg?token=1CL9IXZdN8)
[![Release](https://img.shields.io/github/v/release/samgozman/refetch)](https://github.com/samgozman/refetch/releases/latest)
[![Go](https://img.shields.io/github/go-mod/go-version/samgozman/refetch)](go.mod)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue)](LICENSE)

A Claude Code plugin for the pages WebFetch cannot read: HTTP 403 and 429,
"Just a moment..." challenges, JavaScript-only pages and timeouts. You don't
change how you work. When a read fails, refetch steps in on its own and
Claude gets the page.

```text
> What does the headline on https://www.indeed.com/ say?

  WebFetch      https://www.indeed.com/  ->  HTTP 403 Forbidden
  refetch hook  tells Claude to call fetch_page with this URL
  fetch_page    https://www.indeed.com/  ->  HTTP 200, Chrome-like client

  The headline reads "Your next job starts here".
```

In a test of 10 everyday prompts, mostly on sites that block bots, Claude read 2
pages with WebFetch alone and 6 with refetch. That was before the headless
Chrome step, which adds JavaScript-only pages and some challenges.

```text
/plugin install refetch --marketplace samgozman/refetch
```

## Why refetch

- **Automatic.** Hooks catch the failed read and point Claude at refetch in
  the same turn. No prompt changes, no new habits.
- **Fast and small.** One Go binary of about 8 MB to download. The first
  step takes about 1 s. Headless Chrome runs only when a page needs it, and
  uses the Chrome you already have.
- **Gets past what stops WebFetch.** A client with Chrome's TLS fingerprint
  first, then real headless Chrome for challenges and JavaScript-only pages.
- **Plays well with others.** Works next to
  [context-mode](https://github.com/mksglu/context-mode) and
  [RTK](https://github.com/rtk-ai/rtk), and never denies or rewrites a tool
  call.
- **Shows its value.** `refetch stats` reports how many reads failed, how
  many refetch picked up and which step resolved them. All data stays on
  your machine.
- **Safe by default.** Public addresses only, one page per call, no
  crawling, no cookies kept. A URL refetch cannot read is looked up at the
  Wayback Machine unless you turn that off.

## Install

refetch runs on macOS and Linux (arm64 and amd64). On Windows, run Claude
Code inside [WSL](https://learn.microsoft.com/windows/wsl/), where refetch
uses its Linux build; install Chrome or Chromium inside WSL for the headless
Chrome step. Native Windows is not supported yet: the plugin's launcher is a
shell script, and the headless step stops Chrome with Unix process groups.

In Claude Code 2.1.275 or later:

```text
/plugin install refetch --marketplace samgozman/refetch
```

On older versions, use two commands:

```text
/plugin marketplace add samgozman/refetch
/plugin install refetch@refetch
```

The first session after install downloads the refetch binary for your
platform (about 8 MB) from this repo's GitHub release and checks it against
the sha256 pinned in the plugin.

### Allow fetch_page

Without this rule, every rescue waits on a permission prompt and fails
outright under `claude -p`. Add it to `~/.claude/settings.json`:

```json
{
  "permissions": {
    "allow": ["mcp__plugin_refetch_refetch__fetch_page"]
  }
}
```

### Turn on auto-update

Claude Code does not auto-update plugins from third-party marketplaces
unless you turn it on: `/plugin` → Marketplaces → refetch → Enable
auto-update. New versions load on the next launch or `/reload-plugins`. To
update by hand, run `claude plugin update refetch@refetch`.

A session that was open during an update keeps running the version it
started with. refetch says so when that session starts a new conversation
and when a fetch fails, and `refetch doctor` reports it. `refetch stats`
splits fetches by refetch version when more than one shows up.

### Check the setup

Ask Claude to run `refetch doctor`, or run it yourself. It checks the
binary and plugin versions, the permission rule, Chrome, the stats file and
other hooks on WebFetch.

## How it works

refetch sits after Claude Code's own web reads. It changes nothing while
they work and steps in only when one fails.

```mermaid
flowchart TD
    Claude["Claude reads a URL"] --> WebFetch["WebFetch"]
    WebFetch -. "with context-mode:<br/>WebFetch is denied" .-> Ctx["ctx_fetch_and_index"]
    WebFetch --> Read{"Got the page?"}
    Ctx --> Read
    Read -- "yes" --> Done(["Claude answers from the page"])
    Read -- "no: error, HTTP 403/429/5xx,<br/>challenge or empty page" --> Hook["refetch hook adds a note:<br/>call fetch_page for this URL"]
    Hook --> Client

    subgraph FetchPage ["fetch_page, refetch's MCP tool"]
        Client["1. Chrome-like client<br/>Chrome TLS fingerprint, about 1 s"]
        Client -- "challenge or<br/>JavaScript-only page" --> Headless["2. Headless Chrome<br/>your installed Chrome, 25 s at most"]
        Client -- "page" --> Text["Page as Markdown"]
        Headless -- "page" --> Text
        Client -- "HTTP 403" --> Preview["3. Link preview<br/>as chat apps ask for it, 10 s at most"]
        Client -- "HTTP 429" --> Headless
        Headless -- "still blocked" --> Preview
        Preview -- "page" --> Text
        Preview -- "still blocked" --> Wayback["4. Wayback Machine<br/>latest archived copy, 20 s at most"]
        Client -- "error" --> Wayback
        Wayback -- "snapshot" --> Text
        Wayback -- "none" --> Handoff["Hand-off: why it failed"]
    end

    Text --> Rescued(["Claude answers from the page"])
    Handoff --> Other(["Claude tries a browser tool<br/>or other sources"])
```

The hook and `fetch_page` record every step locally, so `refetch stats` can
show how often each path was taken. Step by step:

1. WebFetch runs as usual. refetch only reacts after a failed read, or after
   a "successful" read that is really an error page, challenge or empty
   JavaScript shell.
2. The hook adds a note next to the failed result telling Claude to call
   `fetch_page` with that URL.
3. `fetch_page` reads the page with a Go HTTP client whose TLS handshake
   looks like Chrome's (about 1 s, no JavaScript). A plain Go client, under
   its own `refetch` name, is the backup for the Chrome-like client's own
   TLS or protocol errors and for a plain 403 or 429: some sites refuse a
   browser look-alike from an address that sends them many requests, yet
   serve an honest client.
4. For a challenge, a JavaScript-only page or an HTTP 429, it runs your
   installed Chrome or Chromium headless, for 25 s at most. So it does for
   an answer that is neither the page nor a plain no: a cookie check sent as
   HTTP 203 (PubMed), a firewall's HTTP 405 (AWS WAF). A page of over 100 KB
   that shows under 1,500 characters (a shop's search, a photo wall) is
   read again with Chrome too, and the fuller of the two is kept. It reads the page
   once it has loaded and its text stops changing, or, for a page that never
   finishes loading, whatever it shows after 12 s. A challenge gets 18 s to
   clear itself (Cloudflare's often takes 12 to 17 s; Anubis's proof of work
   about 3 s), and the page behind it is then given time to load. It scrolls a few screens first, for
   content that loads as it comes into view. Ad and analytics hosts are
   blocked and images are not downloaded. Chrome shows pages the user agent,
   client hints and screen of a regular window of the installed version, in
   every frame and worker, and reads the page from an isolated script world
   that the page's own scripts cannot watch. A captcha wall (DataDome,
   PerimeterX, Reddit's "prove your humanity") gets one more try in a new
   tab whose request headers are ordered differently, as sites disagree on
   which order they let through; refetch never solves a captcha. A challenge
   counts even when it comes as a 403, as Cloudflare's does (`cf-mitigated:
   challenge`). A plain 403 skips this step, and so does a machine
   without Chrome. A host whose last two fetches in the past week only
   headless Chrome could read goes straight to it (this needs `stats` on, as
   it reads the stats database); the HTTP clients still run if it fails.
5. If the site still refuses or challenges it, refetch asks for the page the
   way Slack and then iMessage do to preview a link, which many sites answer
   with the full page. The result says it is the link preview, which can
   differ from what a browser shows; one with only a title is not used.
   `link_preview = "off"` turns this step off, and so does
   `impersonate = "off"`.
6. If every live step fails (a refusal, a challenge, an error page, a dead
   host), refetch looks the URL up at the Wayback Machine and reads its latest
   snapshot saved with HTTP 200, within 20 s. The result says it is an
   archived copy, gives its date and why the live page failed, and warns that
   it may be out of date. `archive = "off"` turns this step off.
7. If there is no snapshot either, the result says why and suggests a
   browser tool if you have one.

`fetch_page` returns a page as Markdown: headings, lists, links, tables and
code blocks kept, scripts and hidden elements dropped. So is the site's own
furniture (navigation, banner, footer, sidebars, share buttons, cookie
notices) unless it holds the page's `<main>`, `<article>` or `<h1>`; if that
leaves almost nothing, the whole page comes back. Pass `full_page: true` to
keep it all. Links are absolute, and
search engines' click-through links point at their targets, so Claude can
follow a search result or a "next page" link. Only http, https and mailto
links keep their target, and tracking parameters (`utm_*`, `fbclid`, `gclid`)
are dropped. Pass `format: "text"` for plain text instead. PDFs (their text
layer; a scan has none) and Word, Excel and PowerPoint files (`.docx`,
`.xlsx`, `.pptx`) come back as Markdown too, found by their bytes, up to
32 MB. An image or another file gets a clear error instead of its bytes.
Links to Google Docs, Sheets, Slides and Drive files are read from their
export addresses, as the editors' own pages hold no document text.

Docs sites often link to a Markdown version of a page
(`<link rel="alternate" type="text/markdown">`). `fetch_page` then reads that
one, on the same host only, and says so: it is what the site wrote, with code
samples that the page itself may build with scripts. `full_page: true` and
`format: "text"` read the page itself.

Some sites serve the same public content better through their own API, and
`fetch_page` says when it used one:

- Stack Exchange questions (Stack Overflow, Super User, Ask Ubuntu, Server
  Fault and every `*.stackexchange.com` site) come from the Stack Exchange
  API, whose sites stop automated readers with a Cloudflare challenge. The
  question, every answer (accepted first, then by score) and the comments
  arrive as their Markdown source. Anonymous use allows 300 requests a day
  per IP address; past that, refetch reads the page as before.
- Discourse topics come from `/raw/<id>`: every post with its author and
  date, where the page shows a browser only the first posts.
- GitHub issues and pull requests whose page hides comments behind "Load
  more" come from the REST API (60 anonymous requests an hour).
- GitHub files (`/blob/` pages) come from their raw address, as the page
  keeps the file's text where page text leaves it out. Markdown files come
  as they are, others in a code block.
- Hacker News stories and comments come from the search API Hacker News
  points to (hn.algolia.com), with the whole thread, replies set in under
  what they answer. The site itself turns automated readers away after a
  few pages.
- Bluesky profiles and posts come from Bluesky's public API, as the page is
  an empty JavaScript app for signed-out readers. A profile comes with its
  bio, counts and about 30 recent posts; a post with the posts it replies
  to and its replies, the author's own thread first. Posts show their date,
  counts, full links, image alt text and quoted posts. Accounts that show
  their posts only to signed-in users stay hidden.
- X posts come from the oEmbed API X runs for sites that quote posts: the
  text, author and date, without replies, counts or the rest of a long post.
  Profiles are read from their page.
- Mastodon profiles and posts, on any instance, come from that instance's
  REST API instead of its JavaScript app: a profile with its recent posts,
  a post with the posts it replies to and its replies, content warnings,
  media descriptions and boosts included. An instance that refuses
  anonymous API access gets its page read as before.
- YouTube videos are read from the player data the watch page carries:
  title, channel, date, duration, views, category, keywords and the full
  description with its timestamps. The transcript follows, with a time
  every half minute: written English captions if the video has them, else
  generated ones. For it refetch asks YouTube's app API the way the Android
  app does, then reads the captions that answer names: two more requests,
  one of them a POST, the only one refetch sends. A video without captions,
  or an answer refetch cannot use, leaves the rest as it is.
- Medium posts come from the author's or publication's RSS feed, as Medium's
  pages challenge automated readers. The feed holds the full text of only
  the newest posts, about ten; for an older or member-only post, or a
  `medium.com/p/…` address, refetch reads the page as before.
- Bloomberg articles are read from the story data their page carries for
  its scripts. The HTML around it shows only the byline and the first
  paragraphs; the data holds the whole text a reader without cookies is
  served, rendered with its headline, authors, date, takeaways, headings,
  lists and links. No extra request is made.

When a site's API says refetch has used up its quota (HTTP 429, a Stack
Exchange throttle or GitHub's rate-limit message), refetch leaves that API
alone for an hour and reads the page instead. The pause lasts as long as
the MCP server, one Claude Code session. A JavaScript-only page whose markup
names one of these sites (a Mastodon instance) goes to the site's API
before headless Chrome.

When a page loads but is not the content, the result starts with a note: a
short page that is mostly a login form, a page whose title or main heading
says it does not exist (a "soft 404" sent with HTTP 200), or the signed-out
view of X, Instagram, Facebook, Threads, TikTok and LinkedIn, which may lack
the posts, comments and full profiles that need a signed-in browser. A news
article whose schema.org data marks it for subscribers, or whose page shows
a paywall ("Subscribe to continue reading"), gets a note that the text may
stop at the paywall and be only the opening. The page text still comes back,
and notes change no outcome or statistic.

Pages that put their content in `<noscript>` (Discourse lists) or keep it
hidden until a script shows it (Zendesk help articles) are read from there
when the visible page is nearly empty. Last comes the page's schema.org
structured data, which Q&A and forum sites fill with the full question,
answers or post for search engines: refetch uses it, and says so, when the
page is nearly empty or is a JavaScript-only shell that headless Chrome
could not fill, and the data holds at least 200 characters of text.

Claude can pass `render: true` to read a page with headless Chrome even when
the first step got it (for content that scripts fill in), `render: false` to
skip headless Chrome for one call, and `save: true` to get a file path and a
short preview instead of the whole page in context (the file is `.md`, or
`.txt` with `format: "text"`). If Chrome cannot read a
page the first step got, the result is the first step's text, with a note.

### With context-mode and RTK

context-mode denies every WebFetch and sends Claude to `ctx_fetch_and_index`.
refetch also watches that tool's failures and challenge previews, and counts
the deny as a redirect, not a failure. refetch never denies or rewrites a
tool call, so it does not conflict with context-mode or RTK.

## Stats

```text
$ refetch stats --since 30d
```

The report shows how many web reads (WebFetch and `ctx_fetch_and_index`)
failed, how many refetch picked up and how many it resolved, split by which
step won. It also shows how often the headless Chrome step ran, timed out or
was skipped, and why. Other flags are `--by host`, `--session <id>` and
`--json`. `refetch stats --reset` deletes everything.

The data stays on your machine in `~/.local/share/refetch/events.db`
(`$XDG_DATA_HOME` or `REFETCH_DATA` move it). URLs are stored with the query
string and fragment removed. Rows older than 180 days are rolled up into
daily totals. Updates and uninstalls keep the file.

## Settings

Put settings in `~/.config/refetch/config.toml`, or set the `REFETCH_*`
environment variables, which override the file. `REFETCH_CONFIG` points to
another file. Everything is on by default.

| Setting | Env var | Default | Values |
| --- | --- | --- | --- |
| `impersonate` | `REFETCH_IMPERSONATE` | `"always"` | `"always"`: Chrome-like client first. `"fallback"`: plain client first, and the Chrome-like one only after a refusal or challenge. `"off"`: plain client only |
| `render` | `REFETCH_RENDER` | `"auto"` | `"auto"`: headless Chrome when it is installed. `"off"`: never |
| `render_timeout` | `REFETCH_RENDER_TIMEOUT` | `"25s"` | Hard cap for the headless Chrome step, Chrome start included. Under about 20 s, slow Cloudflare challenges do not clear in time |
| `timeout` | `REFETCH_TIMEOUT` | `"20s"` | Per HTTP client |
| `respect_robots` | `REFETCH_RESPECT_ROBOTS` | `false` | `true` consults robots.txt before each fetch |
| `stats` | `REFETCH_STATS` | `true` | `false` records nothing |
| `mode` | `REFETCH_MODE` | `"nudge"` | `"inline"`: the hook fetches the page itself and puts its first 8,000 characters next to the failed result |
| `user_agent` | `REFETCH_USER_AGENT` | `refetch/<version>` | The plain client's User-Agent |
| `use_proxy` | `REFETCH_USE_PROXY` | `false` | `true` sends connections through `HTTPS_PROXY`, except to hosts `NO_PROXY` lists. Off by default because a proxy that decrypts TLS replaces the Chrome-like handshake with its own |
| `link_preview` | `REFETCH_LINK_PREVIEW` | `"auto"` | `"auto"`: ask a site that blocked the page for it as Slack's and iMessage's link previews do. `"off"`: never |
| `archive` | `REFETCH_ARCHIVE` | `"wayback"` | `"wayback"`: when a page cannot be read, look its URL up at the Wayback Machine (archive.org) and read the latest archived copy. `"off"`: never send failed URLs to archive.org |

```toml
# ~/.config/refetch/config.toml
render = "off"
stats = false
```

Headless Chrome uses `REFETCH_CHROME` if set, then the standard macOS app
paths, then `google-chrome` or `chromium` on PATH, then Playwright's Chromium
(in `PLAYWRIGHT_BROWSERS_PATH`, `/ms-playwright`, `/opt/pw-browsers` or
`~/.cache/ms-playwright`). refetch never downloads a browser. Chrome's
sandbox does not run as root, so when refetch runs as root (in a container,
for example), it runs Chrome as the `nobody` user on Linux and skips the
step elsewhere. Chrome's sandbox needs user namespaces, which Docker's
default seccomp profile blocks, so in a container the step needs one that
allows them (`--security-opt seccomp=unconfined` is the blunt way). refetch
skips a Playwright Chromium that other users can write to, as in
Playwright's Docker images; `refetch doctor` names it, and setting
`REFETCH_CHROME` to it uses it anyway.

To turn refetch off entirely, disable the plugin in `/plugin`.

## What refetch does, and your responsibility

refetch reads pages with a Chrome TLS fingerprint, and reads challenge and
JavaScript-only pages with your installed Chrome in headless mode. A page
that stays blocked is asked for under the user agents of Slack's and
iMessage's link previews. This gets it past some bot protection. You are responsible for following the terms of
the sites you read with it.

These limits are always on, whatever the settings:

- Public addresses only, on every connection and redirect, headless Chrome
  included. No localhost, private networks, cloud metadata addresses or this
  machine's own addresses.
- One page per call. refetch follows no links and does no crawling. While
  headless Chrome renders a page, that page's own scripts run for up to
  `render_timeout` and can make requests to public hosts, as in any browser.
- No cookies are kept between calls: each render uses a throwaway Chrome
  profile.
- Pages are capped at 5 MB, and PDF and office files at 32 MB.
- Only failed reads go to archive.org: when refetch cannot read a page (in
  `fetch_page`, or in the hook with `mode = "inline"`), it sends that URL to
  archive.org to look for an archived copy, unless `archive = "off"`. It never
  does this for pages it read, private addresses, pages robots.txt disallows
  (with `respect_robots`), Google Docs and Drive links, or URLs with a user
  name or a credential-like query parameter (`token`, `key`, `sig`, `code`,
  `X-Amz-*`, …).
- refetch drives headless Chrome over a pipe, not a debugging port, so no
  other program on the machine can reach it.

What the address check cannot know: an internal network that uses public IP
addresses, or a service that trusts your IP address, looks public to it.
refetch also ignores `HTTP_PROXY` and `HTTPS_PROXY` on purpose, so it does
not work where all traffic must go through a corporate proxy. See
[SECURITY.md](SECURITY.md) for what refetch defends against and what you
trust when you install it.

robots.txt is not consulted by default, because refetch reads only the one
URL your session was already sent to. Set `respect_robots = true` to
consult it.

## Verify a release

Every release archive carries a GitHub build provenance attestation. To check
that a binary was built by this repo's release workflow:

```sh
gh attestation verify refetch_<version>_darwin_arm64.tar.gz --repo samgozman/refetch
```

The plugin's shim also checks each download, and the cached binary on every
run, against the sha256 values pinned in the plugin.

## Uninstall

`/plugin uninstall refetch@refetch` removes the hooks and the MCP server.
The plugin writes nothing to your Claude Code settings. Downloaded binaries
are in `~/.cache/refetch`, and the stats are in `~/.local/share/refetch`.

## Build from source

Requires Go 1.27.

```sh
make build                       # build/refetch
build/refetch get https://example.com
build/refetch doctor
```

To run a local build through the plugin, set `REFETCH_BIN` to its path
before starting Claude Code. `make test` runs the tests, which never touch
the network, and `make lint` runs the linters.

## Contributing

Bug reports, blocked sites and pull requests are welcome. See
[CONTRIBUTING.md](CONTRIBUTING.md) for the setup and checks, and
[SECURITY.md](SECURITY.md) to report a vulnerability privately.

## License

MIT. refetch includes [tls-client](https://github.com/bogdanfinn/tls-client)
by Bogdan Finn (BSD-4-Clause): this product includes software developed by
Bogdan Finn. Every release archive ships `THIRD_PARTY_NOTICES` with the
license text of each dependency.
