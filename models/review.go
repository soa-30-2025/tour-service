package models

import "time"

type Review struct {
	ID         string    `json:"id"`
	TourID     string    `json:"tour_id"`
	TouristID  string    `json:"tourist_id"`
	Rating     int32     `json:"rating"`
	Comment    string    `json:"comment"`
	VisitDate  time.Time `json:"visit_date"`
	CreatedAt  time.Time `json:"created_at"`
	Images     []string  `json:"images"`
}