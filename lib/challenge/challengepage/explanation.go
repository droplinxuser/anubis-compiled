package challengepage

import (
	"html"
	"regexp"
)

//go:generate go tool github.com/a-h/templ/cmd/templ generate

// wikipediaLink matches an escaped Wikipedia anchor tag in translated text.
var wikipediaLink = regexp.MustCompile(`&lt;a href=&#34;https://[a-z-]{2,12}\.wikipedia\.org/wiki/[A-Za-z0-9_-]+&#34;&gt;(.*?)&lt;/a&gt;`)

// explanationHTML escapes translated text.  The challenge page links
// nowhere (uss): a translation that still carries the upstream Wikipedia
// anchor keeps only the anchor's text.  Translations are
// community-contributed, so they are never rendered as raw HTML.
func explanationHTML(text string) string {
	return wikipediaLink.ReplaceAllString(html.EscapeString(text), `$1`)
}
