package spamembership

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

// ---- Membership Tiers ----

func (r *Repository) CreateMembership(m *Membership) error {
	m.ID = uuid.New().String()
	m.CreatedAt = time.Now()
	m.UpdatedAt = time.Now()
	query := `
		INSERT INTO spa_memberships (id, tenant_id, name, tier, discount_percent, description, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`
	_, err := r.db.DB.Exec(query, m.ID, m.TenantID, m.Name, m.Tier, m.DiscountPercent, m.Description, m.IsActive, m.CreatedAt, m.UpdatedAt)
	return err
}

func (r *Repository) ListMemberships(tenantID string) ([]*Membership, error) {
	query := `SELECT id, tenant_id, name, COALESCE(tier,'normal'), discount_percent, COALESCE(description,''), is_active, created_at, updated_at
		FROM spa_memberships WHERE tenant_id=$1 ORDER BY discount_percent ASC`
	rows, err := r.db.DB.Query(query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var memberships []*Membership
	for rows.Next() {
		m := &Membership{}
		if err := rows.Scan(&m.ID, &m.TenantID, &m.Name, &m.Tier, &m.DiscountPercent, &m.Description, &m.IsActive, &m.CreatedAt, &m.UpdatedAt); err != nil {
			return nil, err
		}
		memberships = append(memberships, m)
	}
	return memberships, nil
}

func (r *Repository) GetMembership(tenantID, id string) (*Membership, error) {
	query := `SELECT id, tenant_id, name, COALESCE(tier,'normal'), discount_percent, COALESCE(description,''), is_active, created_at, updated_at
		FROM spa_memberships WHERE id=$1 AND tenant_id=$2`
	m := &Membership{}
	err := r.db.DB.QueryRow(query, id, tenantID).Scan(&m.ID, &m.TenantID, &m.Name, &m.Tier, &m.DiscountPercent, &m.Description, &m.IsActive, &m.CreatedAt, &m.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return m, nil
}

func (r *Repository) UpdateMembership(m *Membership) error {
	m.UpdatedAt = time.Now()
	query := `UPDATE spa_memberships SET name=$1, tier=$2, discount_percent=$3, description=$4, is_active=$5, updated_at=$6 WHERE id=$7 AND tenant_id=$8`
	_, err := r.db.DB.Exec(query, m.Name, m.Tier, m.DiscountPercent, m.Description, m.IsActive, m.UpdatedAt, m.ID, m.TenantID)
	return err
}

func (r *Repository) DeleteMembership(tenantID, id string) error {
	_, err := r.db.DB.Exec(`DELETE FROM spa_memberships WHERE id=$1 AND tenant_id=$2`, id, tenantID)
	return err
}

// ---- Member Packages ----

func (r *Repository) CreatePackage(p *MemberPackage) error {
	p.ID = uuid.New().String()
	p.CreatedAt = time.Now()
	p.UpdatedAt = time.Now()
	p.RemainingCredits = p.TotalCredits
	p.RemainingSessions = p.TotalSessions

	query := `
		INSERT INTO spa_member_packages (id, tenant_id, customer_name, customer_phone, conversation_id, membership_id,
			package_name, package_type, total_credits, used_credits, remaining_credits,
			total_sessions, used_sessions, remaining_sessions, price, expires_at, status, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3, $4,
			CASE WHEN $5='' THEN NULL ELSE $5::uuid END,
			CASE WHEN $6='' THEN NULL ELSE $6::uuid END,
			$7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19)
	`
	_, err := r.db.DB.Exec(query,
		p.ID, p.TenantID, p.CustomerName, p.CustomerPhone, p.ConversationID, p.MembershipID,
		p.PackageName, p.PackageType, p.TotalCredits, p.UsedCredits, p.RemainingCredits,
		p.TotalSessions, p.UsedSessions, p.RemainingSessions, p.Price, p.ExpiresAt, p.Status,
		p.CreatedAt, p.UpdatedAt,
	)
	return err
}

func (r *Repository) ListPackages(tenantID string) ([]*MemberPackage, error) {
	query := `
		SELECT p.id, p.tenant_id, p.customer_name, COALESCE(p.customer_phone,''),
			COALESCE(p.conversation_id::text,''), COALESCE(p.membership_id::text,''),
			p.package_name, COALESCE(p.package_type,'credits'),
			p.total_credits, p.used_credits, p.remaining_credits,
			p.total_sessions, p.used_sessions, p.remaining_sessions,
			p.price, p.expires_at, p.status,
			COALESCE(m.name,''),
			p.created_at, p.updated_at
		FROM spa_member_packages p
		LEFT JOIN spa_memberships m ON p.membership_id = m.id
		WHERE p.tenant_id=$1 ORDER BY p.created_at DESC
	`
	rows, err := r.db.DB.Query(query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var packages []*MemberPackage
	for rows.Next() {
		p := &MemberPackage{}
		if err := rows.Scan(
			&p.ID, &p.TenantID, &p.CustomerName, &p.CustomerPhone,
			&p.ConversationID, &p.MembershipID,
			&p.PackageName, &p.PackageType,
			&p.TotalCredits, &p.UsedCredits, &p.RemainingCredits,
			&p.TotalSessions, &p.UsedSessions, &p.RemainingSessions,
			&p.Price, &p.ExpiresAt, &p.Status,
			&p.MembershipName,
			&p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, err
		}
		packages = append(packages, p)
	}
	return packages, nil
}

func (r *Repository) ListPackagesByConversation(tenantID, conversationID string) ([]*MemberPackage, error) {
	query := `
		SELECT p.id, p.tenant_id, p.customer_name, COALESCE(p.customer_phone,''),
			COALESCE(p.conversation_id::text,''), COALESCE(p.membership_id::text,''),
			p.package_name, COALESCE(p.package_type,'credits'),
			p.total_credits, p.used_credits, p.remaining_credits,
			p.total_sessions, p.used_sessions, p.remaining_sessions,
			p.price, p.expires_at, p.status,
			COALESCE(m.name,''),
			p.created_at, p.updated_at
		FROM spa_member_packages p
		LEFT JOIN spa_memberships m ON p.membership_id = m.id
		WHERE p.tenant_id=$1 AND p.conversation_id=$2::uuid ORDER BY p.created_at DESC
	`
	rows, err := r.db.DB.Query(query, tenantID, conversationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var packages []*MemberPackage
	for rows.Next() {
		p := &MemberPackage{}
		if err := rows.Scan(
			&p.ID, &p.TenantID, &p.CustomerName, &p.CustomerPhone,
			&p.ConversationID, &p.MembershipID,
			&p.PackageName, &p.PackageType,
			&p.TotalCredits, &p.UsedCredits, &p.RemainingCredits,
			&p.TotalSessions, &p.UsedSessions, &p.RemainingSessions,
			&p.Price, &p.ExpiresAt, &p.Status,
			&p.MembershipName,
			&p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, err
		}
		packages = append(packages, p)
	}
	return packages, nil
}

func (r *Repository) GetPackage(tenantID, id string) (*MemberPackage, error) {
	query := `
		SELECT p.id, p.tenant_id, p.customer_name, COALESCE(p.customer_phone,''),
			COALESCE(p.conversation_id::text,''), COALESCE(p.membership_id::text,''),
			p.package_name, COALESCE(p.package_type,'credits'),
			p.total_credits, p.used_credits, p.remaining_credits,
			p.total_sessions, p.used_sessions, p.remaining_sessions,
			p.price, p.expires_at, p.status,
			COALESCE(m.name,''),
			p.created_at, p.updated_at
		FROM spa_member_packages p
		LEFT JOIN spa_memberships m ON p.membership_id = m.id
		WHERE p.id=$1 AND p.tenant_id=$2
	`
	p := &MemberPackage{}
	err := r.db.DB.QueryRow(query, id, tenantID).Scan(
		&p.ID, &p.TenantID, &p.CustomerName, &p.CustomerPhone,
		&p.ConversationID, &p.MembershipID,
		&p.PackageName, &p.PackageType,
		&p.TotalCredits, &p.UsedCredits, &p.RemainingCredits,
		&p.TotalSessions, &p.UsedSessions, &p.RemainingSessions,
		&p.Price, &p.ExpiresAt, &p.Status,
		&p.MembershipName,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (r *Repository) UsePackage(tenantID, packageID string, creditAmount float64, sessionsUsed int, bookingID, note string) error {
	tx, err := r.db.DB.Begin()
	if err != nil {
		return err
	}

	// Record usage
	usageID := uuid.New().String()
	_, err = tx.Exec(`
		INSERT INTO spa_package_usage (id, package_id, booking_id, amount, sessions_used, note, created_at)
		VALUES ($1, $2::uuid, CASE WHEN $3='' THEN NULL ELSE $3::uuid END, $4, $5, $6, $7)
	`, usageID, packageID, bookingID, creditAmount, sessionsUsed, note, time.Now())
	if err != nil {
		tx.Rollback()
		return err
	}

	// Update package balances
	_, err = tx.Exec(`
		UPDATE spa_member_packages
		SET used_credits = used_credits + $1, remaining_credits = remaining_credits - $1,
			used_sessions = used_sessions + $2, remaining_sessions = remaining_sessions - $2,
			updated_at = $3
		WHERE id = $4::uuid AND tenant_id = $5::uuid
	`, creditAmount, sessionsUsed, time.Now(), packageID, tenantID)
	if err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit()
}

func (r *Repository) ListUsage(packageID string) ([]*PackageUsage, error) {
	query := `SELECT id, package_id, COALESCE(booking_id::text,''), amount, sessions_used, COALESCE(note,''), created_at
		FROM spa_package_usage WHERE package_id=$1::uuid ORDER BY created_at DESC`
	rows, err := r.db.DB.Query(query, packageID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var usages []*PackageUsage
	for rows.Next() {
		u := &PackageUsage{}
		if err := rows.Scan(&u.ID, &u.PackageID, &u.BookingID, &u.Amount, &u.SessionsUsed, &u.Note, &u.CreatedAt); err != nil {
			return nil, err
		}
		usages = append(usages, u)
	}
	return usages, nil
}
