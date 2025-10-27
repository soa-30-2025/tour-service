package repository

import (
	"context"
	"fmt"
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

func (r *TourExecutionRepo) Update(ctx context.Context, executionID, newStatus string, lat, lng float64, endTime *time.Time, updateLatLng bool) (*models.TourExecution, error) {
    var execution models.TourExecution
    var updatedEndTime *time.Time
    
    query := `
        UPDATE tour_executions 
        SET 
            status = COALESCE(NULLIF($2, ''), status),
            end_time = COALESCE($3, end_time),
            updated_at = now()
    `
    
    args := []interface{}{executionID, newStatus, endTime}
    argCount := 3
    
    if updateLatLng {
        argCount++
        query += fmt.Sprintf(`, lat = $%d, lng = $%d, last_activity = now()`, argCount, argCount+1)
        args = append(args, lat, lng)
        argCount += 2
    }
    
    query += `
        WHERE id = $1
        RETURNING id, tour_id, tourist_id, status, lat, lng, start_time, end_time, last_activity
    `
    
    row := r.DB.QueryRow(ctx, query, args...)
    err := row.Scan(
        &execution.ID,
        &execution.TourID,
        &execution.TouristID,
        &execution.Status,
        &execution.Lat,
        &execution.Lng,
        &execution.StartTime,
        &updatedEndTime,
        &execution.LastActivity,
    )
    
    if err != nil {
        return nil, err
    }
    
    execution.EndTime = updatedEndTime
    return &execution, nil
}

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
		return nil, err 
	}
	
	return &execution, nil
}

func (r *TourExecutionRepo) GetCompletedKeypoints(ctx context.Context, executionID string) ([]*models.CompletedKeyPoint, error) {
    query := `
        SELECT keypoint_id, completed_time 
        FROM completed_keypoints 
        WHERE tour_execution_id = $1
        ORDER BY completed_time
    `
    
    rows, err := r.DB.Query(ctx, query, executionID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    var completedKeypoints []*models.CompletedKeyPoint
    for rows.Next() {
        var ckp models.CompletedKeyPoint
        err := rows.Scan(&ckp.KeyPointID, &ckp.CompletedTime)
        if err != nil {
            return nil, err
        }
        completedKeypoints = append(completedKeypoints, &ckp)
    }
    
    return completedKeypoints, nil
}

func (r *TourExecutionRepo) CompleteKeypoint(ctx context.Context, executionID, keypointID string) error {
    query := `
        INSERT INTO completed_keypoints (tour_execution_id, keypoint_id, completed_time)
        VALUES ($1, $2, now())
        ON CONFLICT (tour_execution_id, keypoint_id) DO NOTHING
    `
    
    _, err := r.DB.Exec(ctx, query, executionID, keypointID)
    return err
}

func (r *TourExecutionRepo) GetCompletedKeypointsCount(ctx context.Context, executionID string) (int, int, error) {
    var totalKeypoints int
    var completedKeypoints int
    var tourID string
    
    err := r.DB.QueryRow(ctx, 
        "SELECT tour_id FROM tour_executions WHERE id = $1", 
        executionID,
    ).Scan(&tourID)
    if err != nil {
        return 0, 0, fmt.Errorf("failed to get tour execution: %w", err)
    }
    
    err = r.DB.QueryRow(ctx,
        "SELECT COUNT(*) FROM keypoints WHERE tour_id = $1",
        tourID,
    ).Scan(&totalKeypoints)
    if err != nil {
        return 0, 0, fmt.Errorf("failed to get total keypoints count: %w", err)
    }
    
    err = r.DB.QueryRow(ctx,
        "SELECT COUNT(*) FROM completed_keypoints WHERE tour_execution_id = $1",
        executionID,
    ).Scan(&completedKeypoints)
    if err != nil {
        return 0, 0, fmt.Errorf("failed to get completed keypoints count: %w", err)
    }
    
    return completedKeypoints, totalKeypoints, nil
}

func (r *TourExecutionRepo) FindByTourAndTourist(ctx context.Context, tourID, touristID string) (*models.TourExecution, error) {
    var execution models.TourExecution

    query := `
        SELECT id, tour_id, tourist_id, status, lat, lng, start_time, end_time, last_activity
        FROM tour_executions
        WHERE tour_id = $1 AND tourist_id = $2 AND (status = 'completed' OR status = 'abandoned')
        LIMIT 1
    `

    row := r.DB.QueryRow(ctx, query, tourID, touristID)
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
