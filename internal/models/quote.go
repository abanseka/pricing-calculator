// Package models
package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Quote struct {
	ID         primitive.ObjectID `bson:"id,omitempty" json:"id"`
	UserID     string             `bson:"userID,omitempty" json:"userID,omitempty"`
	ClientName string             `bson:"clientName,omitempty" json:"clientName,omitempty"`
	Title      string             `bson:"title,omitempty" json:"title,omitempty"`
	HourlyRate float64            `bson:"hourlyRate" json:"hourlyRate"`
	Hours      float64            `bson:"hours" json:"hours"`
	Discount   float64            `bson:"discount,omitempty" json:"discount,omitempty"`
	Tax        float64            `bson:"tax,omitempty" json:"tax,omitempty"`
	Retainer   float64            `bson:"retainer,omitempty" json:"retainer,omitempty"`
	Currency   string             `bson:"currency,omitempty" json:"currency,omitempty"`
	Subtotal   float64            `bson:"subtotal" json:"subtotal"`
	TaxAmount  float64            `bson:"taxAmount" json:"taxAmount"`
	Total      float64            `bson:"total" json:"total"`
	Payload    map[string]any     `bson:"payload,omitempty" json:"payload,omitempty"`
	ShareToken string             `bson:"shareToken,omitempty" json:"shareToken,omitempty"`
	CreatedAt  time.Time          `bson:"createdAt" json:"createdAt"`
}
