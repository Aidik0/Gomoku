// Package web embeds the static frontend assets (HTML, CSS, JavaScript) into
// the compiled binary using go:embed. Embedding means the single server binary
// contains everything it needs — there are no loose files to copy alongside it
// when deploying, which keeps the Docker image trivial.
package web

import (
	"embed"
	"io/fs"
	"net/http"
)

// staticFiles holds everything under static/ at compile time. The //go:embed
// directive on the line directly above the variable is what wires it up.
//
//go:embed static
var staticFiles embed.FS

// Handler returns an http.Handler that serves the embedded files, with the
// static/ prefix stripped so "/" maps to static/index.html.
func Handler() http.Handler {
	sub, err := fs.Sub(staticFiles, "static")
	if err != nil {
		// This can only fail if the embed path is wrong, which is a programming
		// error caught the first time the program runs.
		panic(err)
	}
	return http.FileServer(http.FS(sub))
}
