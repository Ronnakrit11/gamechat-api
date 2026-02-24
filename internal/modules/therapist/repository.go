package therapist

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"github.com/ronnakrit/chat-api/internal/storage"
)

type Repository struct {
	db *storage.Postgres
}

func NewRepository(db *storage.Postgres) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(t *Therapist) error {
	t.ID = uuid.New().String()
	t.CreatedAt = time.Now()
	t.UpdatedAt = time.Now()

	query := `
		INSERT INTO therapists (id, tenant_id, branch_id, name, nickname, phone, email, avatar_url, specialties, is_active, created_at, updated_at)
		VALUES ($1, $2, CASE WHEN $3='' THEN NULL ELSE $3::uuid END, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`
	_, err := r.db.DB.Exec(query,
		t.ID, t.TenantID, t.BranchID, t.Name, t.Nickname, t.Phone, t.Email, t.AvatarURL,
		pq.Array(t.Specialties), t.IsActive, t.CreatedAt, t.UpdatedAt,
	)
	return err
}

func (r *Repository) GetByID(tenantID, id string) (*Therapist, error) {
	query := `
		SELECT id, tenant_id, COALESCE(branch_id::text,''), name, nickname, phone, email, COALESCE(avatar_url, ''), specialties, is_active, created_at, updated_at
		FROM therapists WHERE id = $1 AND tenant_id = $2
	`
	t := &Therapist{}
	err := r.db.DB.QueryRow(query, id, tenantID).Scan(
		&t.ID, &t.TenantID, &t.BranchID, &t.Name, &t.Nickname, &t.Phone, &t.Email, &t.AvatarURL,
		pq.Array(&t.Specialties), &t.IsActive, &t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return t, nil
}

func (r *Repository) List(tenantID string) ([]*Therapist, error) {
	return r.ListByBranch(tenantID, "")
}

func (r *Repository) ListByBranch(tenantID, branchID string) ([]*Therapist, error) {
	var rows *sql.Rows
	var err error
	if branchID != "" {
		query := `
			SELECT id, tenant_id, COALESCE(branch_id::text,''), name, nickname, phone, email, COALESCE(avatar_url, ''), specialties, is_active, created_at, updated_at
			FROM therapists WHERE tenant_id = $1 AND branch_id = $2::uuid ORDER BY name ASC
		`
		rows, err = r.db.DB.Query(query, tenantID, branchID)
	} else {
		query := `
			SELECT id, tenant_id, COALESCE(branch_id::text,''), name, nickname, phone, email, COALESCE(avatar_url, ''), specialties, is_active, created_at, updated_at
			FROM therapists WHERE tenant_id = $1 ORDER BY name ASC
		`
		rows, err = r.db.DB.Query(query, tenantID)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var therapists []*Therapist
	for rows.Next() {
		t := &Therapist{}
		if err := rows.Scan(
			&t.ID, &t.TenantID, &t.BranchID, &t.Name, &t.Nickname, &t.Phone, &t.Email, &t.AvatarURL,
			pq.Array(&t.Specialties), &t.IsActive, &t.CreatedAt, &t.UpdatedAt,
		); err != nil {
			return nil, err
		}
		therapists = append(therapists, t)
	}
	return therapists, nil
}

func (r *Repository) Update(t *Therapist) error {
	t.UpdatedAt = time.Now()
	query := `
		UPDATE therapists SET name=$1, nickname=$2, phone=$3, email=$4, avatar_url=$5, specialties=$6, is_active=$7, branch_id=CASE WHEN $8='' THEN NULL ELSE $8::uuid END, updated_at=$9
		WHERE id=$10 AND tenant_id=$11
	`
	_, err := r.db.DB.Exec(query,
		t.Name, t.Nickname, t.Phone, t.Email, t.AvatarURL,
		pq.Array(t.Specialties), t.IsActive, t.BranchID, t.UpdatedAt, t.ID, t.TenantID,
	)
	return err
}

func (r *Repository) Delete(tenantID, id string) error {
	_, err := r.db.DB.Exec(`DELETE FROM therapists WHERE id=$1 AND tenant_id=$2`, id, tenantID)
	return err
}

// ---- Schedules ----

func (r *Repository) SetSchedule(s *TherapistSchedule) error {
	s.ID = uuid.New().String()
	s.CreatedAt = time.Now()
	query := `
		INSERT INTO therapist_schedules (id, therapist_id, day_of_week, start_time, end_time, is_available, created_at)
		VALUES ($1, $2, $3, $4::time, $5::time, $6, $7)
		ON CONFLICT (therapist_id, day_of_week) DO UPDATE SET start_time=$4::time, end_time=$5::time, is_available=$6
	`
	_, err := r.db.DB.Exec(query, s.ID, s.TherapistID, s.DayOfWeek, s.StartTime, s.EndTime, s.IsAvailable, s.CreatedAt)
	return err
}

func (r *Repository) GetSchedules(therapistID string) ([]*TherapistSchedule, error) {
	query := `
		SELECT id, therapist_id, day_of_week, start_time::text, end_time::text, is_available, created_at
		FROM therapist_schedules WHERE therapist_id = $1 ORDER BY day_of_week ASC
	`
	rows, err := r.db.DB.Query(query, therapistID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var schedules []*TherapistSchedule
	for rows.Next() {
		s := &TherapistSchedule{}
		if err := rows.Scan(&s.ID, &s.TherapistID, &s.DayOfWeek, &s.StartTime, &s.EndTime, &s.IsAvailable, &s.CreatedAt); err != nil {
			return nil, err
		}
		schedules = append(schedules, s)
	}
	return schedules, nil
}
