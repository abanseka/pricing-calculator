// Package storage
package storage

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/abanseka/pricing-calculator/internal/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var ErrNotFound = errors.New("not found")

type QuoteRepository struct {
	col *mongo.Collection
}

func NewQuoteRepository(db *mongo.Database, collName string) *QuoteRepository {
	return &QuoteRepository{
		col: db.Collection(collName),
	}
}

func (r *QuoteRepository) Save(ctx context.Context, q *models.Quote) error {
	if q.ID.IsZero() {
		q.ID = primitive.NewObjectID()
	}

	if q.CreatedAt.IsZero() {
		q.CreatedAt = time.Now().UTC()
	}

	_, err := r.col.InsertOne(ctx, q)
	return err
}

func (r *QuoteRepository) FindByID(ctx context.Context, id primitive.ObjectID) (*models.Quote, error) {
	var q models.Quote
	err := r.col.FindOne(ctx, bson.M{"_id": id}).Decode(&q)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, ErrNotFound
		}

		return nil, err
	}

	return &q, nil
}

func (r *QuoteRepository) FindByShareToken(ctx context.Context, token string) (*models.Quote, error) {
	var q models.Quote
	err := r.col.FindOne(ctx, bson.M{"shareToken": token}).Decode(&q)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, ErrNotFound
		}

		return nil, err
	}

	return &q, nil
}

func (r *QuoteRepository) ListRecent(ctx context.Context, limit int64) ([]models.Quote, error) {
	opts := options.Find().SetSort(bson.D{{"createdAt", -1}}).SetLimit(limit)
	cur, err := r.col.Find(ctx, bson.M{}, opts)
	if err != nil {
		return nil, err
	}

	defer func() {
		if err := cur.Close(ctx); err != nil {
			log.Println("failed to close cursor:", err)
		}
	}()

	var out []models.Quote
	for cur.Next(ctx) {
		var q models.Quote
		err := cur.Decode(&q)
		if err != nil {
			return nil, err
		}

		out = append(out, q)
	}

	return out, nil
}

func (r *QuoteRepository) FindAll(ctx context.Context) ([]*models.Quote, error) {
	cur, err := r.col.Find(ctx, bson.M{}, options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}}))
	defer (func() {
		if err := cur.Close(ctx); err != nil {
			log.Print("Failed to close cursor")
		}
	})()

	if err != nil {
		return nil, err
	}

	var quotes []*models.Quote

	for cur.Next(ctx) {
		var q models.Quote
		if err := cur.Decode(&q); err != nil {
			return nil, err
		}

		quotes = append(quotes, &q)
	}

	if curErr := cur.Err(); curErr != nil {
		return nil, curErr
	}

	return quotes, nil
}
