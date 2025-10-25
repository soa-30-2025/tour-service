package repository

import (
	"context"
	"time"

	"tour-service/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

type TourExecutionRepo struct {
	DB *pgxpool.Pool
}

func NewTourExecutionRepo(db *pgxpool.Pool) *TourExecutionRepo {
	return &TourExecutionRepo{DB: db}
}

func (r *TourExecutionRepo) Create(ctx context.Context, tourID, touristID string, lat, lng float64) (*models.TourExecution, error) {
	var execution models.TourExecution
	
	query := `
		INSERT INTO tour_executions (tour_id, tourist_id, status, lat, lng, start_time, last_activity)
		VALUES ($1, $2, 'active', $3, $4, $5, $5)
		RETURNING id, tour_id, tourist_id, status, lat, lng, start_time, last_activity
	`
	
	row := r.DB.QueryRow(ctx, query, tourID, touristID, lat, lng, time.Now())
	err := row.Scan(
		&execution.ID,
		&execution.TourID,
		&execution.TouristID,
		&execution.Status,
		&execution.Lat,
		&execution.Lng,
		&execution.StartTime,
		&execution.LastActivity,
	)
	
	if err != nil {
		return nil, err
	}
	
	return &execution, nil
}

// Update - ažurira status i lokaciju tour execution
func (r *TourExecutionRepo) Update(ctx context.Context, executionID, status string, lat, lng float64) (*models.TourExecution, error) {
	var execution models.TourExecution
	
	query := `
		UPDATE tour_executions 
		SET status = $1, 
		    lat = $2, 
		    lng = $3, 
		    last_activity = NOW(),
		    end_time = CASE WHEN $1 != 'active' THEN NOW() ELSE end_time END
		WHERE id = $4
		RETURNING id, tour_id, tourist_id, status, lat, lng, start_time, end_time, last_activity
	`
	
	row := r.DB.QueryRow(ctx, query, status, lat, lng, executionID)
	err := row.Scan(
		&execution.ID,
		&execution.TourID,
		&execution.TouristID,
		&execution.Status,
		&execution.Lat,
		&execution.Lng,
		&execution.StartTime,
		&execution.EndTime,
		&execution.LastActivity,
	)
	
	if err != nil {
		return nil, err
	}
	
	return &execution, nil
}

// GetByID - dobija tour execution po ID-u (za validaciju)
func (r *TourExecutionRepo) GetByID(ctx context.Context, id string) (*models.TourExecution, error) {
	var execution models.TourExecution
	
	query := `
		SELECT id, tour_id, tourist_id, status, lat, lng, start_time, end_time, last_activity
		FROM tour_executions
		WHERE id = $1
	`
	
	row := r.DB.QueryRow(ctx, query, id)
	err := row.Scan(
		&execution.ID,
		&execution.TourID,
		&execution.TouristID,
		&execution.Status,
		&execution.Lat,
		&execution.Lng,
		&execution.StartTime,
		&execution.EndTime,
		&execution.LastActivity,
	)
	
	if err != nil {
		return nil, err
	}
	
	return &execution, nil
}

// GetActiveByTouristID - proverava da li turista već ima aktivnu turu
func (r *TourExecutionRepo) GetActiveByTouristID(ctx context.Context, touristID string) (*models.TourExecution, error) {
	var execution models.TourExecution
	
	query := `
		SELECT id, tour_id, tourist_id, status, lat, lng, start_time, end_time, last_activity
		FROM tour_executions
		WHERE tourist_id = $1 AND status = 'active'
		ORDER BY last_activity DESC
		LIMIT 1
	`
	
	row := r.DB.QueryRow(ctx, query, touristID)
	err := row.Scan(
		&execution.ID,
		&execution.TourID,
		&execution.TouristID,
		&execution.Status,
		&execution.Lat,
		&execution.Lng,
		&execution.StartTime,
		&execution.EndTime,
		&execution.LastActivity,
	)
	
	if err != nil {
		return nil, err // No active execution found
	}
	
	return &execution, nil
}