package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"
	"tour-service/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

type TourRepository struct {
	DB *pgxpool.Pool
}

func NewTourRepository(db *pgxpool.Pool) *TourRepository {
	return &TourRepository{DB: db}
}

func (r *TourRepository) CreateTour(ctx context.Context, tour *models.Tour) (string, error) {
	var id string
	ttJson, err := json.Marshal(tour.TravelTimes)
	if err != nil {
		return "", err
	}

	q := `INSERT INTO tours (author_id,name,description,difficulty,tags,travel_times,price,status) 
	      VALUES ($1,$2,$3,$4,$5,$6,$7,$8) RETURNING id`
	err = r.DB.QueryRow(ctx, q, tour.AuthorID, tour.Name, tour.Description, tour.Difficulty, tour.Tags, ttJson, tour.Price, tour.Status).Scan(&id)
	if err != nil {
		return "", err
	}
	return id, nil
}

func (r *TourRepository) GetToursByAuthor(ctx context.Context, authorID string) ([]*models.Tour, error) {
	query := `
		SELECT id, author_id, name, description, difficulty, tags, length_km, status, travel_times, created_at, updated_at, published_at, archived_at
		FROM tours
		WHERE author_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.DB.Query(ctx, query, authorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tours []*models.Tour
	for rows.Next() {
		var t models.Tour
		var tags []string
		var travelTimesBytes []byte
		var publishedAt sql.NullTime
		var archivedAt sql.NullTime

		err := rows.Scan(
			&t.ID,
			&t.AuthorID,
			&t.Name,
			&t.Description,
			&t.Difficulty,
			&tags,
			&t.LengthKm,
			&t.Status,
			&travelTimesBytes,
			&t.CreatedAt,
			&t.UpdatedAt,
			&publishedAt,
			&archivedAt,
		)
		if err != nil {
			return nil, err
		}

		t.Tags = tags
		if len(travelTimesBytes) > 0 {
			var tt map[string]int32
			if err := json.Unmarshal(travelTimesBytes, &tt); err == nil {
				t.TravelTimes = tt
			} else {
				t.TravelTimes = map[string]int32{}
			}
		} else {
			t.TravelTimes = map[string]int32{}
		}

		if publishedAt.Valid {
			p := publishedAt.Time
			t.PublishedAt = &p
		}
		if archivedAt.Valid {
			a := archivedAt.Time
			t.ArchivedAt = &a
		}

		tours = append(tours, &t)
	}
	return tours, nil
}

// GetTourById returns single tour by id
func (r *TourRepository) GetTourById(ctx context.Context, id string) (*models.Tour, error) {
	query := `
		SELECT id, author_id, name, description, difficulty, tags, length_km, status, travel_times, created_at, updated_at, published_at, archived_at
		FROM tours
		WHERE id = $1
	`

	var t models.Tour
	var tags []string
	var travelTimesBytes []byte
	var publishedAt sql.NullTime
	var archivedAt sql.NullTime

	err := r.DB.QueryRow(ctx, query, id).Scan(
		&t.ID,
		&t.AuthorID,
		&t.Name,
		&t.Description,
		&t.Difficulty,
		&tags,
		&t.LengthKm,
		&t.Status,
		&travelTimesBytes,
		&t.CreatedAt,
		&t.UpdatedAt,
		&publishedAt,
		&archivedAt,
	)
	if err != nil {
		return nil, err
	}

	t.Tags = tags
	if len(travelTimesBytes) > 0 {
		var tt map[string]int32
		if err := json.Unmarshal(travelTimesBytes, &tt); err == nil {
			t.TravelTimes = tt
		} else {
			t.TravelTimes = map[string]int32{}
		}
	} else {
		t.TravelTimes = map[string]int32{}
	}

	if publishedAt.Valid {
		p := publishedAt.Time
		t.PublishedAt = &p
	}
	if archivedAt.Valid {
		a := archivedAt.Time
		t.ArchivedAt = &a
	}

	return &t, nil
}

// GetAllTours returns all tours (latest first)
func (r *TourRepository) GetAllTours(ctx context.Context) ([]*models.Tour, error) {
	query := `
		SELECT id, author_id, name, description, difficulty, tags, length_km, status, travel_times, created_at, updated_at, published_at, archived_at
		FROM tours
		ORDER BY created_at DESC
	`

	rows, err := r.DB.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tours []*models.Tour
	for rows.Next() {
		var t models.Tour
		var tags []string
		var travelTimesBytes []byte
		var publishedAt sql.NullTime
		var archivedAt sql.NullTime

		if err := rows.Scan(
			&t.ID,
			&t.AuthorID,
			&t.Name,
			&t.Description,
			&t.Difficulty,
			&tags,
			&t.LengthKm,
			&t.Status,
			&travelTimesBytes,
			&t.CreatedAt,
			&t.UpdatedAt,
			&publishedAt,
			&archivedAt,
		); err != nil {
			return nil, err
		}

		t.Tags = tags
		if len(travelTimesBytes) > 0 {
			var tt map[string]int32
			if err := json.Unmarshal(travelTimesBytes, &tt); err == nil {
				t.TravelTimes = tt
			} else {
				t.TravelTimes = map[string]int32{}
			}
		} else {
			t.TravelTimes = map[string]int32{}
		}

		if publishedAt.Valid {
			p := publishedAt.Time
			t.PublishedAt = &p
		}
		if archivedAt.Valid {
			a := archivedAt.Time
			t.ArchivedAt = &a
		}

		tours = append(tours, &t)
	}

	return tours, nil
}

func (r *TourRepository) GetTourWithKeypoints(ctx context.Context, id string) (*models.Tour, []*models.Keypoint, error) {
	var t models.Tour
	var tags []string
	var travelTimesBytes []byte
	var publishedAt, archivedAt *time.Time

	q := `SELECT id, author_id, name, description, difficulty, tags, length_km, status, travel_times, created_at, updated_at, published_at, archived_at
	      FROM tours WHERE id=$1`
	row := r.DB.QueryRow(ctx, q, id)
	// scan into concrete vars
	err := row.Scan(&t.ID, &t.AuthorID, &t.Name, &t.Description, &t.Difficulty, &tags, &t.LengthKm, &t.Status, &travelTimesBytes, &t.CreatedAt, &t.UpdatedAt, &publishedAt, &archivedAt)
	if err != nil {
		return nil, nil, err
	}
	t.Tags = tags
	if len(travelTimesBytes) > 0 {
		var tt map[string]int32
		if err := json.Unmarshal(travelTimesBytes, &tt); err == nil {
			t.TravelTimes = tt
		} else {
			t.TravelTimes = map[string]int32{}
		}
	} else {
		t.TravelTimes = map[string]int32{}
	}
	if publishedAt != nil {
		t.PublishedAt = publishedAt
	}
	if archivedAt != nil {
		t.ArchivedAt = archivedAt
	}

	// keypoints
	kpQ := `SELECT id, "order", name, description, lat, lon, image_path, created_at, updated_at
	        FROM keypoints WHERE tour_id=$1 ORDER BY "order"`
	rows, err := r.DB.Query(ctx, kpQ, id)
	if err != nil {
		return &t, nil, err
	}
	defer rows.Close()

	var kps []*models.Keypoint
	for rows.Next() {
		var kp models.Keypoint
		var createdAt, updatedAt time.Time
		if err := rows.Scan(&kp.ID, &kp.Order, &kp.Name, &kp.Description, &kp.Lat, &kp.Lon, &kp.ImagePath, &createdAt, &updatedAt); err != nil {
			return &t, nil, err
		}
		kp.TourID = id
		kp.CreatedAt = createdAt
		kp.UpdatedAt = updatedAt
		kps = append(kps, &kp)
	}
	return &t, kps, nil
}

func (r *TourRepository) InsertKeypoint(ctx context.Context, tourID string, order int, name, desc string, lat, lon float64, imagePath string) (string, error) {
	var id string
	q := `INSERT INTO keypoints (tour_id,"order",name,description,lat,lon,image_path) VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id`
	err := r.DB.QueryRow(ctx, q, tourID, order, name, desc, lat, lon, imagePath).Scan(&id)
	return id, err
}

func (r *TourRepository) UpdateTourLength(ctx context.Context, tourID string, length float64) error {
	q := `UPDATE tours SET length_km=$1, updated_at=now() WHERE id=$2`
	_, err := r.DB.Exec(ctx, q, length, tourID)
	return err
}

func (r *TourRepository) GetKeypointByID(ctx context.Context, id string) (string, error) {
	var path string
	q := `SELECT image_path FROM keypoints WHERE id=$1`
	err := r.DB.QueryRow(ctx, q, id).Scan(&path)
	return path, err
}

func (r *TourRepository) UpdateTour(ctx context.Context, id string, name, description, difficulty string, tags []string, travelTimes map[string]int, lengthKm float64, status string) (*models.Tour, error) {
	// marshal travelTimes to jsonb
	var ttJson []byte
	var err error
	if travelTimes != nil {
		ttJson, err = json.Marshal(travelTimes)
		if err != nil {
			return nil, err
		}
	} else {
		ttJson = []byte("{}")
	}

	// Update query: update only provided fields. For simplicity update all fields passed.
	q := `UPDATE tours SET
			name = $1,
			description = $2,
			difficulty = $3,
			tags = $4,
			travel_times = $5,
			length_km = $6,
			status = $7,
			updated_at = now()
		  WHERE id = $8
		  RETURNING id, author_id, name, description, difficulty, tags, length_km, status, travel_times, created_at, updated_at, published_at, archived_at`

	var t models.Tour
	var tagsOut []string
	var travelTimesBytes []byte
	var publishedAt, archivedAt *time.Time

	row := r.DB.QueryRow(ctx, q, name, description, difficulty, tags, ttJson, lengthKm, status, id)
	if err := row.Scan(&t.ID, &t.AuthorID, &t.Name, &t.Description, &t.Difficulty, &tagsOut, &t.LengthKm, &t.Status, &travelTimesBytes, &t.CreatedAt, &t.UpdatedAt, &publishedAt, &archivedAt); err != nil {
		return nil, err
	}
	t.Tags = tagsOut
	if len(travelTimesBytes) > 0 {
		var tt map[string]int32
		if err := json.Unmarshal(travelTimesBytes, &tt); err == nil {
			t.TravelTimes = tt
		} else {
			t.TravelTimes = map[string]int32{}
		}
	} else {
		t.TravelTimes = map[string]int32{}
	}
	if publishedAt != nil {
		t.PublishedAt = publishedAt
	}
	if archivedAt != nil {
		t.ArchivedAt = archivedAt
	}
	return &t, nil
}

func (r *TourRepository) GetKeypointsByTour(ctx context.Context, tourID string) ([]*models.Keypoint, error) {
	query := `SELECT id, "order", name, description, lat, lon, image_path, created_at, updated_at FROM keypoints WHERE tour_id = $1 ORDER BY "order"`
	rows, err := r.DB.Query(ctx, query, tourID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var kps []*models.Keypoint
	for rows.Next() {
		var kp models.Keypoint
		var createdAt, updatedAt time.Time
		if err := rows.Scan(&kp.ID, &kp.Order, &kp.Name, &kp.Description, &kp.Lat, &kp.Lon, &kp.ImagePath, &createdAt, &updatedAt); err != nil {
			return nil, err
		}
		kp.TourID = tourID
		kp.CreatedAt = createdAt
		kp.UpdatedAt = updatedAt
		kps = append(kps, &kp)
	}
	return kps, nil
}
