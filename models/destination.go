package models

type Destination struct {
	ID          int    `json:"id"`
	City        string `json:"city"`
	Country     string `json:"country"`
	Description string `json:"description"`
}