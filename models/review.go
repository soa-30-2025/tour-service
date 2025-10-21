package models

import "time"

type Review struct {
    ID         string    `json:"id"`
    TourID     string    `json:"tour_id"`
    TouristID  string    `json:"tourist_id"`
    Rating     int       `json:"rating"`
    Comment    string    `json:"comment"`
    VisitDate  time.Time `json:"visit_date"`
    Images     []string  `json:"images"`  
    CreatedAt  time.Time `json:"created_at"`
}

type ReviewImage struct {
    Data        []byte
    Filename    string
    ContentType string
}