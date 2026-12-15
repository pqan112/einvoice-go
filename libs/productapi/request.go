package productapi

// Each field has two sets of rules for the same contract: binding tags = Gin rules in the services,
// huma tags (pattern, maxLength, minimum, ...) = the same rules for bff and its OpenAPI spec. Change both together.

// CreateProductRequest is the body of POST /products. Money is in integer minor units (cents).
// The bounds match the DB column types and keep the amount math far from overflow.
type CreateProductRequest struct {
	Name        string  `json:"name" binding:"required,notblank,max=255" pattern:"\\S" maxLength:"255"`
	Description *string `json:"description" binding:"omitempty,max=2000" maxLength:"2000" required:"false"`
	SKU         string  `json:"sku" binding:"required,notblank,max=100" pattern:"\\S" maxLength:"100"`
	Unit        string  `json:"unit" binding:"required,notblank,max=50" pattern:"\\S" maxLength:"50"`
	Price       int64   `json:"price" binding:"gte=0,lte=1000000000" minimum:"0" maximum:"1000000000" required:"false"`
	VATRate     int32   `json:"vatRate" binding:"gte=0,lte=100" minimum:"0" maximum:"100" required:"false"`
}

// UpdateProductRequest is the body of PUT /products/{id}. Same shape as create: the client sends the whole product.
type UpdateProductRequest struct {
	Name        string  `json:"name" binding:"required,notblank,max=255" pattern:"\\S" maxLength:"255"`
	Description *string `json:"description" binding:"omitempty,max=2000" maxLength:"2000" required:"false"`
	SKU         string  `json:"sku" binding:"required,notblank,max=100" pattern:"\\S" maxLength:"100"`
	Unit        string  `json:"unit" binding:"required,notblank,max=50" pattern:"\\S" maxLength:"50"`
	Price       int64   `json:"price" binding:"gte=0,lte=1000000000" minimum:"0" maximum:"1000000000" required:"false"`
	VATRate     int32   `json:"vatRate" binding:"gte=0,lte=100" minimum:"0" maximum:"100" required:"false"`
}

// DeleteQuery is the query string of DELETE /products/{id}. Hard true removes the row (also a soft-deleted one); false (default) only hides it.
// Gin rejects a value that is not a bool (?hard=abc), so bff and product both answer 400.
type DeleteQuery struct {
	Hard bool `form:"hard" url:"hard,omitempty" query:"hard"`
}

// LookupRequest is the body of POST /products/lookup: up to 100 ids (the same cap as invoice items), answered with the products that exist.
type LookupRequest struct {
	IDs []string `json:"ids" binding:"required,min=1,max=100,dive,uuid" minItems:"1" maxItems:"100"`
}

// IDParam is the path parameter :id of /products/{id}. A Postgres id is a uuid.
type IDParam struct {
	ID string `uri:"id" binding:"required,uuid" path:"id" format:"uuid"`
}
