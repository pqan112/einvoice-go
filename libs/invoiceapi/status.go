package invoiceapi

// Status is the invoice lifecycle state (NestJS InvoiceStatus, lowercase values).
type Status string

// Lifecycle: created -> sent -> paid. Only StatusCreated is set by code today; the others are filterable.
const (
	StatusCreated Status = "created"
	StatusSent    Status = "sent"
	StatusPaid    Status = "paid"
)
