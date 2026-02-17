package workshift

import (
	"time"

	"github.com/google/uuid"
	"github.com/ronnakrit/chat-api/internal/storage"
)

type WorkShift struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenantId"`
	Name      string    `json:"name"`
	StartTime string    `json:"startTime"`
	EndTime   string    `json:"endTime"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type Repository struct {
	db *storage.Postgres
}

func NewRepository(db *storage.Postgres) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(shift *WorkShift) error {
	shift.ID = uuid.New().String()
	shift.CreatedAt = time.Now()
	shift.UpdatedAt = time.Now()

	query := `
		INSERT INTO work_shifts (id, tenant_id, name, start_time, end_time, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := r.db.DB.Exec(query,
		shift.ID,
		shift.TenantID,
		shift.Name,
		shift.StartTime,
		shift.EndTime,
		shift.CreatedAt,
		shift.UpdatedAt,
	)
	return err
}

func (r *Repository) GetByID(id string) (*WorkShift, error) {
	query := `
		SELECT id, tenant_id, name, start_time::text, end_time::text, created_at, updated_at
		FROM work_shifts
		WHERE id = $1
	`
	var shift WorkShift
	err := r.db.DB.QueryRow(query, id).Scan(
		&shift.ID,
		&shift.TenantID,
		&shift.Name,
		&shift.StartTime,
		&shift.EndTime,
		&shift.CreatedAt,
		&shift.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &shift, nil
}

func (r *Repository) List(tenantID string) ([]*WorkShift, error) {
	query := `
		SELECT id, tenant_id, name, start_time::text, end_time::text, created_at, updated_at
		FROM work_shifts
		WHERE tenant_id = $1
		ORDER BY start_time ASC
	`
	rows, err := r.db.DB.Query(query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var shifts []*WorkShift
	for rows.Next() {
		var shift WorkShift
		err := rows.Scan(
			&shift.ID,
			&shift.TenantID,
			&shift.Name,
			&shift.StartTime,
			&shift.EndTime,
			&shift.CreatedAt,
			&shift.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		shifts = append(shifts, &shift)
	}
	return shifts, nil
}

func (r *Repository) Update(shift *WorkShift) error {
	shift.UpdatedAt = time.Now()
	query := `
		UPDATE work_shifts
		SET name = $2, start_time = $3, end_time = $4, updated_at = $5
		WHERE id = $1
	`
	_, err := r.db.DB.Exec(query,
		shift.ID,
		shift.Name,
		shift.StartTime,
		shift.EndTime,
		shift.UpdatedAt,
	)
	return err
}

func (r *Repository) Delete(id string) error {
	query := `DELETE FROM work_shifts WHERE id = $1`
	_, err := r.db.DB.Exec(query, id)
	return err
}
