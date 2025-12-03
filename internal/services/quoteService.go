// Package services
package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"

	"github.com/abanseka/pricing-calculator/internal/models"
	"github.com/abanseka/pricing-calculator/internal/storage"
	"github.com/abanseka/pricing-calculator/internal/utils"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type QuoteService struct {
	repo *storage.QuoteRepository
}

func NewQuoteService(repo *storage.QuoteRepository) *QuoteService {
	return &QuoteService{repo: repo}
}

func newShareToken() string {
	b := make([]byte, 6)
	_, err := rand.Read(b)
	if err != nil {
		return fmt.Sprintf("%d", primitive.NewObjectID().Timestamp().Unix())
	}

	return hex.EncodeToString(b)
}

func (s *QuoteService) CreateQuote(ctx context.Context, in *models.Quote) (*models.Quote, error) {
	round := utils.Round
	subtotal := round(in.HourlyRate * in.Hours)
	discount := round(subtotal * (in.Discount / 100.0))
	taxable := subtotal - discount
	taxAmount := round(taxable * (in.Tax / 100.0))
	total := round(taxable + taxAmount - in.Retainer)

	if total < 0 {
		total = 0
	}

	in.Subtotal = subtotal
	in.TaxAmount = taxAmount
	in.Total = total
	in.ShareToken = newShareToken()

	err := s.repo.Save(ctx, in)
	if err != nil {
		return nil, err
	}

	return in, nil
}

func (s *QuoteService) GetQuoteByID(ctx context.Context, id primitive.ObjectID) (*models.Quote, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *QuoteService) GetAllQuotes(ctx context.Context) ([]*models.Quote, error) {
	return s.repo.FindAll(ctx)
}

func (s *QuoteService) GetQuoteByShareToken(ctx context.Context, token string) (*models.Quote, error) {
	return s.repo.FindByShareToken(ctx, token)
}

func (s *QuoteService) UpdateQuoteByID(ctx context.Context, id string) (*models.Quote, error) {
	return s.repo.UpdateByID(ctx, id)
}
