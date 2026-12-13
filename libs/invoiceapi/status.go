package invoiceapi

// Status is the invoice lifecycle state (NestJS InvoiceStatus, lowercase values).
type Status string

// StatusCreated is the state of a new invoice. SENT and PAID come with the features that set them.
const StatusCreated Status = "created"
