package customer

import (
	"fmt"
	"strings"
	"time"

	"github.com/lib/pq"
	"github.com/ronnakrit/chat-api/internal/storage"
)

type Repository struct {
	db *storage.Postgres
}

func NewRepository(db *storage.Postgres) *Repository {
	return &Repository{db: db}
}

// ==================== Segments ====================

func (r *Repository) CreateSegment(s *Segment) error {
	s.CreatedAt = time.Now()
	s.UpdatedAt = time.Now()
	s.IsActive = true
	query := `INSERT INTO crm_segments (tenant_id, name, description, color, is_active, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id`
	return r.db.DB.QueryRow(query, s.TenantID, s.Name, s.Description, s.Color, s.IsActive, s.CreatedAt, s.UpdatedAt).Scan(&s.ID)
}

func (r *Repository) GetSegment(tenantID, id string) (*Segment, error) {
	s := &Segment{}
	query := `SELECT id, tenant_id, name, description, color, is_active, created_at, updated_at
		FROM crm_segments WHERE tenant_id=$1 AND id=$2`
	err := r.db.DB.QueryRow(query, tenantID, id).Scan(&s.ID, &s.TenantID, &s.Name, &s.Description, &s.Color, &s.IsActive, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return s, nil
}

func (r *Repository) UpdateSegment(s *Segment) error {
	s.UpdatedAt = time.Now()
	_, err := r.db.DB.Exec(`UPDATE crm_segments SET name=$1, description=$2, color=$3, is_active=$4, updated_at=$5
		WHERE tenant_id=$6 AND id=$7`, s.Name, s.Description, s.Color, s.IsActive, s.UpdatedAt, s.TenantID, s.ID)
	return err
}

func (r *Repository) DeleteSegment(tenantID, id string) error {
	_, err := r.db.DB.Exec(`DELETE FROM crm_segments WHERE tenant_id=$1 AND id=$2`, tenantID, id)
	return err
}

func (r *Repository) ListSegments(tenantID string) ([]*Segment, error) {
	query := `SELECT s.id, s.tenant_id, s.name, s.description, s.color, s.is_active, s.created_at, s.updated_at,
		COALESCE((SELECT COUNT(*) FROM crm_customers c WHERE c.segment_id=s.id),0)
		FROM crm_segments s WHERE s.tenant_id=$1 ORDER BY s.name`
	rows, err := r.db.DB.Query(query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var segs []*Segment
	for rows.Next() {
		s := &Segment{}
		if err := rows.Scan(&s.ID, &s.TenantID, &s.Name, &s.Description, &s.Color, &s.IsActive, &s.CreatedAt, &s.UpdatedAt, &s.Count); err != nil {
			return nil, err
		}
		segs = append(segs, s)
	}
	return segs, nil
}

// ==================== Customers ====================

func (r *Repository) Create(c *Customer) error {
	c.CreatedAt = time.Now()
	c.UpdatedAt = time.Now()
	c.IsActive = true
	if c.LoyaltyTier == "" {
		c.LoyaltyTier = "normal"
	}
	if c.Source == "" {
		c.Source = "manual"
	}

	// Generate code
	var count int
	r.db.DB.QueryRow(`SELECT COUNT(*)+1 FROM crm_customers WHERE tenant_id=$1`, c.TenantID).Scan(&count)
	c.Code = fmt.Sprintf("CUS-%04d", count)

	query := `INSERT INTO crm_customers (tenant_id, code, first_name, last_name, email, phone, line_id, gender,
		date_of_birth, address, avatar_url, segment_id, tags, source, patient_id, spa_customer_id, conversation_id,
		loyalty_points, loyalty_tier, total_spent, total_visits, lifetime_value, avg_order_value, notes, is_active, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,NULLIF($9,'')::date,$10,$11,NULLIF($12,'')::uuid,$13,$14,
		NULLIF($15,'')::uuid,NULLIF($16,'')::uuid,NULLIF($17,'')::uuid,$18,$19,$20,$21,$22,$23,$24,$25,$26,$27) RETURNING id`
	return r.db.DB.QueryRow(query, c.TenantID, c.Code, c.FirstName, c.LastName, c.Email, c.Phone, c.LineID, c.Gender,
		c.DateOfBirth, c.Address, c.AvatarURL, c.SegmentID, pq.Array(c.Tags), c.Source,
		c.PatientID, c.SpaCustomerID, c.ConversationID,
		c.LoyaltyPoints, c.LoyaltyTier, c.TotalSpent, c.TotalVisits, c.LifetimeValue, c.AvgOrderValue,
		c.Notes, c.IsActive, c.CreatedAt, c.UpdatedAt).Scan(&c.ID)
}

func (r *Repository) Get(tenantID, id string) (*Customer, error) {
	c := &Customer{}
	query := `SELECT c.id, c.tenant_id, c.code, c.first_name, c.last_name, c.email, c.phone, c.line_id, c.gender,
		COALESCE(c.date_of_birth::text,''), c.address, c.avatar_url, COALESCE(c.segment_id::text,''), COALESCE(s.name,''),
		c.tags, c.source, COALESCE(c.patient_id::text,''), COALESCE(c.spa_customer_id::text,''), COALESCE(c.conversation_id::text,''),
		c.loyalty_points, c.loyalty_tier, c.total_spent, c.total_visits, c.last_visit_at, c.first_visit_at,
		c.lifetime_value, c.avg_order_value, c.notes, c.is_active, c.created_at, c.updated_at
		FROM crm_customers c LEFT JOIN crm_segments s ON c.segment_id=s.id
		WHERE c.tenant_id=$1 AND c.id=$2`
	err := r.db.DB.QueryRow(query, tenantID, id).Scan(&c.ID, &c.TenantID, &c.Code, &c.FirstName, &c.LastName,
		&c.Email, &c.Phone, &c.LineID, &c.Gender, &c.DateOfBirth, &c.Address, &c.AvatarURL,
		&c.SegmentID, &c.SegmentName, pq.Array(&c.Tags), &c.Source,
		&c.PatientID, &c.SpaCustomerID, &c.ConversationID,
		&c.LoyaltyPoints, &c.LoyaltyTier, &c.TotalSpent, &c.TotalVisits, &c.LastVisitAt, &c.FirstVisitAt,
		&c.LifetimeValue, &c.AvgOrderValue, &c.Notes, &c.IsActive, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (r *Repository) Update(c *Customer) error {
	c.UpdatedAt = time.Now()
	query := `UPDATE crm_customers SET first_name=$1, last_name=$2, email=$3, phone=$4, line_id=$5, gender=$6,
		date_of_birth=NULLIF($7,'')::date, address=$8, avatar_url=$9, segment_id=NULLIF($10,'')::uuid,
		tags=$11, notes=$12, is_active=$13, updated_at=$14
		WHERE tenant_id=$15 AND id=$16`
	_, err := r.db.DB.Exec(query, c.FirstName, c.LastName, c.Email, c.Phone, c.LineID, c.Gender,
		c.DateOfBirth, c.Address, c.AvatarURL, c.SegmentID, pq.Array(c.Tags), c.Notes, c.IsActive, c.UpdatedAt,
		c.TenantID, c.ID)
	return err
}

func (r *Repository) Delete(tenantID, id string) error {
	_, err := r.db.DB.Exec(`DELETE FROM crm_customers WHERE tenant_id=$1 AND id=$2`, tenantID, id)
	return err
}

func (r *Repository) List(tenantID, segmentID, tier, search string) ([]*Customer, error) {
	query := `SELECT c.id, c.tenant_id, c.code, c.first_name, c.last_name, c.email, c.phone, c.line_id, c.gender,
		COALESCE(c.date_of_birth::text,''), c.address, c.avatar_url, COALESCE(c.segment_id::text,''), COALESCE(s.name,''),
		c.tags, c.source, COALESCE(c.patient_id::text,''), COALESCE(c.spa_customer_id::text,''), COALESCE(c.conversation_id::text,''),
		c.loyalty_points, c.loyalty_tier, c.total_spent, c.total_visits, c.last_visit_at, c.first_visit_at,
		c.lifetime_value, c.avg_order_value, c.notes, c.is_active, c.created_at, c.updated_at
		FROM crm_customers c LEFT JOIN crm_segments s ON c.segment_id=s.id
		WHERE c.tenant_id=$1`
	args := []interface{}{tenantID}
	idx := 2

	if segmentID != "" {
		query += fmt.Sprintf(" AND c.segment_id=$%d", idx)
		args = append(args, segmentID)
		idx++
	}
	if tier != "" {
		query += fmt.Sprintf(" AND c.loyalty_tier=$%d", idx)
		args = append(args, tier)
		idx++
	}
	if search != "" {
		query += fmt.Sprintf(" AND (c.first_name ILIKE $%d OR c.last_name ILIKE $%d OR c.phone ILIKE $%d OR c.email ILIKE $%d OR c.code ILIKE $%d)", idx, idx, idx, idx, idx)
		args = append(args, "%"+search+"%")
		idx++
	}
	query += " ORDER BY c.created_at DESC LIMIT 500"

	rows, err := r.db.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var customers []*Customer
	for rows.Next() {
		c := &Customer{}
		if err := rows.Scan(&c.ID, &c.TenantID, &c.Code, &c.FirstName, &c.LastName,
			&c.Email, &c.Phone, &c.LineID, &c.Gender, &c.DateOfBirth, &c.Address, &c.AvatarURL,
			&c.SegmentID, &c.SegmentName, pq.Array(&c.Tags), &c.Source,
			&c.PatientID, &c.SpaCustomerID, &c.ConversationID,
			&c.LoyaltyPoints, &c.LoyaltyTier, &c.TotalSpent, &c.TotalVisits, &c.LastVisitAt, &c.FirstVisitAt,
			&c.LifetimeValue, &c.AvgOrderValue, &c.Notes, &c.IsActive, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		customers = append(customers, c)
	}
	return customers, nil
}

// ==================== Activities ====================

func (r *Repository) CreateActivity(a *Activity) error {
	a.CreatedAt = time.Now()
	query := `INSERT INTO crm_activities (tenant_id, customer_id, type, title, description, reference_type, reference_id, amount, created_by, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) RETURNING id`
	err := r.db.DB.QueryRow(query, a.TenantID, a.CustomerID, a.Type, a.Title, a.Description,
		a.ReferenceType, a.ReferenceID, a.Amount, a.CreatedBy, a.CreatedAt).Scan(&a.ID)
	if err != nil {
		return err
	}

	// Update customer stats
	if a.Amount > 0 {
		r.db.DB.Exec(`UPDATE crm_customers SET total_spent=total_spent+$1, total_visits=total_visits+1,
			last_visit_at=NOW(), lifetime_value=total_spent+$1,
			avg_order_value=CASE WHEN total_visits>0 THEN (total_spent+$1)/(total_visits+1) ELSE $1 END,
			updated_at=NOW() WHERE tenant_id=$2 AND id=$3`, a.Amount, a.TenantID, a.CustomerID)
	} else {
		r.db.DB.Exec(`UPDATE crm_customers SET total_visits=total_visits+1, last_visit_at=NOW(), updated_at=NOW()
			WHERE tenant_id=$1 AND id=$2`, a.TenantID, a.CustomerID)
	}

	// Set first_visit_at if null
	r.db.DB.Exec(`UPDATE crm_customers SET first_visit_at=NOW() WHERE tenant_id=$1 AND id=$2 AND first_visit_at IS NULL`, a.TenantID, a.CustomerID)

	return nil
}

func (r *Repository) ListActivities(tenantID, customerID, actType string) ([]*Activity, error) {
	query := `SELECT a.id, a.tenant_id, a.customer_id, COALESCE(c.first_name||' '||c.last_name,''),
		a.type, a.title, a.description, a.reference_type, a.reference_id, a.amount, a.created_by, a.created_at
		FROM crm_activities a LEFT JOIN crm_customers c ON a.customer_id=c.id
		WHERE a.tenant_id=$1`
	args := []interface{}{tenantID}
	idx := 2

	if customerID != "" {
		query += fmt.Sprintf(" AND a.customer_id=$%d", idx)
		args = append(args, customerID)
		idx++
	}
	if actType != "" {
		query += fmt.Sprintf(" AND a.type=$%d", idx)
		args = append(args, actType)
		idx++
	}
	query += " ORDER BY a.created_at DESC LIMIT 200"

	rows, err := r.db.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var activities []*Activity
	for rows.Next() {
		a := &Activity{}
		if err := rows.Scan(&a.ID, &a.TenantID, &a.CustomerID, &a.CustomerName,
			&a.Type, &a.Title, &a.Description, &a.ReferenceType, &a.ReferenceID, &a.Amount, &a.CreatedBy, &a.CreatedAt); err != nil {
			return nil, err
		}
		activities = append(activities, a)
	}
	return activities, nil
}

// ==================== Dashboard ====================

func (r *Repository) GetDashboard(tenantID string) (*DashboardStats, error) {
	stats := &DashboardStats{}

	r.db.DB.QueryRow(`SELECT COUNT(*) FROM crm_customers WHERE tenant_id=$1 AND is_active=true`, tenantID).Scan(&stats.TotalCustomers)
	r.db.DB.QueryRow(`SELECT COUNT(*) FROM crm_customers WHERE tenant_id=$1 AND created_at >= date_trunc('month', CURRENT_DATE)`, tenantID).Scan(&stats.NewThisMonth)
	r.db.DB.QueryRow(`SELECT COUNT(*) FROM crm_customers WHERE tenant_id=$1 AND last_visit_at >= date_trunc('month', CURRENT_DATE)`, tenantID).Scan(&stats.ActiveThisMonth)
	r.db.DB.QueryRow(`SELECT COALESCE(SUM(total_spent),0) FROM crm_customers WHERE tenant_id=$1`, tenantID).Scan(&stats.TotalRevenue)
	r.db.DB.QueryRow(`SELECT COALESCE(AVG(lifetime_value),0) FROM crm_customers WHERE tenant_id=$1 AND total_visits>0`, tenantID).Scan(&stats.AvgLifetimeValue)

	// Top customers by lifetime value
	topRows, _ := r.db.DB.Query(`SELECT id, tenant_id, code, first_name, last_name, email, phone, '', '',
		'', '', '', '', '', '{}'::text[], '', '', '', '', loyalty_points, loyalty_tier,
		total_spent, total_visits, last_visit_at, first_visit_at, lifetime_value, avg_order_value, '', true, created_at, updated_at
		FROM crm_customers WHERE tenant_id=$1 AND is_active=true ORDER BY lifetime_value DESC LIMIT 10`, tenantID)
	if topRows != nil {
		defer topRows.Close()
		for topRows.Next() {
			c := Customer{}
			topRows.Scan(&c.ID, &c.TenantID, &c.Code, &c.FirstName, &c.LastName, &c.Email, &c.Phone, &c.LineID, &c.Gender,
				&c.DateOfBirth, &c.Address, &c.AvatarURL, &c.SegmentID, &c.SegmentName, pq.Array(&c.Tags), &c.Source,
				&c.PatientID, &c.SpaCustomerID, &c.ConversationID,
				&c.LoyaltyPoints, &c.LoyaltyTier, &c.TotalSpent, &c.TotalVisits, &c.LastVisitAt, &c.FirstVisitAt,
				&c.LifetimeValue, &c.AvgOrderValue, &c.Notes, &c.IsActive, &c.CreatedAt, &c.UpdatedAt)
			stats.TopCustomers = append(stats.TopCustomers, c)
		}
	}

	// Segment breakdown
	segRows, _ := r.db.DB.Query(`SELECT s.id, s.tenant_id, s.name, s.description, s.color, s.is_active, s.created_at, s.updated_at,
		COALESCE((SELECT COUNT(*) FROM crm_customers c WHERE c.segment_id=s.id),0)
		FROM crm_segments s WHERE s.tenant_id=$1 ORDER BY s.name`, tenantID)
	if segRows != nil {
		defer segRows.Close()
		for segRows.Next() {
			s := Segment{}
			segRows.Scan(&s.ID, &s.TenantID, &s.Name, &s.Description, &s.Color, &s.IsActive, &s.CreatedAt, &s.UpdatedAt, &s.Count)
			stats.SegmentBreakdown = append(stats.SegmentBreakdown, s)
		}
	}

	// Recent activities
	actRows, _ := r.db.DB.Query(`SELECT a.id, a.tenant_id, a.customer_id, COALESCE(c.first_name||' '||c.last_name,''),
		a.type, a.title, a.description, a.reference_type, a.reference_id, a.amount, a.created_by, a.created_at
		FROM crm_activities a LEFT JOIN crm_customers c ON a.customer_id=c.id
		WHERE a.tenant_id=$1 ORDER BY a.created_at DESC LIMIT 10`, tenantID)
	if actRows != nil {
		defer actRows.Close()
		for actRows.Next() {
			a := Activity{}
			actRows.Scan(&a.ID, &a.TenantID, &a.CustomerID, &a.CustomerName,
				&a.Type, &a.Title, &a.Description, &a.ReferenceType, &a.ReferenceID, &a.Amount, &a.CreatedBy, &a.CreatedAt)
			stats.RecentActivities = append(stats.RecentActivities, a)
		}
	}

	// Tier breakdown
	tierRows, _ := r.db.DB.Query(`SELECT loyalty_tier, COUNT(*) FROM crm_customers WHERE tenant_id=$1 AND is_active=true GROUP BY loyalty_tier ORDER BY COUNT(*) DESC`, tenantID)
	if tierRows != nil {
		defer tierRows.Close()
		for tierRows.Next() {
			tc := TierCount{}
			tierRows.Scan(&tc.Tier, &tc.Count)
			stats.TierBreakdown = append(stats.TierBreakdown, tc)
		}
	}

	return stats, nil
}

// ==================== Utility ====================

func (r *Repository) UpdateCustomerStats(tenantID, customerID string, amount float64) error {
	query := `UPDATE crm_customers SET total_spent=total_spent+$1, total_visits=total_visits+1,
		last_visit_at=NOW(), lifetime_value=total_spent+$1,
		avg_order_value=CASE WHEN total_visits>0 THEN (total_spent+$1)/(total_visits+1) ELSE $1 END,
		updated_at=NOW() WHERE tenant_id=$2 AND id=$3`
	_, err := r.db.DB.Exec(query, amount, tenantID, customerID)
	return err
}

// Ensure Tags is not nil for JSON
func ensureTags(tags []string) []string {
	if tags == nil {
		return []string{}
	}
	return tags
}

// AddTag adds a tag to customer
func (r *Repository) AddTag(tenantID, customerID, tag string) error {
	_, err := r.db.DB.Exec(`UPDATE crm_customers SET tags=array_append(tags,$1), updated_at=NOW() WHERE tenant_id=$2 AND id=$3 AND NOT ($1=ANY(tags))`,
		tag, tenantID, customerID)
	return err
}

func (r *Repository) RemoveTag(tenantID, customerID, tag string) error {
	_, err := r.db.DB.Exec(`UPDATE crm_customers SET tags=array_remove(tags,$1), updated_at=NOW() WHERE tenant_id=$2 AND id=$3`,
		tag, tenantID, customerID)
	return err
}

// Suppress unused import warning
var _ = strings.TrimSpace
