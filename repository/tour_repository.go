package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"math"
	"time"
	"tour-service/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/otel"
	semconv "go.opentelemetry.io/otel/semconv/v1.21.0"
)

type TourRepository struct {
	DB *pgxpool.Pool
}

func NewTourRepository(db *pgxpool.Pool) *TourRepository {
	return &TourRepository{DB: db}
}

func (r *TourRepository) CreateTour(ctx context.Context, tour *models.Tour) (*models.Tour, error) {
	ttJson, err := json.Marshal(tour.TravelTimes)
	if err != nil {
		return nil, err
	}

	q := `INSERT INTO tours (author_id,name,description,difficulty,tags,travel_times,price,status,departure_date) 
          VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) 
          RETURNING id, author_id, name, description, difficulty, tags, travel_times, price, status, created_at, updated_at, departure_date`

	row := r.DB.QueryRow(ctx, q,
		tour.AuthorID, tour.Name, tour.Description, tour.Difficulty,
		tour.Tags, ttJson, tour.Price, tour.Status, tour.DepartureDate,
	)

	createdTour := &models.Tour{}
	var tt []byte
	err = row.Scan(
		&createdTour.ID,
		&createdTour.AuthorID,
		&createdTour.Name,
		&createdTour.Description,
		&createdTour.Difficulty,
		&createdTour.Tags,
		&tt,
		&createdTour.Price,
		&createdTour.Status,
		&createdTour.CreatedAt,
		&createdTour.UpdatedAt,
		&createdTour.DepartureDate,
	)
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(tt, &createdTour.TravelTimes); err != nil {
		return nil, err
	}

	return createdTour, nil
}

