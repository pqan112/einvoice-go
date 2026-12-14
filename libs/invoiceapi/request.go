package invoiceapi

// CreateInvoiceRequest is the body of POST /invoices. Bounds keep the int64 amount math far from overflow.
type CreateInvoiceRequest struct {
	Client ClientRequest `json:"client" binding:"required"`
	Items  []ItemRequest `json:"items" binding:"required,min=1,max=100,dive"`
}

// EditInvoiceRequest is the body of PUT /invoices/{id}. Same shape as create: the client sends the whole invoice.
type EditInvoiceRequest struct {
	Client ClientRequest `json:"client" binding:"required"`
	Items  []ItemRequest `json:"items" binding:"required,min=1,max=100,dive"`
}

// ClientRequest is the customer of the invoice.
type ClientRequest struct {
	Name    string `json:"name" binding:"required,notblank,max=200"`
	Email   string `json:"email" binding:"required,email,max=254"`
	Address string `json:"address" binding:"required,notblank,max=500"`
}

// ItemRequest is one line of the invoice.
type ItemRequest struct {
	ProductID string `json:"productId" binding:"required,uuid"`
	Name      string `json:"name" binding:"required,notblank,max=200"`
	Quantity  int64  `json:"quantity" binding:"gt=0,lte=1000000"`
	UnitPrice int64  `json:"unitPrice" binding:"gte=0,lte=1000000000"`
	VATRate   int64  `json:"vatRate" binding:"gte=0,lte=100"`
	// Total is accepted for NestJS compatibility and ignored: the server computes (unitPrice + unitVat) * quantity.
	Total int64 `json:"total"`
}

// DeleteQuery is the query string of DELETE /invoices/{id}. Hard true removes the document; false (default) only hides it.
// Gin rejects a value that is not a bool (?hard=abc), so bff and invoice both answer 400.
type DeleteQuery struct {
	Hard bool `form:"hard" url:"hard,omitempty"`
}

// IDParam is the path parameter :id of /invoices/{id}. mongodb accepts a 24-char lowercase hex ObjectID.
type IDParam struct {
	ID string `uri:"id" binding:"required,mongodb"`
}
