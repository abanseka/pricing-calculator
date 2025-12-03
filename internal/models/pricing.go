// Package models
package models

type PricingRequest struct {
	Hours float64 `json:"hours"`
	Rate  float64 `json:"rate"`
}

type PricingResponse struct {
	Total float64 `json:"total"`
}
