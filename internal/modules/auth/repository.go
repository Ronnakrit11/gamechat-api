package auth

import (
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"github.com/ronnakrit/chat-api/internal/storage"
)

type User struct {
	ID                       string     `json:"id"`
	Email                    string     `json:"email"`
	Password                 string     `json:"-"`
	Name                     string     `json:"name"`
	TenantID                 string     `json:"tenant_id"`
	Role                     string     `json:"role"`
	IsPrimaryOwner           bool       `json:"is_primary_owner"`
	AllowedChannels          []string   `json:"allowed_channels"`
	PackageID                string     `json:"package_id"`
	PackageExpiresAt         *time.Time `json:"package_expires_at"`
	PlatformPackageID        string     `json:"platform_package_id"`
	PlatformPackageExpiresAt *time.Time `json:"platform_package_expires_at"`
	CreatedAt                time.Time  `json:"created_at"`
	UpdatedAt                time.Time  `json:"updated_at"`
}

type Repository struct {
	db *storage.Postgres
}

func NewRepository(db *storage.Postgres) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(user *User) error {
	user.ID = uuid.New().String()
	user.TenantID = uuid.New().String()
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()
	if user.Role == "" {
		user.Role = "owner"
	}

	// Create tenant first (foreign key constraint)
	tenantQuery := `
		INSERT INTO tenants (id, name, created_at, updated_at)
		VALUES ($1, $2, $3, $4)
	`
	_, err := r.db.DB.Exec(tenantQuery, user.TenantID, user.Name+"'s Workspace", user.CreatedAt, user.UpdatedAt)
	if err != nil {
		return err
	}

	// Create user
	userQuery := `
		INSERT INTO users (id, email, password, name, tenant_id, role, is_primary_owner, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`
	_, err = r.db.DB.Exec(userQuery, user.ID, user.Email, user.Password, user.Name, user.TenantID, user.Role, user.IsPrimaryOwner, user.CreatedAt, user.UpdatedAt)
	return err
}

func (r *Repository) CreateUserInTenant(user *User) error {
	user.ID = uuid.New().String()
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()
	if user.Role == "" {
		user.Role = "user"
	}
	if user.AllowedChannels == nil {
		user.AllowedChannels = []string{}
	}

	userQuery := `
		INSERT INTO users (id, email, password, name, tenant_id, role, is_primary_owner, allowed_channels, package_id, package_expires_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`
	var packageID interface{}
	if user.PackageID != "" {
		packageID = user.PackageID
	}
	_, err := r.db.DB.Exec(userQuery, user.ID, user.Email, user.Password, user.Name, user.TenantID, user.Role, user.IsPrimaryOwner, pq.Array(user.AllowedChannels), packageID, user.PackageExpiresAt, user.CreatedAt, user.UpdatedAt)
	return err
}

func (r *Repository) GetByTenantID(tenantID string) ([]*User, error) {
	query := `SELECT id, email, password, name, tenant_id, role, COALESCE(is_primary_owner, false), COALESCE(allowed_channels, '{}'), COALESCE(package_id::text, ''), package_expires_at, created_at, updated_at FROM users WHERE tenant_id = $1 ORDER BY created_at DESC`

	rows, err := r.db.DB.Query(query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*User
	for rows.Next() {
		user := &User{}
		if err := rows.Scan(&user.ID, &user.Email, &user.Password, &user.Name, &user.TenantID, &user.Role, &user.IsPrimaryOwner, pq.Array(&user.AllowedChannels), &user.PackageID, &user.PackageExpiresAt, &user.CreatedAt, &user.UpdatedAt); err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, nil
}

func (r *Repository) Update(user *User) error {
	user.UpdatedAt = time.Now()
	if user.AllowedChannels == nil {
		user.AllowedChannels = []string{}
	}
	var packageID interface{}
	if user.PackageID != "" {
		packageID = user.PackageID
	}
	query := `UPDATE users SET name = $1, role = $2, allowed_channels = $3, package_id = $4, package_expires_at = $5, updated_at = $6 WHERE id = $7`
	_, err := r.db.DB.Exec(query, user.Name, user.Role, pq.Array(user.AllowedChannels), packageID, user.PackageExpiresAt, user.UpdatedAt, user.ID)
	return err
}

func (r *Repository) Delete(id string) error {
	query := `DELETE FROM users WHERE id = $1`
	_, err := r.db.DB.Exec(query, id)
	return err
}

func (r *Repository) GetByEmail(email string) (*User, error) {
	query := `SELECT id, email, password, name, tenant_id, COALESCE(role, 'owner'), COALESCE(is_primary_owner, false), COALESCE(allowed_channels, '{}'), COALESCE(package_id::text, ''), package_expires_at, COALESCE(platform_package_id::text, ''), platform_package_expires_at, created_at, updated_at FROM users WHERE email = $1`

	user := &User{}
	err := r.db.DB.QueryRow(query, email).Scan(
		&user.ID, &user.Email, &user.Password, &user.Name, &user.TenantID, &user.Role, &user.IsPrimaryOwner, pq.Array(&user.AllowedChannels), &user.PackageID, &user.PackageExpiresAt, &user.PlatformPackageID, &user.PlatformPackageExpiresAt, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (r *Repository) GetByID(id string) (*User, error) {
	query := `SELECT id, email, password, name, tenant_id, COALESCE(role, 'owner'), COALESCE(is_primary_owner, false), COALESCE(allowed_channels, '{}'), COALESCE(package_id::text, ''), package_expires_at, COALESCE(platform_package_id::text, ''), platform_package_expires_at, created_at, updated_at FROM users WHERE id = $1`

	user := &User{}
	err := r.db.DB.QueryRow(query, id).Scan(
		&user.ID, &user.Email, &user.Password, &user.Name, &user.TenantID, &user.Role, &user.IsPrimaryOwner, pq.Array(&user.AllowedChannels), &user.PackageID, &user.PackageExpiresAt, &user.PlatformPackageID, &user.PlatformPackageExpiresAt, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return user, nil
}
