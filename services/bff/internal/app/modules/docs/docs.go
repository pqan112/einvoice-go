// Package docs embeds the OpenAPI spec of this service and serves its docs routes.
package docs

import (
	_ "embed"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/pqan/einvoice/libs/openapi"
)

// Spec is the hand-written openapi.yaml, compiled into the binary.
//
//go:embed openapi.yaml
var Spec []byte

// Register adds the bff docs under prefix, plus the invoice spec forwarded through invoiceProxy.
// The browser only reaches bff (in Docker invoice is private, and a call to another port needs CORS),
// so /<prefix>/docs/invoice/openapi.yaml reaches invoice as /openapi.yaml.
func Register(r gin.IRoutes, prefix string, invoiceProxy http.Handler) {
	invoiceDocs := prefix + "/docs/invoice"
	invoiceLink := openapi.Link{Name: "eInvoice invoice API", URL: invoiceDocs + "/openapi.yaml"}
	openapi.Register(r, prefix, "eInvoice bff API", Spec, invoiceLink)
	r.GET(invoiceDocs+"/openapi.yaml", gin.WrapH(http.StripPrefix(invoiceDocs, invoiceProxy)))
}
