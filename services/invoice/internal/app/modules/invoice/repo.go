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
	// DeletedAt is set by a soft delete. A pointer: nil means "not deleted" (the field is then absent in Mongo).
	DeletedAt *time.Time `bson:"deletedAt,omitempty"`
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

// notDeleted matches documents with no deletedAt: a missing field or null both match nil, so old documents need no backfill.
func notDeleted() bson.M {
	return bson.M{"deletedAt": nil}
}

// parseID turns the hex id into an ObjectID; a malformed id is apperr.ErrInvalid and never reaches Mongo.
func parseID(id string) (bson.ObjectID, error) {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return bson.ObjectID{}, fmt.Errorf("invalid invoice id: %w", apperr.ErrInvalid)
	}
	return oid, nil
}

// FindByID returns apperr.ErrInvalid for a malformed id and apperr.ErrNotFound for a missing or soft-deleted one.
func (r *repo) FindByID(ctx context.Context, id string) (Invoice, error) {
	slog.DebugContext(ctx, "invoice.repo find by id")
	return r.findOne(ctx, id, false)
}

// findOne looks an invoice up by id. includeDeleted true also returns soft-deleted ones.
func (r *repo) findOne(ctx context.Context, id string, includeDeleted bool) (Invoice, error) {
	oid, err := parseID(id)
	if err != nil {
		return Invoice{}, err
	}

	// bson.M{"_id": oid} is the filter "_id equals oid".
	filter := bson.M{"_id": oid}
	if !includeDeleted {
		filter["deletedAt"] = nil
	}

	// Decode(&inv) fills inv from the found document.
	var inv Invoice
	err = r.coll.FindOne(ctx, filter).Decode(&inv)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return Invoice{}, fmt.Errorf("invoice %s: %w", id, apperr.ErrNotFound)
	}
	if err != nil {
		return Invoice{}, fmt.Errorf("find invoice %s: %w", id, err)
	}
	return inv, nil
}

// editableFilter matches one invoice that may change: status created and not soft-deleted.
// The check and the write are one Mongo operation, so no other request can change the status in between.
func editableFilter(oid bson.ObjectID) bson.M {
	return bson.M{"_id": oid, "status": invoiceapi.StatusCreated, "deletedAt": nil}
}

// Update replaces client, items and totals of a created invoice and returns the new document.
// Only the editable fields of inv are used. apperr.ErrNotFound: no such (or soft-deleted) invoice; apperr.ErrConflict: not in status created.
func (r *repo) Update(ctx context.Context, id string, inv Invoice) (Invoice, error) {
	slog.DebugContext(ctx, "invoice.repo update")
	oid, err := parseID(id)
	if err != nil {
		return Invoice{}, err
	}

	changes := bson.M{"$set": bson.M{
		"client":      inv.Client,
		"items":       inv.Items,
		"totalAmount": inv.TotalAmount,
		"vatAmount":   inv.VATAmount,
		"updatedAt":   time.Now().UTC().Truncate(time.Millisecond),
	}}
	// After returns the document as it is after the update (the default is before).
	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)

	var updated Invoice
	err = r.coll.FindOneAndUpdate(ctx, editableFilter(oid), changes, opts).Decode(&updated)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return Invoice{}, r.classifyMiss(ctx, id, false)
	}
	if err != nil {
		return Invoice{}, fmt.Errorf("update invoice %s: %w", id, err)
	}
	return updated, nil
}

// SoftDelete hides a created invoice: it sets deletedAt and keeps the document.
func (r *repo) SoftDelete(ctx context.Context, id string) error {
	slog.DebugContext(ctx, "invoice.repo soft delete")
	oid, err := parseID(id)
	if err != nil {
		return err
	}

	now := time.Now().UTC().Truncate(time.Millisecond)
	changes := bson.M{"$set": bson.M{"deletedAt": now, "updatedAt": now}}
	result, err := r.coll.UpdateOne(ctx, editableFilter(oid), changes)
	if err != nil {
		return fmt.Errorf("soft delete invoice %s: %w", id, err)
	}
	if result.MatchedCount == 0 {
		return r.classifyMiss(ctx, id, false)
	}
	return nil
}

// HardDelete removes a created invoice for good, also a soft-deleted one (so it can be purged).
func (r *repo) HardDelete(ctx context.Context, id string) error {
	slog.DebugContext(ctx, "invoice.repo hard delete")
	oid, err := parseID(id)
	if err != nil {
		return err
	}

	// No deletedAt in this filter on purpose.
	filter := bson.M{"_id": oid, "status": invoiceapi.StatusCreated}
	result, err := r.coll.DeleteOne(ctx, filter)
	if err != nil {
		return fmt.Errorf("hard delete invoice %s: %w", id, err)
	}
	if result.DeletedCount == 0 {
		return r.classifyMiss(ctx, id, true)
	}
	return nil
}

// classifyMiss explains why a guarded write matched nothing: no invoice (404) or an invoice that is not "created" (409).
func (r *repo) classifyMiss(ctx context.Context, id string, includeDeleted bool) error {
	inv, err := r.findOne(ctx, id, includeDeleted)
	if err != nil {
		return err
	}
	return fmt.Errorf("invoice %s is %s: only created invoices can be changed: %w", id, inv.Status, apperr.ErrConflict)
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
	mongoFilter := notDeleted()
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
