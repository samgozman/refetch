# Changelog

## [0.6.0](https://github.com/samgozman/refetch/compare/v0.5.1...v0.6.0) (2026-12-24)


### Features

* read a page that is mostly markup with headless Chrome, and keep the fuller text ([b0e1a33](https://github.com/samgozman/refetch/commit/b0e1a33bd8a5eff55802d06e6a4ce51e62b3bcce))
* read GitHub files, Hacker News threads and YouTube transcripts from their APIs ([0906ed7](https://github.com/samgozman/refetch/commit/0906ed7e5727b7ba31968595ad7fa9a2972f158f))
* read pages up to 5 MB, and document the new steps and routes ([db6187f](https://github.com/samgozman/refetch/commit/db6187ff300d644bacd48649cf5e5af0f3aa0d48))
* read X posts from X's oEmbed API ([059a4be](https://github.com/samgozman/refetch/commit/059a4be265973e70aa903e1f90525c16fdaaaa73))
* retry blocked pages as a link preview, read a site's own Markdown, render after HTTP 429 ([a207771](https://github.com/samgozman/refetch/commit/a2077717b136aea346aec2c68e97919122895f50))


### Bug Fixes

* clean links in a site's own Markdown by the rules for a page's ([70334f7](https://github.com/samgozman/refetch/commit/70334f78bb211598c5c1ae5637455ffceea34c5b))
* clean two more link forms in a site's own Markdown ([6006f3d](https://github.com/samgozman/refetch/commit/6006f3d8b30d57e3c1beacc756ed354df1a07a46))
* keep code samples, callouts and prose in an aside inside the content ([c386ec5](https://github.com/samgozman/refetch/commit/c386ec5fd717662a6d5669d9f750f5760a7dba65))
* make links in a site's own Markdown absolute and safe, keep its address out of the header ([05829dc](https://github.com/samgozman/refetch/commit/05829dc316e6c14f596939ced67b6f62386c92ca))
* send cookie checks, firewall answers and no-script notices to headless Chrome ([32e3a5a](https://github.com/samgozman/refetch/commit/32e3a5a5533bd1c80826c84a38a707169eff8cb4))
* sort THIRD_PARTY_NOTICES the same way on every machine ([96ca5e9](https://github.com/samgozman/refetch/commit/96ca5e99bbecaf409d497292e71458981e539fd4))
* tell Anubis challenges and unsupported-browser notices from the page ([738972d](https://github.com/samgozman/refetch/commit/738972d57813f18651ce0b7994644907a6dd57ed))
* update golang.org/x/net to v0.64.0 for GO-2026-7051 ([7b83a3e](https://github.com/samgozman/refetch/commit/7b83a3e4375488aa9b9bfc94c9616ae034cc08fb))
* wait out slow challenges and read the page behind them once it has loaded ([8ececd0](https://github.com/samgozman/refetch/commit/8ececd0d47dc2a5c329dc3174eb15fd4201b80fb))

## [0.5.1](https://github.com/samgozman/refetch/compare/v0.5.0...v0.5.1) (2026-11-30)


### Bug Fixes

* tell stale sessions to reload, skip unclearable challenges and block pages ([d385c32](https://github.com/samgozman/refetch/commit/d385c324a5f82e9f8b9b217c56feda0b212a66f6))

## [0.5.0](https://github.com/samgozman/refetch/compare/v0.4.0...v0.5.0) (2026-11-24)


### Features

* return files as bytes from Fetcher.Get with RawFiles ([#17](https://github.com/samgozman/refetch/issues/17)) ([d6f43c7](https://github.com/samgozman/refetch/commit/d6f43c78838dcdcd608588b6d6d91c76def9b17c))

## [0.4.0](https://github.com/samgozman/refetch/compare/v0.3.0...v0.4.0) (2026-11-20)


### Features

* read archived copies of failed pages, Bloomberg articles and Cloudflare-protected pages ([#14](https://github.com/samgozman/refetch/issues/14)) ([1f609e6](https://github.com/samgozman/refetch/commit/1f609e6fd73bd15c0fc43499c0b1c38ba86ce461))
* read Bluesky, Mastodon, YouTube and Medium; note login walls and soft 404s ([#13](https://github.com/samgozman/refetch/issues/13)) ([887a242](https://github.com/samgozman/refetch/commit/887a242b26ec9680066a27ff8f7e7a699ade5f67))

## [0.3.0](https://github.com/samgozman/refetch/compare/v0.2.0...v0.3.0) (2026-11-15)


### Features

* drive headless Chrome over the DevTools pipe; read slow pages at the deadline ([0c6d82c](https://github.com/samgozman/refetch/commit/0c6d82c25f7a544ab797be6b5546676895a7865f))
* fall back to a page's schema.org structured data ([0c6d82c](https://github.com/samgozman/refetch/commit/0c6d82c25f7a544ab797be6b5546676895a7865f))
* leave site navigation, footers and sidebars out of the Markdown ([0c6d82c](https://github.com/samgozman/refetch/commit/0c6d82c25f7a544ab797be6b5546676895a7865f))
* read Google Docs, Sheets, Slides and Drive files through their export addresses ([0c6d82c](https://github.com/samgozman/refetch/commit/0c6d82c25f7a544ab797be6b5546676895a7865f))
* read PDFs and Word, Excel and PowerPoint files as Markdown ([0c6d82c](https://github.com/samgozman/refetch/commit/0c6d82c25f7a544ab797be6b5546676895a7865f))
* read Stack Exchange, Discourse topics and long GitHub issues through their APIs ([0c6d82c](https://github.com/samgozman/refetch/commit/0c6d82c25f7a544ab797be6b5546676895a7865f))
* read the text of web components' shadow roots ([0c6d82c](https://github.com/samgozman/refetch/commit/0c6d82c25f7a544ab797be6b5546676895a7865f))
* say when a page read is a login wall or next to empty ([0c6d82c](https://github.com/samgozman/refetch/commit/0c6d82c25f7a544ab797be6b5546676895a7865f))
* send hosts that only headless Chrome can read straight to it ([0c6d82c](https://github.com/samgozman/refetch/commit/0c6d82c25f7a544ab797be6b5546676895a7865f))
* try the plain client when the Chrome-like client is refused ([0c6d82c](https://github.com/samgozman/refetch/commit/0c6d82c25f7a544ab797be6b5546676895a7865f))


### Bug Fixes

* decode pages in legacy charsets to UTF-8 ([0c6d82c](https://github.com/samgozman/refetch/commit/0c6d82c25f7a544ab797be6b5546676895a7865f))
* give a captcha wall one more try with headers in another order ([0c6d82c](https://github.com/samgozman/refetch/commit/0c6d82c25f7a544ab797be6b5546676895a7865f))
* make headless Chrome look like the installed Chrome, in every frame and worker ([0c6d82c](https://github.com/samgozman/refetch/commit/0c6d82c25f7a544ab797be6b5546676895a7865f))
* read pages whose content is in &lt;noscript&gt; or hidden until scripts run ([0c6d82c](https://github.com/samgozman/refetch/commit/0c6d82c25f7a544ab797be6b5546676895a7865f))
* send Chrome's full navigation headers, matched to the TLS profile ([0c6d82c](https://github.com/samgozman/refetch/commit/0c6d82c25f7a544ab797be6b5546676895a7865f))
* update brotli, compress and x/net past reported vulnerabilities ([0c6d82c](https://github.com/samgozman/refetch/commit/0c6d82c25f7a544ab797be6b5546676895a7865f))

## [0.2.0](https://github.com/samgozman/refetch/compare/v0.1.1...v0.2.0) (2026-10-24)


### Features

* fetch_page render true forces headless Chrome, even for a page the HTTP clients read ([#6](https://github.com/samgozman/refetch/issues/6)) ([b5996a6](https://github.com/samgozman/refetch/commit/b5996a66624b54bf4eae28fb73fe1fb42dfd001c))
* fetch_page returns Markdown, links and tables kept ([#7](https://github.com/samgozman/refetch/issues/7)) ([714fd7f](https://github.com/samgozman/refetch/commit/714fd7f410b278b06e56bb25d282d21fd856687c))
* run in Linux containers ([#4](https://github.com/samgozman/refetch/issues/4)) ([0cf778e](https://github.com/samgozman/refetch/commit/0cf778eabf2d4758eefed3b2442786496a995c9f))


### Bug Fixes

* refuse PDFs, images and other files with a clear error instead of their bytes ([#6](https://github.com/samgozman/refetch/issues/6)) ([b5996a6](https://github.com/samgozman/refetch/commit/b5996a66624b54bf4eae28fb73fe1fb42dfd001c))
* send a Cloudflare challenge that arrives as HTTP 403 to headless Chrome ([#6](https://github.com/samgozman/refetch/issues/6)) ([b5996a6](https://github.com/samgozman/refetch/commit/b5996a66624b54bf4eae28fb73fe1fb42dfd001c))

## [0.1.1](https://github.com/samgozman/refetch/compare/v0.1.0...v0.1.1) (2026-10-22)


### Bug Fixes

* **doctor:** read the Claude Code profile in CLAUDE_CONFIG_DIR, not always ~/.claude ([298f20b](https://github.com/samgozman/refetch/commit/298f20b12999c8f6798536446da823b9ecc491fc))

## 0.1.0 (2026-10-22)


### Features

* Claude Code plugin with hooks, shim, doctor and hand-off ([c522da4](https://github.com/samgozman/refetch/commit/c522da44ee726bad1653ac0dd9b816920c365a36))
* **doctor:** warn when refetch is more than one minor version behind ([f68a72b](https://github.com/samgozman/refetch/commit/f68a72b51b1491977831ffb2460366179405044f))
* fetcher, MCP server, event store and stats report ([3e90411](https://github.com/samgozman/refetch/commit/3e904114e2c7d417b6db4cb352cb0da45489af0d))
* headless Chrome step for challenge and JavaScript-only pages ([cf1c3bd](https://github.com/samgozman/refetch/commit/cf1c3bd10377c20cfe9d37741657f9991753af97))
* **render:** render_timeout defaults to 15s ([70ca8ca](https://github.com/samgozman/refetch/commit/70ca8ca463bff588d23c47ae9193fa4bd1027c5f))


### Bug Fixes

* concurrent store creation, small pages, and the e2e compatibility run ([5c21004](https://github.com/samgozman/refetch/commit/5c210047618e982d309acd3892321dc58eedab1b))
* **deps:** circl 1.6.3 (GO-2026-4550) and compress 1.18.7 ([92c4aec](https://github.com/samgozman/refetch/commit/92c4aecaf180e42f9a1b4605507d18ed5cb01e80))
* detect AWS WAF 202 challenges, empty summaries and script-only pages ([1bfe14a](https://github.com/samgozman/refetch/commit/1bfe14a1473fec134124e1cb41f5fd818f81904d))
* **fetch:** refuse every special-purpose address, including embedded IPv4 ([ce1d748](https://github.com/samgozman/refetch/commit/ce1d7482bf9f6fb5632476e6d1d74f09ef72d5cb))
* **fetch:** refuse this machine's own addresses and Azure's WireServer ([d1e40a0](https://github.com/samgozman/refetch/commit/d1e40a09951fb02113c890003f60cc9c71a01af2))
* **fetch:** refuse zoned IPv6 addresses in the public-only check ([1e27efd](https://github.com/samgozman/refetch/commit/1e27efd7f20e1a6c2ce91cbb233a2ac162804d84))
* **hook:** ignore forged batch error lines and fence page text with a nonce ([d142764](https://github.com/samgozman/refetch/commit/d142764ccb2e6f650112d4d5538ae3cbbf493809))
* **hook:** quote batch failure reasons only as fixed categories ([5bc7659](https://github.com/samgozman/refetch/commit/5bc76590660594b44a435a4b166a19fb829224e2))
* install the plugin from a release branch and check the cached binary on every run ([d025a0a](https://github.com/samgozman/refetch/commit/d025a0add3d5c4fcffe87c96e66ab124b612cdd8))
* **render:** always kill Chrome's process group, close proxy tunnels, sweep stale profiles ([e889ce6](https://github.com/samgozman/refetch/commit/e889ce68e72a19b3885cd75a3f5a5b1352cc6a96))
* **render:** never run headless Chrome as root ([a7c6eba](https://github.com/samgozman/refetch/commit/a7c6ebaa6703fa88b2023be15b0c6ea0ef5ad1d8))
* **shim:** run a Homebrew refetch only from fixed Homebrew directories ([33ad3ff](https://github.com/samgozman/refetch/commit/33ad3ffd6e7607d5f3af05c100bf97bec086dc59))
* **stats:** count a denied WebFetch followed by fetch_page as a picked-up read ([e828783](https://github.com/samgozman/refetch/commit/e828783443eb9053f1bd93be14cc9f5d12fe0303))
* **store:** strip query strings from URLs in stored errors, events.db 0600 ([196b875](https://github.com/samgozman/refetch/commit/196b87550c76370764d725c6ddc0f6288581f957))
