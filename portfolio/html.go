package portfolio

import (
	"html"
	"regexp"
	"strings"
)

var (
	listItemTag = regexp.MustCompile(`(?i)\s*<li\b[^>]*>\s*`)
	breakTag    = regexp.MustCompile(`(?i)<(br|/p|/div|/ul|/ol|/h[1-6])\b[^>]*>`)
	anchor      = regexp.MustCompile(`(?is)<a\b[^>]*?\bhref\s*=\s*(?:"([^"]*)"|'([^']*)')[^>]*>(.*?)</a\s*>`)
	anyTag      = regexp.MustCompile(`</?[a-zA-Z][^>]*>`)
	blankLines  = regexp.MustCompile(`\n[ \t]*\n\s*\n`)
)

// htmlToText flattens the HTML that blog posts may contain, keeping links
// clickable.
func htmlToText(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = listItemTag.ReplaceAllString(s, "\n- ")
	s = breakTag.ReplaceAllString(s, "\n")

	var out strings.Builder
	end := 0
	for _, a := range anchor.FindAllStringSubmatchIndex(s, -1) {
		out.WriteString(linkify(plain(s[end:a[0]])))
		m := anchor.FindStringSubmatch(s[a[0]:a[1]])
		href := html.UnescapeString(m[1] + m[2])
		text := strings.Join(strings.Fields(plain(m[3])), " ")
		out.WriteString(hyperlink(resolveURL(siteURL, href), text))
		end = a[1]
	}
	out.WriteString(linkify(plain(s[end:])))

	s = out.String()
	s = blankLines.ReplaceAllString(s, "\n\n")
	return strings.TrimSpace(s)
}

// plain removes tags and decodes entities.
func plain(s string) string {
	return html.UnescapeString(anyTag.ReplaceAllString(s, ""))
}
