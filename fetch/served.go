package fetch

import (
	"net/url"
	"regexp"
	"strings"
)

// mdTarget matches a link's target in Markdown: after "](", in a reference
// definition, or in an HTML tag; one level of parentheses may be in it.
var mdTarget = regexp.MustCompile(`(\]\(\s*<?|^\s{0,3}\[[^\]]+\]:\s+<?|(?:href|src)=["']?)((?:[^\s()<>"']|\([^\s()]*\))+)`)

// ServedMarkdown is Markdown a site wrote, from address, with its links as
// Markdown leaves a page's: absolute, and without a target unless that is
// http, https or mailto. Code blocks stay as written.
func ServedMarkdown(md []byte, address string) []byte {
	base, err := url.Parse(address)
	if err != nil {
		return md
	}
	var b strings.Builder
	fence := ""
	for line := range strings.Lines(string(md)) {
		mark := strings.TrimSpace(line)
		switch {
		case fence != "":
			if strings.HasPrefix(mark, fence) {
				fence = ""
			}
		case strings.HasPrefix(mark, "```"), strings.HasPrefix(mark, "~~~"):
			fence = mark[:len(mark)-len(strings.TrimLeft(mark, mark[:1]))]
		default:
			line = mdTarget.ReplaceAllStringFunc(line, func(m string) string {
				p := mdTarget.FindStringSubmatch(m)
				return p[1] + servedTarget(p[2], base)
			})
		}
		b.WriteString(line)
	}
	return []byte(b.String())
}

func servedTarget(target string, base *url.URL) string {
	if strings.HasPrefix(target, "#") {
		return target
	}
	u, err := base.Parse(target)
	if err != nil || u.Scheme != "http" && u.Scheme != "https" && u.Scheme != "mailto" {
		return ""
	}
	return u.String()
}
