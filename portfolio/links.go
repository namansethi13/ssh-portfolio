package portfolio

import (
	"net/url"
	"regexp"
	"strings"
)

var bareURL = regexp.MustCompile(`https?://[^\s<>"]+`)

// urlHyphen stands for a hyphen in a URL until the text is wrapped, because
// wrapping would break the URL there.
const urlHyphen = "\uE000"

// hyperlink renders a URL that opens when clicked. Text, if given, comes before
// the URL. The URL is always shown because some terminals, like the macOS one,
// only open URLs they can see, and only if they are on a single line.
func hyperlink(target, text string) string {
	if target == "" {
		return text
	}
	visible := strings.ReplaceAll(strings.TrimPrefix(target, "mailto:"), "-", urlHyphen)
	url := linkStyle.Hyperlink(target).Render(visible)
	if text == "" || text == target {
		return url
	}
	return text + " (" + url + ")"
}

// linkify makes the URLs in plain text clickable.
func linkify(s string) string {
	return bareURL.ReplaceAllStringFunc(s, func(match string) string {
		target := strings.TrimRight(match, ".,;:!?'")
		// A closing bracket belongs to the URL only if it was opened there.
		if strings.HasSuffix(target, ")") && !strings.Contains(target, "(") {
			target = strings.TrimRight(target, ").,;:!?'")
		}
		return hyperlink(target, "") + match[len(target):]
	})
}

// resolveURL makes ref absolute. It returns "" for anything that isn't a web
// or email link.
func resolveURL(base, ref string) string {
	b, err := url.Parse(base)
	if err != nil {
		return ""
	}
	u, err := b.Parse(strings.TrimSpace(ref))
	if err != nil {
		return ""
	}
	switch u.Scheme {
	case "http", "https", "mailto":
		return u.String()
	}
	return ""
}
