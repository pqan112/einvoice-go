package productapi

// CreateProductRequest is the body of POST /products. Money is in integer minor units (cents).
// The bounds match the DB column types and keep the amount math far from overflow.
type CreateProductRequest struct {
	Name        string  `json:"name" binding:"required,notblank,max=255"`
	Description *string `json:"description" binding:"omitempty,max=2000"`
	SKU         string  `json:"sku" binding:"required,notblank,max=100"`
	Unit        string  `json:"unit" binding:"required,notblank,max=50"`
	Price       int64   `json:"price" binding:"gte=0,lte=1000000000"`
	VATRate     int32   `json:"vatRate" binding:"gte=0,lte=100"`
}

// UpdateProductRequest is the body of PUT /products/{id}. Same shape as create: the client sends the whole product.
type UpdateProductRequest struct {
	Name        string  `json:"name" binding:"required,notblank,max=255"`
	Description *string `json:"description" binding:"omitempty,max=2000"`
	SKU         string  `json:"sku" binding:"required,notblank,max=100"`
	Unit        string  `json:"unit" binding:"required,notblank,max=50"`
	Price       int64   `json:"price" binding:"gte=0,lte=1000000000"`
	VATRate     int32   `json:"vatRate" binding:"gte=0,lte=100"`
}

// DeleteQuery is the query string of DELETE /products/{id}. Hard true removes the row (also a soft-deleted one); false (default) only hides it.
// Gin rejects a value that is not a bool (?hard=abc), so bff and product both answer 400.
type DeleteQuery struct {
	Hard bool `form:"hard" url:"hard,omitempty"`
}

// IDParam is the path parameter :id of /products/{id}. A Postgres id is a uuid.
type IDParam struct {
	ID string `uri:"id" binding:"required,uuid"`
}
