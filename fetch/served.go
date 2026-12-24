package fetch

import (
	"html"
	"net/url"
	"regexp"
	"strings"
)

const targetChars = `((?:[^\s()<>"']|\([^\s()]*\))+)`

// Where Markdown and the HTML in it name a link's target: inline links and
// attributes, reference definitions (their target needs a URL's
// punctuation, as "[Note]: see below" is text) and autolinks.
var (
	mdInline   = regexp.MustCompile(`(?i)(\]\(\s*<?|(?:href|src|action)\s*=\s*["']?\s*)` + targetChars)
	mdRef      = regexp.MustCompile(`(?m)(^[ \t>*+\-]*(?:\d{1,9}[.)][ \t]+)?\[[^\]^\n][^\]\n]*\]:\s*<?)([^\s<>]*[/:.#][^\s<>]*)`)
	mdAutolink = regexp.MustCompile(`(<)([A-Za-z][A-Za-z0-9+.\-]{1,31}:[^\s<>]*)`)
	mdFence    = regexp.MustCompile("^([ \t]*)(`{3,}|~{3,})([^\n]*)")
)

// ServedMarkdown is Markdown a site wrote, from address, with its links as
// Markdown leaves a page's: absolute, and without a target unless that is
// http, https or mailto. Code blocks stay as written, and the whole stays
// within MaxBytes.
func ServedMarkdown(md []byte, address string) []byte {
	base, err := url.Parse(address)
	if err != nil {
		return nil
	}
	s := &servedLinks{m: &markdown{base: base}, room: MaxBytes}
	var out, text strings.Builder
	fence, nested := "", false
	flush := func() {
		out.WriteString(s.clean(text.String(), nested))
		text.Reset()
	}
	for line := range strings.Lines(string(md)) {
		f := mdFence.FindStringSubmatch(line)
		deep := len(f) > 0 && (len(f[1]) > 3 || strings.Contains(f[1], "\t"))
		switch {
		case fence == "" && f != nil && (f[2][0] == '~' || !strings.Contains(f[3], "`")):
			flush()
			fence, nested = f[2], deep
		case fence != "" && f != nil && strings.HasPrefix(f[2], fence) && strings.TrimSpace(f[3]) == "" && deep == nested:
			if nested {
				text.WriteString(line)
				flush()
			} else {
				out.WriteString(line)
			}
			fence, nested = "", false
			continue
		}
		if fence != "" && !nested {
			out.WriteString(line)
		} else {
			text.WriteString(line)
		}
	}
	flush()
	got := out.String()
	return []byte(strings.ToValidUTF8(got[:min(len(got), MaxBytes)], ""))
}

// servedLinks rewrites link targets; room is how much they may still grow.
type servedLinks struct {
	m    *markdown
	room int
}

// clean rewrites the targets in text. A fence indented like a list item's
// may be no fence to another reader, so its code loses only unsafe targets.
func (s *servedLinks) clean(text string, code bool) string {
	for _, re := range []*regexp.Regexp{mdInline, mdRef, mdAutolink} {
		text = re.ReplaceAllStringFunc(text, func(match string) string {
			p := re.FindStringSubmatch(match)
			raw := html.UnescapeString(p[2])
			if strings.HasPrefix(raw, "#") {
				return match
			}
			if s.room <= 0 {
				return p[1]
			}
			target := s.m.href(raw)
			if code && target != "" {
				return match
			}
			s.room -= len(target)
			return p[1] + target
		})
	}
	return text
}
