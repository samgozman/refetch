package site

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"encoding/xml"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// YouTube's app API as its Android app calls it. The caption addresses in
// a watch page answer with nothing unless a token from the page's scripts
// comes with them; the ones this API gives need none (Dec 2026).
const (
	ytPlayerAPI  = "https://www.youtube.com/youtubei/v1/player?prettyPrint=false"
	ytAppVersion = "20.10.38"
	ytAppAgent   = "com.google.android.youtube/" + ytAppVersion + " (Linux; U; Android 11) gzip"
	ytCaptions   = "https://www.youtube.com/api/timedtext?"
	ytParagraph  = 30_000 // a transcript paragraph, in milliseconds
)

type ytTrack struct {
	URL  string `json:"baseUrl"`
	Lang string `json:"languageCode"`
	Kind string `json:"kind"` // "asr" when YouTube generated it
}

// ytTranscript is a video's captions as a Markdown section, or "" when
// there is no poster, no captions or any step fails: written English
// first, then generated English, then the generated ones of its language.
func ytTranscript(ctx context.Context, id string, get Getter, post Poster) string {
	if post == nil || get == nil {
		return ""
	}
	ask, err := json.Marshal(map[string]any{"videoId": id, "context": map[string]any{"client": map[string]any{
		"clientName": "ANDROID", "clientVersion": ytAppVersion, "androidSdkVersion": 30, "hl": "en",
	}}})
	if err != nil {
		return ""
	}
	raw, err := post(ctx, ytPlayerAPI, ytAppAgent, ask)
	if err != nil {
		return ""
	}
	var res struct {
		Captions struct {
			List struct {
				Tracks []ytTrack `json:"captionTracks"`
			} `json:"playerCaptionsTracklistRenderer"`
		} `json:"captions"`
	}
	if json.Unmarshal(raw, &res) != nil || len(res.Captions.List.Tracks) == 0 {
		return ""
	}
	tracks := res.Captions.List.Tracks
	rank := func(t ytTrack) int {
		english, generated := strings.HasPrefix(t.Lang, "en"), t.Kind == "asr"
		switch {
		case english && !generated:
			return 0
		case english:
			return 1
		case generated:
			return 2
		}
		return 3
	}
	t := slices.MinFunc(tracks, func(a, b ytTrack) int { return rank(a) - rank(b) })
	if !strings.HasPrefix(t.URL, ytCaptions) {
		return ""
	}
	body, err := get(ctx, t.URL)
	if err != nil {
		return ""
	}
	text := captionText(body)
	if text == "" {
		return ""
	}
	label := oneLine(t.Lang)
	if t.Kind == "asr" {
		label += ", auto-generated"
	}
	return fmt.Sprintf("## Transcript (%s)\n\n%s", label, text)
}

// captionText lays timed captions (<p t="milliseconds">) out as paragraphs
// of about half a minute, each led by its time.
func captionText(body []byte) string {
	var b strings.Builder
	var words []string
	start := -1
	flush := func() {
		if len(words) > 0 {
			fmt.Fprintf(&b, "[%s] %s\n\n", clock(start/1000), strings.Join(words, " "))
		}
		words, start = nil, -1
	}
	for _, c := range captions(body) {
		if start >= 0 && c.at-start >= ytParagraph {
			flush()
		}
		if start < 0 {
			start = c.at
		}
		words = append(words, c.text)
	}
	flush()
	return strings.TrimSpace(b.String())
}

type caption struct {
	at   int // milliseconds
	text string
}

// captions reads the text of each <p>, with the words that generated
// captions nest in it, and the time it starts at.
func captions(body []byte) []caption {
	dec := xml.NewDecoder(bytes.NewReader(body))
	var out []caption
	at, depth := 0, 0
	for {
		tok, err := dec.Token()
		if err != nil {
			return out
		}
		switch el := tok.(type) {
		case xml.StartElement:
			if depth == 0 && el.Name.Local != "p" {
				continue
			}
			depth++
			for _, a := range el.Attr {
				if depth == 1 && a.Name.Local == "t" {
					at, _ = strconv.Atoi(a.Value)
				}
			}
		case xml.EndElement:
			depth = max(depth-1, 0)
		case xml.CharData:
			if f := strings.Fields(string(el)); depth > 0 && len(f) > 0 {
				out = append(out, caption{at, strings.Join(f, " ")})
			}
		}
	}
}
