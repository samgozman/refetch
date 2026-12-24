package site

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"net/url"
	"path"
	"regexp"
	"strings"

	"github.com/samgozman/refetch/fetch"
)

// ghBlob matches a file's page: owner, repository, then the branch and path.
var ghBlob = regexp.MustCompile(`^/([^/]+/[^/]+)/blob/([^/]+/.+)$`)

// githubFile reads a file from GitHub's raw address, as its page keeps the
// text in a form field that page text leaves out.
func githubFile(u *url.URL) *Route {
	m := ghBlob.FindStringSubmatch(u.Path)
	if host := strings.ToLower(u.Hostname()); m == nil || host != "github.com" && host != "www.github.com" {
		return nil
	}
	// The branch may hold a slash, so GitHub is left to tell it from the path.
	raw := (&url.URL{Scheme: "https", Host: "github.com", Path: "/" + m[1] + "/raw/" + m[2]}).String()
	_, name, _ := strings.Cut(m[2], "/")
	return &Route{Name: "GitHub raw file", Read: func(ctx context.Context, get Getter) (string, error) {
		body, err := get(ctx, raw)
		if err != nil {
			return "", err
		}
		text := strings.TrimRight(string(body), "\n")
		ext := strings.ToLower(strings.TrimPrefix(path.Ext(name), "."))
		if ext == "md" || ext == "markdown" || ext == "mdx" {
			return strings.TrimSpace(text), nil
		}
		fence := "```"
		for strings.Contains(text, fence) {
			fence += "`"
		}
		if strings.ContainsFunc(ext, func(r rune) bool { return (r < 'a' || r > 'z') && (r < '0' || r > '9') }) {
			ext = ""
		}
		return fmt.Sprintf("# %s\n\n%s%s\n%s\n%s", oneLine(name), fence, ext, text, fence), nil
	}}
}

// hnMaxDepth is the deepest reply still set in from its parent.
const hnMaxDepth = 6

type hnItem struct {
	Author   *string  `json:"author"`
	Title    string   `json:"title"`
	URL      string   `json:"url"`
	Text     string   `json:"text"`
	Points   int      `json:"points"`
	Created  string   `json:"created_at"`
	Children []hnItem `json:"children"`
}

// hackerNews reads a story or comment with its whole thread from the
// search API Hacker News points readers to, as the site itself turns
// automated readers away after a few pages.
func hackerNews(u *url.URL) *Route {
	id := u.Query().Get("id")
	if strings.ToLower(u.Hostname()) != "news.ycombinator.com" || u.Path != "/item" || id == "" ||
		strings.ContainsFunc(id, func(r rune) bool { return r < '0' || r > '9' }) {
		return nil
	}
	return &Route{Name: "Hacker News search API", Read: func(ctx context.Context, get Getter) (string, error) {
		body, err := get(ctx, "https://hn.algolia.com/api/v1/items/"+id)
		if err != nil {
			return "", err
		}
		var it hnItem
		if err := json.Unmarshal(body, &it); err != nil {
			return "", fmt.Errorf("decoding its answer: %w", err)
		}
		if it.Author == nil {
			return "", errors.New("the API has no such item")
		}
		return it.markdown(), nil
	}}
}

func (it hnItem) count() int {
	n := 0
	for _, c := range it.Children {
		if c.Author != nil {
			n++
		}
		n += c.count()
	}
	return n
}

func (it hnItem) markdown() string {
	var b strings.Builder
	day, _, _ := strings.Cut(it.Created, "T")
	if it.Title != "" {
		fmt.Fprintf(&b, "# %s\n\n", oneLine(it.Title))
		if it.URL != "" {
			b.WriteString(oneLine(it.URL) + "\n\n")
		}
		fmt.Fprintf(&b, "%d points by %s · %s · %d comments\n", it.Points, oneLine(*it.Author), day, it.count())
	} else {
		fmt.Fprintf(&b, "# Comment by %s\n\n%s · %d replies\n", oneLine(*it.Author), day, it.count())
	}
	if text := hnText(it.Text); text != "" {
		b.WriteString("\n" + text + "\n")
	}
	if len(it.Children) > 0 {
		b.WriteString("\n## Comments\n")
	}
	for _, c := range it.Children {
		c.thread(&b, 0)
	}
	return strings.TrimSpace(b.String())
}

// thread writes a comment and its replies, each level quoted once more. A
// deleted comment leaves only its replies.
func (it hnItem) thread(b *strings.Builder, depth int) {
	if it.Author != nil {
		day, _, _ := strings.Cut(it.Created, "T")
		prefix := strings.Repeat("> ", min(depth, hnMaxDepth))
		b.WriteString("\n")
		for line := range strings.SplitSeq(fmt.Sprintf("**%s** · %s\n\n%s", oneLine(*it.Author), day, hnText(it.Text)), "\n") {
			b.WriteString(strings.TrimRight(prefix+line, " ") + "\n")
		}
	}
	for _, c := range it.Children {
		c.thread(b, depth+1)
	}
}

func hnText(htmlText string) string {
	if htmlText == "" {
		return ""
	}
	base, _ := url.Parse("https://news.ycombinator.com/")
	return strings.TrimSpace(fetch.FullMarkdown([]byte(htmlText), "text/html", base))
}
