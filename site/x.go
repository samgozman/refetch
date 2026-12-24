package site

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/samgozman/refetch/fetch"
)

// xPost matches a post's path: the account (or X's own "i" and "i/web") and
// the post id, whatever photo or video of it the address goes on to name.
var xPost = regexp.MustCompile(`^/(i/web|[A-Za-z0-9_]{1,15})/status(?:es)?/([0-9]{1,20})(?:/|$)`)

// x reads a post from the oEmbed API X runs for sites that quote posts, as
// its page shows signed-out readers without JavaScript only a notice.
func x(u *url.URL) *Route {
	host := strings.TrimPrefix(strings.TrimPrefix(strings.ToLower(u.Hostname()), "www."), "mobile.")
	m := xPost.FindStringSubmatch(u.Path)
	if m == nil || host != "x.com" && host != "twitter.com" {
		return nil
	}
	post := "https://x.com/" + strings.TrimSuffix(m[1], "/web") + "/status/" + m[2]
	return &Route{Name: "X oEmbed API", Read: func(ctx context.Context, get Getter) (string, error) {
		body, err := get(ctx, "https://publish.x.com/oembed?dnt=1&omit_script=1&url="+url.QueryEscape(post))
		if err != nil {
			return "", err
		}
		return xMarkdown(body, post)
	}}
}

func xMarkdown(body []byte, post string) (string, error) {
	var v struct {
		Author string `json:"author_name"`
		HTML   string `json:"html"`
	}
	if err := json.Unmarshal(body, &v); err != nil {
		return "", fmt.Errorf("decoding the post: %w", err)
	}
	base, _ := url.Parse(post)
	md := strings.TrimSpace(fetch.FullMarkdown([]byte(v.HTML), "text/html", base))
	if md == "" {
		return "", errors.New("the API returned no text for this post")
	}
	return fmt.Sprintf("# Post by %s\n\n%s\n\nReplies, counts and the rest of a long post are not included.", oneLine(v.Author), md), nil
}