func (r *TourRepository) GetToursByAuthor(ctx context.Context, authorID string) ([]*models.Tour, error) {
	query := `
		SELECT id, author_id, name, description, difficulty, tags, length_km, status, travel_times, created_at, updated_at, published_at, archived_at, price, departure_date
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
		var departureDate sql.NullTime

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
			&t.Price,
			&departureDate,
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
		if departureDate.Valid {
			d := departureDate.Time
			t.DepartureDate = d
		}

		tours = append(tours, &t)
	}
	return tours, nil
}

func (r *TourRepository) GetTourById(ctx context.Context, id string) (*models.Tour, error) {
	query := `
		SELECT id, author_id, name, description, difficulty, tags, length_km, status, travel_times, created_at, updated_at, published_at, archived_at, price, departure_date
		FROM tours
		WHERE id = $1
	`

	var t models.Tour
	var tags []string
	var travelTimesBytes []byte
	var publishedAt sql.NullTime
	var archivedAt sql.NullTime
	var departureDate sql.NullTime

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
		&t.Price,
		&departureDate,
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
	if departureDate.Valid {
		d := departureDate.Time
		t.DepartureDate = d
	}

	return &t, nil
}

func (r *TourRepository) GetAllTours(ctx context.Context) ([]*models.Tour, error) {
	tracer := otel.Tracer("tour-service.repository")

	ctx, span := tracer.Start(ctx, "TourRepository.GetAllTours")
	defer span.End()

	query := `
		SELECT id, author_id, name, description, difficulty, tags, length_km, status, travel_times, created_at, updated_at, published_at, archived_at, price, departure_date
		FROM tours
		ORDER BY created_at DESC
	`

	span.SetAttributes(
		semconv.DBSystemPostgreSQL,
		semconv.DBStatementKey.String(query),
		semconv.DBOperationKey.String("SELECT"),
	)

	rows, err := r.DB.Query(ctx, query)
	if err != nil {
		span.RecordError(err)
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
		var departureDate sql.NullTime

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
			&t.Price,
			&departureDate,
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
		if departureDate.Valid {
			d := departureDate.Time
			t.DepartureDate = d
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
	var departureDate sql.NullTime

	q := `SELECT id, author_id, name, description, difficulty, tags, length_km, status, travel_times, created_at, updated_at, published_at, archived_at, price, departure_date
	      FROM tours WHERE id=$1`
	row := r.DB.QueryRow(ctx, q, id)

	err := row.Scan(&t.ID, &t.AuthorID, &t.Name, &t.Description, &t.Difficulty, &tags, &t.LengthKm, &t.Status, &travelTimesBytes, &t.CreatedAt, &t.UpdatedAt, &publishedAt, &archivedAt, &t.Price, &departureDate)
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
	if departureDate.Valid {
		d := departureDate.Time
		t.DepartureDate = d
	}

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

func (r *TourRepository) UpdateTour(ctx context.Context, id string, name, description, difficulty string, tags []string, travelTimes map[string]int, lengthKm float64, status string, price float64, departure_date time.Time) (*models.Tour, error) {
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

	q := `UPDATE tours SET
			name = $1,
			description = $2,
			difficulty = $3,
			tags = $4,
			travel_times = $5,
			length_km = $6,
			status = $7,
			price = $8,
			departure_date = $9,
			updated_at = now()
		  WHERE id = $10
		  RETURNING id, author_id, name, description, difficulty, tags, length_km, status, travel_times, created_at, updated_at, published_at, archived_at, price, departure_date`

	var t models.Tour
	var tagsOut []string
	var travelTimesBytes []byte
	var publishedAt, archivedAt *time.Time
	var departureDate sql.NullTime

	row := r.DB.QueryRow(ctx, q, name, description, difficulty, tags, ttJson, lengthKm, status, price, departure_date, id)
	if err := row.Scan(&t.ID, &t.AuthorID, &t.Name, &t.Description, &t.Difficulty, &tagsOut, &t.LengthKm, &t.Status, &travelTimesBytes, &t.CreatedAt, &t.UpdatedAt, &publishedAt, &archivedAt, &t.Price, &departureDate); err != nil {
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
	if departureDate.Valid {
		t.DepartureDate = departureDate.Time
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

func (r *TourRepository) GetKeypointImagePath(ctx context.Context, keypointID string) (string, error) {
	var imagePath string
	err := r.DB.QueryRow(ctx, `SELECT image_path FROM keypoints WHERE id = $1`, keypointID).Scan(&imagePath)
	if err != nil {
		return "", err
	}
	return imagePath, nil
}

func haversineKm(lat1, lon1, lat2, lon2 float64) float64 {
	const R = 6371.0 // Earth radius in km

	dLat := (lat2 - lat1) * math.Pi / 180.0
	dLon := (lon2 - lon1) * math.Pi / 180.0

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180.0)*math.Cos(lat2*math.Pi/180.0)*
			math.Sin(dLon/2)*math.Sin(dLon/2)

	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return R * c
}

func (r *TourRepository) ReorderKeypoints(ctx context.Context, tourID string, orderedIDs []string) error {
	tx, err := r.DB.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
		} else {
			_ = tx.Commit(ctx)
		}
	}()

	var cnt int
	err = tx.QueryRow(ctx, `SELECT count(1) FROM keypoints WHERE tour_id=$1 AND id = ANY($2::uuid[])`, tourID, orderedIDs).Scan(&cnt)
	if err != nil {
		return err
	}
	if cnt != len(orderedIDs) {
		return fmt.Errorf("ordered ids mismatch")
	}

	for idx, id := range orderedIDs {
		if _, err = tx.Exec(ctx, `UPDATE keypoints SET "order" = $1 WHERE id = $2`, idx, id); err != nil {
			return err
		}
	}

	rows, err := tx.Query(ctx, `SELECT lat, lon FROM keypoints WHERE tour_id=$1 ORDER BY "order"`, tourID)
	if err != nil {
		return err
	}
	defer rows.Close()
	var pts []struct{ Lat, Lon float64 }
	for rows.Next() {
		var lat, lon float64
		if err := rows.Scan(&lat, &lon); err != nil {
			return err
		}
		pts = append(pts, struct{ Lat, Lon float64 }{lat, lon})
	}

	var total float64
	for i := 1; i < len(pts); i++ {
		total += haversineKm(pts[i-1].Lat, pts[i-1].Lon, pts[i].Lat, pts[i].Lon)
	}
	if _, err = tx.Exec(ctx, `UPDATE tours SET length_km = $1 WHERE id = $2`, total, tourID); err != nil {
		return err
	}

	return nil
}

func (r *TourRepository) UpdateKeypoint(ctx context.Context, id string, name, description *string, lat, lon *float64) (*models.Keypoint, error) {
	tx, err := r.DB.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
		} else {
			_ = tx.Commit(ctx)
		}
	}()

	var exists bool
	if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM keypoints WHERE id=$1)`, id).Scan(&exists); err != nil {
		return nil, err
	}
	if !exists {
		return nil, errors.New("keypoint not found")
	}

	q := `UPDATE keypoints SET `
	args := []interface{}{}
	i := 1
	if name != nil {
		q += `name = $` + strconv.Itoa(i) + `, `
		args = append(args, *name)
		i++
	}
	if description != nil {
		q += `description = $` + strconv.Itoa(i) + `, `
		args = append(args, *description)
		i++
	}
	if lat != nil {
		q += `lat = $` + strconv.Itoa(i) + `, `
		args = append(args, *lat)
		i++
	}
	if lon != nil {
		q += `lon = $` + strconv.Itoa(i) + `, `
		args = append(args, *lon)
		i++
	}

	q += `updated_at = now() WHERE id = $` + strconv.Itoa(i)
	args = append(args, id)

	_, err = tx.Exec(ctx, q, args...)
	if err != nil {
		return nil, err
	}

	var kp models.Keypoint
	var nameN, descN, imgN string
	if err := tx.QueryRow(ctx, `SELECT id, tour_id, "order", name, description, lat, lon, image_path, created_at, updated_at FROM keypoints WHERE id=$1`, id).
		Scan(&kp.ID, &kp.TourID, &kp.Order, &nameN, &descN, &kp.Lat, &kp.Lon, &imgN, &kp.CreatedAt, &kp.UpdatedAt); err != nil {
		return nil, err
	}
	kp.Name = nameN
	kp.Description = descN
	kp.ImagePath = imgN
	return &kp, nil
}

func (r *TourRepository) DeleteKeypoint(ctx context.Context, id string) error {
	ct, err := r.DB.Exec(ctx, `DELETE FROM keypoints WHERE id=$1`, id)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return errors.New("not found")
	}
	return nil
}

func (r *TourRepository) ValidateSingleTour(ctx context.Context, item models.CartItemEvent) (bool, string) {
	tour, err := r.GetTourById(ctx, item.TourID)
	if err != nil {
		return false, fmt.Sprintf("Tour %s not found.", item.TourID)
	}

	if tour.Status != "published" {
		return false, fmt.Sprintf("Tour %s is expired or sold out.", item.TourID)
	}

	if tour.Price != item.Price {
		return false, fmt.Sprintf("Tour %s price is not valid.", item.TourID)
	}

	return true, ""
}
