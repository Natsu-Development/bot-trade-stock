package mongodb

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"backend/application/port/outbound"
	marketvo "backend/domain/shared/valueobject/market"
)

var _ outbound.StockBarsRepository = (*StockBarsRepository)(nil)

// barsDocID returns the document holding iv's latest bars; false for an interval
// the refresh does not store.
func barsDocID(iv marketvo.Interval) (string, bool) {
	switch iv {
	case marketvo.Interval1D:
		return "latest", true
	case marketvo.Interval1W:
		return "latest_1W", true
	default:
		return "", false
	}
}

// maxBarsDocBytes caps a compressed bars blob below Mongo's 16 MiB per-document hard
// limit; SaveBars refuses (without writing) a blob over it.
const maxBarsDocBytes = 15 << 20 // 15 MiB

// stockBarsDocument stores one interval's compressed bars from one refresh. Data is
// the codec-encoded per-symbol bar map (opaque binary); Codec versions the format
// so an unknown encoding is rejected on read instead of mis-decoded. CalculatedAt
// mirrors the metrics doc's stamp for the boot consistency check.
type stockBarsDocument struct {
	ID           string    `bson:"_id"`
	Codec        string    `bson:"codec"`
	Interval     string    `bson:"interval,omitempty"`
	Data         []byte    `bson:"data"`
	CalculatedAt time.Time `bson:"calculated_at"`
	SymbolCount  int       `bson:"symbol_count"`
}

// StockBarsRepository implements outbound.StockBarsRepository using MongoDB.
type StockBarsRepository struct {
	collection *mongo.Collection
}

// NewStockBarsRepository creates a new MongoDB-based StockBarsRepository.
// collectionName holds the compressed raw-bar blobs (e.g. "stock_bars").
func NewStockBarsRepository(client *mongo.Client, databaseName, collectionName string) *StockBarsRepository {
	return &StockBarsRepository{
		collection: client.Database(databaseName).Collection(collectionName),
	}
}

// SaveBars upserts iv's compressed bars, stamped with calculatedAt. It refuses
// (without writing) a blob over maxBarsDocBytes.
func (r *StockBarsRepository) SaveBars(ctx context.Context, iv marketvo.Interval, bars map[string][]marketvo.MarketData, calculatedAt time.Time) error {
	id, ok := barsDocID(iv)
	if !ok {
		return fmt.Errorf("no bars document for interval %s", iv)
	}
	blob, err := encodeBars(bars)
	if err != nil {
		return fmt.Errorf("encode %s bars: %w", iv, err)
	}
	if len(blob) > maxBarsDocBytes {
		return fmt.Errorf("compressed %s bars %d bytes exceed the %d-byte ceiling; not persisted", iv, len(blob), maxBarsDocBytes)
	}
	doc := stockBarsDocument{
		ID:           id,
		Codec:        barsCodecVersion,
		Interval:     string(iv),
		Data:         blob,
		CalculatedAt: calculatedAt,
		SymbolCount:  len(bars),
	}
	_, err = r.collection.ReplaceOne(ctx, bson.M{"_id": id}, doc, options.Replace().SetUpsert(true))
	return err
}

// LoadBars returns iv's saved bars and their stamp, or (nil, zero, nil) when none
// exist. An unknown codec or a decode failure is returned as an error.
func (r *StockBarsRepository) LoadBars(ctx context.Context, iv marketvo.Interval) (map[string][]marketvo.MarketData, time.Time, error) {
	id, ok := barsDocID(iv)
	if !ok {
		return nil, time.Time{}, fmt.Errorf("no bars document for interval %s", iv)
	}
	var doc stockBarsDocument
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, time.Time{}, nil
	}
	if err != nil {
		return nil, time.Time{}, err
	}
	if doc.Codec != barsCodecVersion {
		return nil, time.Time{}, fmt.Errorf("unknown bars codec %q (want %q)", doc.Codec, barsCodecVersion)
	}
	bars, err := decodeBars(doc.Data)
	if err != nil {
		return nil, time.Time{}, fmt.Errorf("decode bars: %w", err)
	}
	return bars, doc.CalculatedAt, nil
}
