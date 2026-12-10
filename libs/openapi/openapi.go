// Package openapi serves a service's OpenAPI spec and a Swagger UI page for it.
package openapi

import (
	"bytes"
	"html/template"
	"net/http"
)

// pageHTML loads Swagger UI from the unpkg CDN (version pinned), so the browser needs internet.
// html/template escapes Title in HTML and SpecURL in the JavaScript string.
const pageHTML = `<!DOCTYPE html>
<html>
<head>
  <meta charset="utf-8">
  <title>{{.Title}}</title>
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5.36.0/swagger-ui.css">
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://unpkg.com/swagger-ui-dist@5.36.0/swagger-ui-bundle.js"></script>
  <script>
    SwaggerUIBundle({url: {{.SpecURL}}, dom_id: "#swagger-ui"});
  </script>
</body>
</html>
`

// page is parsed once. A parse error is a programmer error, so Must panics at start-up.
var page = template.Must(template.New("docs").Parse(pageHTML))

// Register adds GET <prefix>/openapi.yaml (the raw spec) and GET <prefix>/docs (Swagger UI) to mux.
func Register(mux *http.ServeMux, prefix, title string, spec []byte) {
	specURL := prefix + "/openapi.yaml"

	mux.HandleFunc("GET "+specURL, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/yaml")
		_, _ = w.Write(spec)
	})

	mux.HandleFunc("GET "+prefix+"/docs", func(w http.ResponseWriter, _ *http.Request) {
		// Render into a buffer first so a template error can still become a 500.
		var buf bytes.Buffer
		data := struct{ Title, SpecURL string }{title, specURL}
		if err := page.Execute(&buf, data); err != nil {
			http.Error(w, "render docs page", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(buf.Bytes())
	})
}
