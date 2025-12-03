// Package handlers
package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/abanseka/pricing-calculator/internal/models"
	"github.com/abanseka/pricing-calculator/internal/services"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type QuoteHandler struct {
	quoteservice *services.QuoteService
}

func NewQuoteHandler(q *services.QuoteService) *QuoteHandler {
	return &QuoteHandler{quoteservice: q}
}

func (h *QuoteHandler) CreateQuote(w http.ResponseWriter, r *http.Request) {
	var in models.Quote
	err := json.NewDecoder(r.Body).Decode(&in)
	if err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}

	created, err := h.quoteservice.CreateQuote(r.Context(), &in)
	if err != nil {
		http.Error(w, "Failed to save", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(created); err != nil {
		log.Print("Error encoding CreateQuote json")
	}
}

func (h *QuoteHandler) GetQuote(w http.ResponseWriter, r *http.Request) {
	idString := r.URL.Query().Get("id")

	if idString == "" {
		http.Error(w, "missing id", http.StatusBadRequest)
		return
	}

	oid, err := primitive.ObjectIDFromHex(idString)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	q, err := h.quoteservice.GetQuoteByID(r.Context(), oid)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(q); err != nil {
		log.Print("Error encoding GetQuote json")
	}
}

func (h *QuoteHandler) GetAllQuotes(w http.ResponseWriter, r *http.Request) {
	quotes, err := h.quoteservice.GetAllQuotes(r.Context())
	if err != nil {
		http.Error(w, "You don't have any quotes", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(quotes); err != nil {
		log.Print("Error encoding GetAllQuotes json")
	}
}

func (h *QuoteHandler) GetQuoteByShareToken(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")

	if token == "" {
		http.Error(w, "missing share_token", http.StatusBadRequest)
		return
	}

	q, err := h.quoteservice.GetQuoteByShareToken(r.Context(), token)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(q); err != nil {
		log.Print("Error encoding GetQuoteByShareToken json")
	}
}

func (h *QuoteHandler) UpdateQuote(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "quote id is required", http.StatusBadRequest)
		return
	}

	q, err := h.quoteservice.UpdateQuoteByID(r.Context(), id)
	if err != nil {
		http.Error(w, "there's  no quote with that id", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(q); err != nil {
		log.Print("Error encoding UpdateQuoteByID json")
	}
}
