package invoiceapi

// Each field has two sets of rules for the same contract: binding tags = Gin rules in the services,
// huma tags (pattern, maxLength, minimum, ...) = the same rules for bff and its OpenAPI spec. Change both together.

// CreateInvoiceRequest is the body of POST /invoices. Bounds keep the int64 amount math far from overflow.
type CreateInvoiceRequest struct {
	Client ClientRequest `json:"client" binding:"required"`
	Items  []ItemRequest `json:"items" binding:"required,min=1,max=100,dive" minItems:"1" maxItems:"100"`
}

// UpdateInvoiceRequest is the body of PUT /invoices/{id}. Same shape as create: the client sends the whole invoice.
type UpdateInvoiceRequest struct {
	Client ClientRequest `json:"client" binding:"required"`
	Items  []ItemRequest `json:"items" binding:"required,min=1,max=100,dive" minItems:"1" maxItems:"100"`
}

// ClientRequest is the customer of the invoice.
type ClientRequest struct {
	Name    string `json:"name" binding:"required,notblank,max=200" pattern:"\\S" maxLength:"200"`
	Email   string `json:"email" binding:"required,email,max=254" format:"email" maxLength:"254"`
	Address string `json:"address" binding:"required,notblank,max=500" pattern:"\\S" maxLength:"500"`
}

// ItemRequest is one line of the invoice.
type ItemRequest struct {
	ProductID string `json:"productId" binding:"required,uuid" format:"uuid"`
	Name      string `json:"name" binding:"required,notblank,max=200" pattern:"\\S" maxLength:"200"`
	Quantity  int64  `json:"quantity" binding:"gt=0,lte=1000000" minimum:"1" maximum:"1000000"`
	UnitPrice int64  `json:"unitPrice" binding:"gte=0,lte=1000000000" minimum:"0" maximum:"1000000000" required:"false"`
	VATRate   int64  `json:"vatRate" binding:"gte=0,lte=100" minimum:"0" maximum:"100" required:"false"`
	// Total is accepted for NestJS compatibility and ignored: the server computes (unitPrice + unitVat) * quantity.
	Total int64 `json:"total" required:"false"`
}

// DeleteQuery is the query string of DELETE /invoices/{id}. Hard true removes the document; false (default) only hides it.
// Gin rejects a value that is not a bool (?hard=abc), so bff and invoice both answer 400.
type DeleteQuery struct {
	Hard bool `form:"hard" url:"hard,omitempty" query:"hard"`
}

// IDParam is the path parameter :id of /invoices/{id}. mongodb accepts a 24-char lowercase hex ObjectID.
type IDParam struct {
	ID string `uri:"id" binding:"required,mongodb" path:"id" pattern:"^[a-f0-9]{24}$"`
}
