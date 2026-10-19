package admin

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"github.com/ronnakrit/chat-api/internal/storage"
)

type Admin struct {
	ID          string  `json:"id"`
	TenantID    string  `json:"tenantId"`
	Email       string  `json:"email"`
	Password    string  `json:"-"`
	Name        string  `json:"name"`
	Role        string  `json:"role"`
	Status      string  `json:"status"`
	WorkShiftID *string `json:"workShiftId"`
	// AllowedMenus lists sidebar URLs this admin may see after login.
	// nil means "never configured" (legacy default menu).
	AllowedMenus []string `json:"allowedMenus"`
	// DoctorID links a role "doctor" login to a row in doctors; that login then
	// only sees that doctor's appointments, OPD visits and patients.
	DoctorID  *string   `json:"doctorId"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type Repository struct {
	db *storage.Postgres
}

func NewRepository(db *storage.Postgres) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(admin *Admin) error {
	admin.ID = uuid.New().String()
	admin.CreatedAt = time.Now()
	admin.UpdatedAt = time.Now()
	if admin.Role == "" {
		admin.Role = "admin"
	}
	if admin.Status == "" {
		admin.Status = "active"
	}

	query := `
		INSERT INTO admins (id, tenant_id, email, password, name, role, status, work_shift_id, allowed_menus, doctor_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`
	_, err := r.db.DB.Exec(query,
		admin.ID,
		admin.TenantID,
		admin.Email,
		admin.Password,
		admin.Name,
		admin.Role,
		admin.Status,
		admin.WorkShiftID,
		menusParam(admin.AllowedMenus),
		admin.DoctorID,
		admin.CreatedAt,
		admin.UpdatedAt,
	)
	return err
}

func (r *Repository) GetByID(id string) (*Admin, error) {
	query := `
		SELECT id, tenant_id, email, password, name, role, status, work_shift_id, allowed_menus, doctor_id, created_at, updated_at
		FROM admins
		WHERE id = $1
	`
	var admin Admin
	var menus pq.StringArray
	err := r.db.DB.QueryRow(query, id).Scan(
		&admin.ID,
		&admin.TenantID,
		&admin.Email,
		&admin.Password,
		&admin.Name,
		&admin.Role,
		&admin.Status,
		&admin.WorkShiftID,
		&menus,
		&admin.DoctorID,
		&admin.CreatedAt,
		&admin.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	admin.AllowedMenus = menus
	return &admin, nil
}

func (r *Repository) GetByEmail(email string) (*Admin, error) {
	query := `
		SELECT id, tenant_id, email, password, name, role, status, work_shift_id, allowed_menus, doctor_id, created_at, updated_at
		FROM admins
		WHERE email = $1 AND status = 'active'
	`
	var admin Admin
	var menus pq.StringArray
	err := r.db.DB.QueryRow(query, email).Scan(
		&admin.ID,
		&admin.TenantID,
		&admin.Email,
		&admin.Password,
		&admin.Name,
		&admin.Role,
		&admin.Status,
		&admin.WorkShiftID,
		&menus,
		&admin.DoctorID,
		&admin.CreatedAt,
		&admin.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	admin.AllowedMenus = menus
	return &admin, nil
}

func (r *Repository) GetByTenantAndEmail(tenantID, email string) (*Admin, error) {
	query := `
		SELECT id, tenant_id, email, password, name, role, status, work_shift_id, allowed_menus, doctor_id, created_at, updated_at
		FROM admins
		WHERE tenant_id = $1 AND email = $2
	`
	var admin Admin
	var menus pq.StringArray
	err := r.db.DB.QueryRow(query, tenantID, email).Scan(
		&admin.ID,
		&admin.TenantID,
		&admin.Email,
		&admin.Password,
		&admin.Name,
		&admin.Role,
		&admin.Status,
		&admin.WorkShiftID,
		&menus,
		&admin.DoctorID,
		&admin.CreatedAt,
		&admin.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	admin.AllowedMenus = menus
	return &admin, nil
}

func (r *Repository) List(tenantID string) ([]*Admin, error) {
	query := `
		SELECT id, tenant_id, email, name, role, status, work_shift_id, allowed_menus, doctor_id, created_at, updated_at
		FROM admins
		WHERE tenant_id = $1
		ORDER BY created_at DESC
	`
	rows, err := r.db.DB.Query(query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var admins []*Admin
	for rows.Next() {
		var admin Admin
		var menus pq.StringArray
		err := rows.Scan(
			&admin.ID,
			&admin.TenantID,
			&admin.Email,
			&admin.Name,
			&admin.Role,
			&admin.Status,
			&admin.WorkShiftID,
			&menus,
			&admin.DoctorID,
			&admin.CreatedAt,
			&admin.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		admin.AllowedMenus = menus
		admins = append(admins, &admin)
	}
	return admins, nil
}

func (r *Repository) Update(admin *Admin) error {
	admin.UpdatedAt = time.Now()
	query := `
		UPDATE admins
		SET email = $2, name = $3, role = $4, status = $5, work_shift_id = $6, allowed_menus = $7, doctor_id = $8, updated_at = $9
		WHERE id = $1
	`
	_, err := r.db.DB.Exec(query,
		admin.ID,
		admin.Email,
		admin.Name,
		admin.Role,
		admin.Status,
		admin.WorkShiftID,
		menusParam(admin.AllowedMenus),
		admin.DoctorID,
		admin.UpdatedAt,
	)
	return err
}

func (r *Repository) UpdatePassword(id, hashedPassword string) error {
	query := `UPDATE admins SET password = $2, updated_at = $3 WHERE id = $1`
	_, err := r.db.DB.Exec(query, id, hashedPassword, time.Now())
	return err
}

func (r *Repository) Delete(id string) error {
	query := `DELETE FROM admins WHERE id = $1`
	_, err := r.db.DB.Exec(query, id)
	return err
}

func (r *Repository) ExistsByEmail(tenantID, email string, excludeID string) (bool, error) {
	query := `SELECT COUNT(*) FROM admins WHERE tenant_id = $1 AND email = $2 AND id != $3`
	var count int
	err := r.db.DB.QueryRow(query, tenantID, email, excludeID).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// Channel Assignment
type ChannelAssignment struct {
	ID          string `json:"id"`
	AdminID     string `json:"adminId"`
	ChannelType string `json:"channelType"` // 'line' or 'wasender'
	ChannelID   string `json:"channelId"`
}

func (r *Repository) GetChannelAssignments(adminID string) ([]ChannelAssignment, error) {
	query := `
		SELECT id, admin_id, channel_type, channel_id
		FROM admin_channel_assignments
		WHERE admin_id = $1
	`
	rows, err := r.db.DB.Query(query, adminID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var assignments []ChannelAssignment
	for rows.Next() {
		var a ChannelAssignment
		if err := rows.Scan(&a.ID, &a.AdminID, &a.ChannelType, &a.ChannelID); err != nil {
			return nil, err
		}
		assignments = append(assignments, a)
	}
	return assignments, nil
}

func (r *Repository) SetChannelAssignments(adminID string, assignments []ChannelAssignment) error {
	// Delete existing assignments
	deleteQuery := `DELETE FROM admin_channel_assignments WHERE admin_id = $1`
	_, err := r.db.DB.Exec(deleteQuery, adminID)
	if err != nil {
		return err
	}

	// Insert new assignments
	if len(assignments) == 0 {
		return nil
	}

	insertQuery := `
		INSERT INTO admin_channel_assignments (admin_id, channel_type, channel_id)
		VALUES ($1, $2, $3)
	`
	for _, a := range assignments {
		_, err := r.db.DB.Exec(insertQuery, adminID, a.ChannelType, a.ChannelID)
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *Repository) GetAssignedChannelIDs(adminID, channelType string) ([]string, error) {
	query := `
		SELECT channel_id
		FROM admin_channel_assignments
		WHERE admin_id = $1 AND channel_type = $2
	`
	rows, err := r.db.DB.Query(query, adminID, channelType)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// menusParam keeps "never configured" (nil) distinct from "configured empty".
func menusParam(menus []string) interface{} {
	if menus == nil {
		return nil
	}
	return pq.Array(menus)
}

// Ensure sql import is used
var _ = sql.ErrNoRows

// DoctorLinkState reports whether the doctor exists in the tenant and whether
// another admin (other than selfID) is already linked to it.
func (r *Repository) DoctorLinkState(tenantID, doctorID, selfID string) (exists bool, taken bool, err error) {
	err = r.db.DB.QueryRow(`
		SELECT EXISTS(SELECT 1 FROM doctors WHERE id::text = $2 AND tenant_id::text = $1),
		       EXISTS(SELECT 1 FROM admins WHERE doctor_id::text = $2 AND id::text <> $3)`,
		tenantID, doctorID, selfID).Scan(&exists, &taken)
	return
}
