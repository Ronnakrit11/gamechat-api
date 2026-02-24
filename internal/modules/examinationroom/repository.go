package examinationroom

import (
	"time"

	"github.com/google/uuid"
	"github.com/ronnakrit/chat-api/internal/storage"
)

type Repository struct {
	db *storage.Postgres
}

func NewRepository(db *storage.Postgres) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(room *ExaminationRoom) error {
	room.ID = uuid.New().String()
	room.CreatedAt = time.Now()
	room.UpdatedAt = time.Now()

	query := `
		INSERT INTO examination_rooms (id, tenant_id, name, description, floor, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err := r.db.DB.Exec(query,
		room.ID, room.TenantID, room.Name, room.Description, room.Floor, room.IsActive,
		room.CreatedAt, room.UpdatedAt,
	)
	return err
}

func (r *Repository) GetByID(tenantID, id string) (*ExaminationRoom, error) {
	query := `
		SELECT id, tenant_id, name, COALESCE(description, ''), COALESCE(floor, ''), is_active, created_at, updated_at
		FROM examination_rooms
		WHERE id = $1 AND tenant_id = $2
	`
	room := &ExaminationRoom{}
	err := r.db.DB.QueryRow(query, id, tenantID).Scan(
		&room.ID, &room.TenantID, &room.Name, &room.Description, &room.Floor, &room.IsActive,
		&room.CreatedAt, &room.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return room, nil
}

func (r *Repository) List(tenantID string) ([]*ExaminationRoom, error) {
	query := `
		SELECT id, tenant_id, name, COALESCE(description, ''), COALESCE(floor, ''), is_active, created_at, updated_at
		FROM examination_rooms
		WHERE tenant_id = $1
		ORDER BY name ASC
	`
	rows, err := r.db.DB.Query(query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rooms []*ExaminationRoom
	for rows.Next() {
		room := &ExaminationRoom{}
		if err := rows.Scan(
			&room.ID, &room.TenantID, &room.Name, &room.Description, &room.Floor, &room.IsActive,
			&room.CreatedAt, &room.UpdatedAt,
		); err != nil {
			return nil, err
		}
		rooms = append(rooms, room)
	}
	return rooms, nil
}

func (r *Repository) Update(room *ExaminationRoom) error {
	room.UpdatedAt = time.Now()

	query := `
		UPDATE examination_rooms
		SET name = $1, description = $2, floor = $3, is_active = $4, updated_at = $5
		WHERE id = $6 AND tenant_id = $7
	`
	_, err := r.db.DB.Exec(query,
		room.Name, room.Description, room.Floor, room.IsActive,
		room.UpdatedAt, room.ID, room.TenantID,
	)
	return err
}

func (r *Repository) Delete(tenantID, id string) error {
	query := `DELETE FROM examination_rooms WHERE id = $1 AND tenant_id = $2`
	_, err := r.db.DB.Exec(query, id, tenantID)
	return err
}
