package models

type Booking struct {
	ID            int    `json:"id"`
	UserName      string `json:"user_name"`
	DestinationID int    `json:"destination_id"`
	Date          string `json:"date"`
}