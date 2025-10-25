package models

import "time"

type TourExecution struct {
    ID           string    `json:"id"`
    TourID       string    `json:"tour_id"`
    TouristID    string    `json:"tourist_id"`
    Status       string    `json:"status"` 									
    Lat          float64   `json:"lat"`
    Lng          float64   `json:"lng"`
    StartTime    time.Time `json:"start_time"`
    EndTime      *time.Time `json:"end_time,omitempty"`
    LastActivity time.Time `json:"last_activity"`
}

type CompletedKeyPoint struct {
    KeyPointID   string    `json:"key_point_id"`
    CompletedTime time.Time `json:"completed_time"`
}