package sparoom

import (
	"database/sql"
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

func (r *Repository) Create(room *SpaRoom) error {
	room.ID = uuid.New().String()
	room.CreatedAt = time.Now()
	room.UpdatedAt = time.Now()

	query := `
		INSERT INTO spa_rooms (id, tenant_id, branch_id, name, room_type, capacity, status, notes, is_active, created_at, updated_at)
		VALUES ($1, $2, CASE WHEN $3='' THEN NULL ELSE $3::uuid END, $4, $5, $6, $7, $8, $9, $10, $11)
	`
	_, err := r.db.DB.Exec(query,
		room.ID, room.TenantID, room.BranchID, room.Name, room.RoomType, room.Capacity, room.Status, room.Notes, room.IsActive, room.CreatedAt, room.UpdatedAt,
	)
	return err
}

func (r *Repository) GetByID(tenantID, id string) (*SpaRoom, error) {
	query := `
		SELECT id, tenant_id, COALESCE(branch_id::text,''), name, COALESCE(room_type,'single'), capacity, COALESCE(status,'available'), COALESCE(notes,''), is_active, created_at, updated_at
		FROM spa_rooms WHERE id = $1 AND tenant_id = $2
	`
	room := &SpaRoom{}
	err := r.db.DB.QueryRow(query, id, tenantID).Scan(
		&room.ID, &room.TenantID, &room.BranchID, &room.Name, &room.RoomType, &room.Capacity, &room.Status, &room.Notes, &room.IsActive, &room.CreatedAt, &room.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return room, nil
}

func (r *Repository) List(tenantID string) ([]*SpaRoom, error) {
	return r.ListByBranch(tenantID, "")
}

func (r *Repository) ListByBranch(tenantID, branchID string) ([]*SpaRoom, error) {
	var rows *sql.Rows
	var err error
	if branchID != "" {
		query := `
			SELECT id, tenant_id, COALESCE(branch_id::text,''), name, COALESCE(room_type,'single'), capacity, COALESCE(status,'available'), COALESCE(notes,''), is_active, created_at, updated_at
			FROM spa_rooms WHERE tenant_id = $1 AND branch_id = $2::uuid ORDER BY name ASC
		`
		rows, err = r.db.DB.Query(query, tenantID, branchID)
	} else {
		query := `
			SELECT id, tenant_id, COALESCE(branch_id::text,''), name, COALESCE(room_type,'single'), capacity, COALESCE(status,'available'), COALESCE(notes,''), is_active, created_at, updated_at
			FROM spa_rooms WHERE tenant_id = $1 ORDER BY name ASC
		`
		rows, err = r.db.DB.Query(query, tenantID)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rooms []*SpaRoom
	for rows.Next() {
		room := &SpaRoom{}
		if err := rows.Scan(
			&room.ID, &room.TenantID, &room.BranchID, &room.Name, &room.RoomType, &room.Capacity, &room.Status, &room.Notes, &room.IsActive, &room.CreatedAt, &room.UpdatedAt,
		); err != nil {
			return nil, err
		}
		rooms = append(rooms, room)
	}
	return rooms, nil
}

func (r *Repository) Update(room *SpaRoom) error {
	room.UpdatedAt = time.Now()
	query := `
		UPDATE spa_rooms SET name=$1, room_type=$2, capacity=$3, status=$4, notes=$5, is_active=$6, branch_id=CASE WHEN $7='' THEN NULL ELSE $7::uuid END, updated_at=$8
		WHERE id=$9 AND tenant_id=$10
	`
	_, err := r.db.DB.Exec(query,
		room.Name, room.RoomType, room.Capacity, room.Status, room.Notes, room.IsActive, room.BranchID, room.UpdatedAt, room.ID, room.TenantID,
	)
	return err
}

func (r *Repository) Delete(tenantID, id string) error {
	_, err := r.db.DB.Exec(`DELETE FROM spa_rooms WHERE id=$1 AND tenant_id=$2`, id, tenantID)
	return err
}
