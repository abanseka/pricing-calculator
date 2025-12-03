// Package main
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/abanseka/pricing-calculator/internal/handlers"
	"github.com/abanseka/pricing-calculator/internal/services"
	"github.com/abanseka/pricing-calculator/internal/storage"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
	mongoURI := os.Getenv("MONGO_URI")
	if mongoURI == "" {
		mongoURI = "mongodb://localhost:27017"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	clientOpts := options.Client().ApplyURI(mongoURI)
	client, err := mongo.Connect(ctx, clientOpts)
	if err != nil {
		log.Fatalf("mongo connect: %v", err)
	}

	db := client.Database("pricing_calc")
	quoteRepo := storage.NewQuoteRepository(db, "quotes")
	quoteService := services.NewQuoteService(quoteRepo)
	quoteHandler := handlers.NewQuoteHandler(quoteService)

	http.HandleFunc("POST /quotes", quoteHandler.CreateQuote)
	http.HandleFunc("POST /quotes/{id}", quoteHandler.UpdateQuote)
	http.HandleFunc("GET /quotes/get", quoteHandler.GetQuote)
	http.HandleFunc("GET /quotes/all", quoteHandler.GetAllQuotes)
	http.HandleFunc("GET /quotes/token", quoteHandler.GetQuoteByShareToken)

	log.Println("Sever running on :8000")
	log.Fatal(http.ListenAndServe(":8000", nil))
}
