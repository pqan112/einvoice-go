// Package product is the bff product module: typed-client handlers for /api/products (no reverse proxy).
package product

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/pqan/einvoice/libs/dto"
	"github.com/pqan/einvoice/libs/filters"
	"github.com/pqan/einvoice/libs/listquery"
	"github.com/pqan/einvoice/libs/productapi"
)

// createProduct answers POST /api/products with 201. bff checks the shape of the body (binding tags);
// product still owns the rules (unique sku) and bff repeats its error message.
func createProduct(client *productapi.Client) filters.HandlerFunc {
	// Closure: keeps client; Gin calls it once per request.
	return func(c *gin.Context) error {
		// Bind[T]: T is the type argument; c.ShouldBindJSON is a method value bound to c (passed, not called).
		req, err := filters.Bind[productapi.CreateProductRequest](c.ShouldBindJSON)
		if err != nil {
			return err
		}

		product, err := client.CreateProduct(c.Request.Context(), req)
		if err != nil {
			return err
		}
		dto.WriteJSON(c, http.StatusCreated, product)
		return nil
	}
}

// listProducts answers GET /api/products. bff checks the shape of the query (binding tags);
// product still owns the sortBy whitelist and bff repeats its 400 message.
func listProducts(client *productapi.Client) filters.HandlerFunc {
	// Closure: keeps client; Gin calls it once per request.
	return func(c *gin.Context) error {
		q, err := filters.Bind[listquery.Params](c.ShouldBindQuery)
		if err != nil {
			return err
		}

		page, err := client.ListProducts(c.Request.Context(), q)
		if err != nil {
			return err
		}
		dto.WriteJSON(c, http.StatusOK, page)
		return nil
	}
}

// getProduct answers GET /api/products/{id} by calling product through the typed client.
func getProduct(client *productapi.Client) filters.HandlerFunc {
	// Closure: keeps client; Gin calls it once per request.
	return func(c *gin.Context) error {
		p, err := filters.Bind[productapi.IDParam](c.ShouldBindUri)
		if err != nil {
			return err
		}

		product, err := client.GetProduct(c.Request.Context(), p.ID)
		if err != nil {
			return err
		}
		dto.WriteJSON(c, http.StatusOK, product)
		return nil
	}
}

// updateProduct answers PUT /api/products/{id}. bff checks the shape of the body (binding tags);
// product owns the rules (404 for a missing product, 409 for a taken sku) and bff repeats its message.
func updateProduct(client *productapi.Client) filters.HandlerFunc {
	// Closure: keeps client; Gin calls it once per request.
	return func(c *gin.Context) error {
		p, err := filters.Bind[productapi.IDParam](c.ShouldBindUri)
		if err != nil {
			return err
		}
		req, err := filters.Bind[productapi.UpdateProductRequest](c.ShouldBindJSON)
		if err != nil {
			return err
		}

		product, err := client.UpdateProduct(c.Request.Context(), p.ID, req)
		if err != nil {
			return err
		}
		dto.WriteJSON(c, http.StatusOK, product)
		return nil
	}
}

// deleteProduct answers DELETE /api/products/{id}[?hard=true] with 204 and no body.
func deleteProduct(client *productapi.Client) filters.HandlerFunc {
	// Closure: keeps client; Gin calls it once per request.
	return func(c *gin.Context) error {
		p, err := filters.Bind[productapi.IDParam](c.ShouldBindUri)
		if err != nil {
			return err
		}
		q, err := filters.Bind[productapi.DeleteQuery](c.ShouldBindQuery)
		if err != nil {
			return err
		}

		if err := client.DeleteProduct(c.Request.Context(), p.ID, q.Hard); err != nil {
			return err
		}
		c.Status(http.StatusNoContent)
		return nil
	}
}
