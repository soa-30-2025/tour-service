package models

import "time"

type Tour struct {
	ID            string           `json:"id"`
	Name          string           `json:"name"`
	Description   string           `json:"description"`
	Difficulty    string           `json:"difficulty"`
	Tags          []string         `json:"tags"`
	Price         float64          `json:"price"`
	Status        string           `json:"status"`
	AuthorID      string           `json:"author_id"`
	LengthKm      float64          `json:"length_km"`
	TravelTimes   map[string]int32 `json:"travel_times"`
	DepartureDate time.Time        `json:"departure_date"`
	CreatedAt     time.Time        `json:"created_at"`
	UpdatedAt     time.Time        `json:"updated_at"`
	PublishedAt   *time.Time       `json:"published_at"`
	ArchivedAt    *time.Time       `json:"archived_at"`
}

type Keypoint struct {
	ID          string    `json:"id"`
	TourID      string    `json:"tour_id"`
	Order       int       `json:"order"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Lat         float64   `json:"lat"`
	Lon         float64   `json:"lon"`
	ImagePath   string    `json:"image_path"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
