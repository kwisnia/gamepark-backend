package sanitizer

import (
	"regexp"

	"github.com/microcosm-cc/bluemonday"
)

var ugcPolicy *bluemonday.Policy

func init() {
	p := bluemonday.UGCPolicy()
	p.AllowAttrs("data-spoiler").OnElements("span")
	p.AllowStyles("margin-left", "text-align").OnElements("p", "h1", "h2", "h3", "h4", "h5", "h6", "img")
	p.AllowAttrs("data-youtube-video").OnElements("div")
	p.AllowElements("iframe")
	p.AllowAttrs("width").Matching(bluemonday.Number).OnElements("iframe")
	p.AllowAttrs("height").Matching(bluemonday.Number).OnElements("iframe")
	p.AllowAttrs("frameborder").Matching(bluemonday.Number).OnElements("iframe")
	p.AllowAttrs("allow").Matching(regexp.MustCompile(`^[a-zA-Z0-9; -]*$`)).OnElements("iframe")
	p.AllowAttrs("allowfullscreen", "autoplay", "disablekbcontrols", "enableiframeapi", "endtime", "ivloadpolicy", "loop", "modestbranding", "origin", "playlist", "start").OnElements("iframe")
	p.AllowAttrs("src").Matching(regexp.MustCompile(`^https://(www\.)?(youtube\.com|youtube-nocookie\.com)/embed/[A-Za-z0-9_-]+(\?[A-Za-z0-9_=&%-]*)?$`)).OnElements("iframe")
	ugcPolicy = p
}

// SanitizeHTML sanitizes user-generated HTML using an immutable, thread-safe bluemonday policy.
func SanitizeHTML(html string) string {
	return ugcPolicy.Sanitize(html)
}
