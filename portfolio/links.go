package portfolio

import (
	"cmp"
	"net/url"
	"regexp"
	"strings"
)

var bareURL = regexp.MustCompile(`https?://[^\s<>"]+`)

// hyperlink renders text that opens target when clicked, in terminals that
// support it. Text defaults to the target.
func hyperlink(target, text string) string {
	text = cmp.Or(text, target)
	if target == "" {
		return text
	}
	return linkStyle.Hyperlink(target).Render(text)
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
