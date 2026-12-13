// Package openapi serves a service's OpenAPI spec and a Swagger UI page for it.
package openapi

import (
	"bytes"
	"html/template"
	"net/http"

	"github.com/gin-gonic/gin"
)

// pageHTML loads Swagger UI from the unpkg CDN (version pinned), so the browser needs internet.
// html/template escapes Title in HTML and turns URLs into a JSON array in the JavaScript context.
// The standalone preset and StandaloneLayout add the topbar with the spec dropdown (urls).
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
  <script src="https://unpkg.com/swagger-ui-dist@5.36.0/swagger-ui-standalone-preset.js"></script>
  <script>
    SwaggerUIBundle({
      urls: {{.URLs}},
      dom_id: "#swagger-ui",
      presets: [SwaggerUIBundle.presets.apis, SwaggerUIStandalonePreset],
      plugins: [SwaggerUIBundle.plugins.DownloadUrl],
      layout: "StandaloneLayout"
    });
  </script>
</body>
</html>
`

// page is parsed once. A parse error is a programmer error, so Must panics at start-up.
var page = template.Must(template.New("docs").Parse(pageHTML))

// Link is one entry of the Swagger UI spec dropdown. The json tags match the Swagger UI "urls" option.
type Link struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

// RegisterSpec adds only GET <prefix>/openapi.yaml, for a spec that is shown on a docs page of another service (bff).
func RegisterSpec(r gin.IRoutes, prefix string, spec []byte) {
	r.GET(prefix+"/openapi.yaml", func(c *gin.Context) {
		c.Data(http.StatusOK, "application/yaml", spec)
	})
}

// Register adds GET <prefix>/openapi.yaml (the raw spec) and GET <prefix>/docs (Swagger UI) to r.
// The page lists this spec first, then the extra specs in more (for example another service's spec).
func Register(r gin.IRoutes, prefix, title string, spec []byte, more ...Link) {
	RegisterSpec(r, prefix, spec)
	self := Link{Name: title, URL: prefix + "/openapi.yaml"}
	links := append([]Link{self}, more...)

	r.GET(prefix+"/docs", func(c *gin.Context) {
		// Render into a buffer first so a template error can still become a 500.
		var buf bytes.Buffer
		data := struct {
			Title string
			URLs  []Link
		}{Title: title, URLs: links}
		if err := page.Execute(&buf, data); err != nil {
			c.String(http.StatusInternalServerError, "render docs page")
			return
		}
		c.Data(http.StatusOK, "text/html; charset=utf-8", buf.Bytes())
	})
}
