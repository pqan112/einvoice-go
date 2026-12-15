// Package openapi serves a Swagger UI page for a service's OpenAPI spec.
package openapi

import (
	"bytes"
	"html/template"
	"net/http"

	"github.com/gin-gonic/gin"
)

// pageHTML loads Swagger UI from the unpkg CDN (version pinned), so the browser needs internet.
// html/template escapes Title in HTML and turns SpecURL into a JSON string in the JavaScript context.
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
    SwaggerUIBundle({
      url: {{.SpecURL}},
      dom_id: "#swagger-ui"
    });
  </script>
</body>
</html>
`

// page is parsed once. A parse error is a programmer error, so Must panics at start-up.
var page = template.Must(template.New("docs").Parse(pageHTML))

// DocsPath is the Swagger UI path under the prefix.
const DocsPath = "/docs"

// Register adds GET <prefix>/docs (Swagger UI) to r. The spec itself, <prefix>/openapi.yaml, is served by huma.
func Register(r gin.IRoutes, prefix, title string) {
	specURL := prefix + "/openapi.yaml"

	r.GET(prefix+DocsPath, func(c *gin.Context) {
		// Render into a buffer first so a template error can still become a 500.
		var buf bytes.Buffer
		data := struct {
			Title   string
			SpecURL string
		}{Title: title, SpecURL: specURL}
		if err := page.Execute(&buf, data); err != nil {
			c.String(http.StatusInternalServerError, "render docs page")
			return
		}
		c.Data(http.StatusOK, "text/html; charset=utf-8", buf.Bytes())
	})
}
