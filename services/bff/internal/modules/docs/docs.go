// Package docs embeds the OpenAPI specs of the platform and serves the docs routes.
// bff is the only service with docs: invoice (and later product, ...) only own their spec file, kept here.
package docs

import (
	_ "embed"

	"github.com/gin-gonic/gin"

	"github.com/pqan/einvoice/libs/openapi"
)

// Spec is the hand-written openapi.yaml of bff, compiled into the binary.
//
//go:embed openapi.yaml
var Spec []byte

// InvoiceSpec is the spec of the invoice service. Its servers entry (../..) is relative to the URL below.
//
//go:embed invoice.openapi.yaml
var InvoiceSpec []byte

// Register adds the bff Swagger UI under prefix; the dropdown also lists the invoice spec.
func Register(r gin.IRoutes, prefix string) {
	invoiceDocs := prefix + "/docs/invoice"
	openapi.RegisterSpec(r, invoiceDocs, InvoiceSpec)
	invoiceLink := openapi.Link{Name: "eInvoice invoice API", URL: invoiceDocs + "/openapi.yaml"}
	openapi.Register(r, prefix, "eInvoice bff API", Spec, invoiceLink)
}
