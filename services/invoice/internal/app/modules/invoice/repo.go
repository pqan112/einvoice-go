package invoice

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/pqan/einvoice/libs/apperr"
	"github.com/pqan/einvoice/libs/invoiceapi"
)

// collectionName is the same as NestJS COLLECTIONS.INVOICE.
const collectionName = "invoice"

// Invoice is the stored document. It has bson tags only: the JSON shape lives in libs/invoiceapi.
type Invoice struct {
	ID          bson.ObjectID     `bson:"_id"`
	Client      Client            `bson:"client"`
	Items       []Item            `bson:"items"`
	TotalAmount int64             `bson:"totalAmount"`
	VATAmount   int64             `bson:"vatAmount"`
	Status      invoiceapi.Status `bson:"status"`
	CreatedAt   time.Time         `bson:"createdAt"`
	UpdatedAt   time.Time         `bson:"updatedAt"`
}

// Client is the customer stored inside an invoice.
type Client struct {
	Name    string `bson:"name"`
	Email   string `bson:"email"`
	Address string `bson:"address"`
}

// Item is one stored invoice line.
type Item struct {
	ProductID string `bson:"productId"`
	Name      string `bson:"name"`
	Quantity  int64  `bson:"quantity"`
	UnitPrice int64  `bson:"unitPrice"`
	VATRate   int64  `bson:"vatRate"`
	Total     int64  `bson:"total"`
}

type repo struct {
	coll *mongo.Collection
}

func newRepo(db *mongo.Database) *repo {
	return &repo{coll: db.Collection(collectionName)}
}

// EnsureIndexes creates the indexes. It is idempotent: the same spec twice is a no-op.
func (r *repo) EnsureIndexes(ctx context.Context) error {
	statusIndex := mongo.IndexModel{Keys: bson.D{{Key: "status", Value: 1}}}
	if _, err := r.coll.Indexes().CreateOne(ctx, statusIndex); err != nil {
		return fmt.Errorf("create status index: %w", err)
	}
	return nil
}

// Insert sets the id and both timestamps, then stores inv.
// inv is a pointer so the caller sees the id and timestamps that Insert filled in.
func (r *repo) Insert(ctx context.Context, inv *Invoice) error {
	// Mongo stores milliseconds; truncating keeps the POST response equal to a later GET.
	now := time.Now().UTC().Truncate(time.Millisecond)
	inv.ID = bson.NewObjectID()
	inv.CreatedAt = now
	inv.UpdatedAt = now

	if _, err := r.coll.InsertOne(ctx, inv); err != nil {
		return fmt.Errorf("insert invoice: %w", err)
	}
	return nil
}

// FindByID returns apperr.ErrInvalid for a malformed id and apperr.ErrNotFound for a missing one.
func (r *repo) FindByID(ctx context.Context, id string) (Invoice, error) {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return Invoice{}, fmt.Errorf("invalid invoice id: %w", apperr.ErrInvalid)
	}

	var inv Invoice
	// bson.M{"_id": oid} is the filter "_id equals oid"; Decode(&inv) fills inv from the found document.
	err = r.coll.FindOne(ctx, bson.M{"_id": oid}).Decode(&inv)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return Invoice{}, fmt.Errorf("invoice %s: %w", id, apperr.ErrNotFound)
	}
	if err != nil {
		return Invoice{}, fmt.Errorf("find invoice %s: %w", id, err)
	}
	return inv, nil
}
