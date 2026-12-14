package invoice

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/pqan/einvoice/libs/apperr"
	"github.com/pqan/einvoice/libs/invoiceapi"
	"github.com/pqan/einvoice/libs/listquery"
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

	// Serves the default sort (newest first) and the createdFrom/createdTo range filter.
	createdAtIndex := mongo.IndexModel{Keys: bson.D{{Key: "createdAt", Value: -1}}}
	if _, err := r.coll.Indexes().CreateOne(ctx, createdAtIndex); err != nil {
		return fmt.Errorf("create createdAt index: %w", err)
	}
	return nil
}

// Insert sets the id and both timestamps, then stores inv.
// inv is a pointer so the caller sees the id and timestamps that Insert filled in.
func (r *repo) Insert(ctx context.Context, inv *Invoice) error {
	slog.DebugContext(ctx, "invoice.repo insert")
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
	slog.DebugContext(ctx, "invoice.repo find by id")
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

// listFilter is what the service asks for. Zero values (and nil pointers) mean "no filter".
type listFilter struct {
	Status invoiceapi.Status
	Q      string
	From   *time.Time
	To     *time.Time
}

// List returns one page of invoices and the total number of invoices matching the filter.
// Count and page are two separate calls, so a concurrent insert can make them differ by one; that is acceptable here.
func (r *repo) List(ctx context.Context, filter listFilter, sort listquery.Sort, skip, limit int64) ([]Invoice, int64, error) {
	slog.DebugContext(ctx, "invoice.repo list")
	mongoFilter := buildFilter(filter)

	total, err := r.coll.CountDocuments(ctx, mongoFilter)
	if err != nil {
		return nil, 0, fmt.Errorf("count invoices: %w", err)
	}

	findOpts := options.Find().SetSort(buildSort(sort)).SetSkip(skip).SetLimit(limit)

	cursor, err := r.coll.Find(ctx, mongoFilter, findOpts)
	if err != nil {
		return nil, 0, fmt.Errorf("find invoices: %w", err)
	}
	// All reads every document, decodes it into invoices and closes the cursor.
	var invoices []Invoice
	if err := cursor.All(ctx, &invoices); err != nil {
		return nil, 0, fmt.Errorf("read invoices: %w", err)
	}
	return invoices, total, nil
}

// buildSort builds the Mongo sort. _id is the tie-breaker: without it, rows with an equal sort value may move between pages.
// bson.D is an ordered list, which Mongo needs for a multi-field sort.
func buildSort(sort listquery.Sort) bson.D {
	direction := 1
	if sort.Desc {
		direction = -1
	}
	return bson.D{{Key: sort.Field, Value: direction}, {Key: "_id", Value: direction}}
}

// buildFilter turns listFilter into a Mongo filter document; only the fields the client set are added.
func buildFilter(f listFilter) bson.M {
	mongoFilter := bson.M{}
	if f.Status != "" {
		mongoFilter["status"] = f.Status
	}

	if f.From != nil || f.To != nil {
		createdAt := bson.M{}
		if f.From != nil {
			createdAt["$gte"] = *f.From
		}
		if f.To != nil {
			createdAt["$lte"] = *f.To
		}
		mongoFilter["createdAt"] = createdAt
	}

	if f.Q != "" {
		// QuoteMeta turns regex characters into plain text, so "(" or ".*" cannot break or slow the query.
		// shortcut: an unanchored regex scans the collection; upgrade to a text index or Atlas Search if the data grows.
		pattern := bson.Regex{Pattern: regexp.QuoteMeta(f.Q), Options: "i"}
		mongoFilter["$or"] = bson.A{
			bson.M{"client.name": pattern},
			bson.M{"client.email": pattern},
		}
	}
	return mongoFilter
}
