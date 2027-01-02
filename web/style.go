package web

import (
	"context"
	_ "embed"
	"io"

	"github.com/TecharoHQ/anubis/internal"
	"github.com/a-h/templ"
)

//go:embed page.css
var pageCSS string

var pageStyleElement = internal.PrecompressedText("<style>\n" + pageCSS + "</style>")

// pageStyle renders the page's styles (uss: a file of its own, so that they are
// compressed once instead of for every visitor).
func pageStyle() templ.Component {
	return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		_, err := io.WriteString(w, pageStyleElement)
		return err
	})
}
