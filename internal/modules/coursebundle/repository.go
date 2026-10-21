package coursebundle

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/ronnakrit/chat-api/internal/modules/clinicledger"
	"github.com/ronnakrit/chat-api/internal/storage"
)

type Repository struct {
	db *storage.Postgres
}

func NewRepository(db *storage.Postgres) *Repository {
	return &Repository{db: db}
}

// ==================== Course Bundles ====================

func (r *Repository) CreateBundle(b *CourseBundle) error {
	b.ID = uuid.New().String()
	b.CreatedAt = time.Now()
	b.UpdatedAt = time.Now()
	b.IsActive = true

	query := `INSERT INTO course_bundles (id, tenant_id, name, description, original_price, selling_price, total_sessions, validity_days, is_active, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`
	_, err := r.db.DB.Exec(query, b.ID, b.TenantID, b.Name, b.Description, b.OriginalPrice, b.SellingPrice, b.TotalSessions, b.ValidityDays, b.IsActive, b.CreatedAt, b.UpdatedAt)
	if err != nil {
		return err
	}

	// Insert items
	for i := range b.Items {
		item := &b.Items[i]
		item.ID = uuid.New().String()
		item.BundleID = b.ID
		if item.DoctorFeeType == "" {
			item.DoctorFeeType = "fixed"
		}
		_, err := r.db.DB.Exec(`INSERT INTO course_bundle_items (id, bundle_id, service_id, sessions, doctor_fee_per_session, doctor_fee_type, sort_order, created_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
			item.ID, item.BundleID, item.ServiceID, item.Sessions, item.DoctorFeePerSession, item.DoctorFeeType, item.SortOrder, time.Now())
		if err != nil {
			return err
		}
	}

	return nil
}

func (r *Repository) GetBundle(tenantID, id string) (*CourseBundle, error) {
	b := &CourseBundle{}
	query := `SELECT id, tenant_id, name, COALESCE(description,''), original_price, selling_price, total_sessions, validity_days, is_active, created_at, updated_at
		FROM course_bundles WHERE tenant_id=$1 AND id=$2`
	err := r.db.DB.QueryRow(query, tenantID, id).Scan(&b.ID, &b.TenantID, &b.Name, &b.Description, &b.OriginalPrice, &b.SellingPrice, &b.TotalSessions, &b.ValidityDays, &b.IsActive, &b.CreatedAt, &b.UpdatedAt)
	if err != nil {
		return nil, err
	}

	// Load items
	items, _ := r.ListBundleItems(b.ID)
	b.Items = items
	return b, nil
}

func (r *Repository) ListBundles(tenantID string) ([]*CourseBundle, error) {
	query := `SELECT id, tenant_id, name, COALESCE(description,''), original_price, selling_price, total_sessions, validity_days, is_active, created_at, updated_at
		FROM course_bundles WHERE tenant_id=$1 ORDER BY created_at DESC`
	rows, err := r.db.DB.Query(query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var bundles []*CourseBundle
	for rows.Next() {
		b := &CourseBundle{}
		if err := rows.Scan(&b.ID, &b.TenantID, &b.Name, &b.Description, &b.OriginalPrice, &b.SellingPrice, &b.TotalSessions, &b.ValidityDays, &b.IsActive, &b.CreatedAt, &b.UpdatedAt); err != nil {
			return nil, err
		}
		items, _ := r.ListBundleItems(b.ID)
		b.Items = items
		bundles = append(bundles, b)
	}
	return bundles, nil
}

func (r *Repository) UpdateBundle(b *CourseBundle) error {
	b.UpdatedAt = time.Now()
	_, err := r.db.DB.Exec(`UPDATE course_bundles SET name=$1, description=$2, original_price=$3, selling_price=$4, total_sessions=$5, validity_days=$6, is_active=$7, updated_at=$8
		WHERE tenant_id=$9 AND id=$10`,
		b.Name, b.Description, b.OriginalPrice, b.SellingPrice, b.TotalSessions, b.ValidityDays, b.IsActive, b.UpdatedAt, b.TenantID, b.ID)
	if err != nil {
		return err
	}

	// Sync items by position instead of delete-and-recreate: course_usage_logs
	// reference the item rows with ON DELETE CASCADE, so recreating them on every
	// edit would wipe the course's usage history (and the doctor fees in it).
	existing := map[int]string{}
	if rows, err := r.db.DB.Query(`SELECT id::text, sort_order FROM course_bundle_items WHERE bundle_id=$1`, b.ID); err == nil {
		for rows.Next() {
			var id string
			var order int
			if rows.Scan(&id, &order) == nil {
				existing[order] = id
			}
		}
		rows.Close()
	}
	for i := range b.Items {
		item := &b.Items[i]
		item.BundleID = b.ID
		if item.DoctorFeeType == "" {
			item.DoctorFeeType = "fixed"
		}
		if id, ok := existing[item.SortOrder]; ok {
			item.ID = id
			delete(existing, item.SortOrder)
			r.db.DB.Exec(`UPDATE course_bundle_items SET service_id=$1, sessions=$2, doctor_fee_per_session=$3, doctor_fee_type=$4 WHERE id=$5`,
				item.ServiceID, item.Sessions, item.DoctorFeePerSession, item.DoctorFeeType, id)
			continue
		}
		item.ID = uuid.New().String()
		r.db.DB.Exec(`INSERT INTO course_bundle_items (id, bundle_id, service_id, sessions, doctor_fee_per_session, doctor_fee_type, sort_order, created_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
			item.ID, item.BundleID, item.ServiceID, item.Sessions, item.DoctorFeePerSession, item.DoctorFeeType, item.SortOrder, time.Now())
	}
	// Items the owner removed from the course
	for _, id := range existing {
		r.db.DB.Exec(`DELETE FROM course_bundle_items WHERE id=$1`, id)
	}
	return nil
}

func (r *Repository) DeleteBundle(tenantID, id string) error {
	_, err := r.db.DB.Exec(`DELETE FROM course_bundles WHERE tenant_id=$1 AND id=$2`, tenantID, id)
	return err
}

func (r *Repository) ListBundleItems(bundleID string) ([]CourseBundleItem, error) {
	query := `SELECT bi.id, bi.bundle_id, bi.service_id, COALESCE(cs.name,''), bi.sessions, bi.doctor_fee_per_session, COALESCE(bi.doctor_fee_type,'fixed'), bi.sort_order
		FROM course_bundle_items bi LEFT JOIN clinic_services cs ON bi.service_id=cs.id
		WHERE bi.bundle_id=$1 ORDER BY bi.sort_order`
	rows, err := r.db.DB.Query(query, bundleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []CourseBundleItem
	for rows.Next() {
		item := CourseBundleItem{}
		if err := rows.Scan(&item.ID, &item.BundleID, &item.ServiceID, &item.ServiceName, &item.Sessions, &item.DoctorFeePerSession, &item.DoctorFeeType, &item.SortOrder); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

// ==================== Course Purchases ====================

func (r *Repository) CreatePurchase(p *CoursePurchase) error {
	p.ID = uuid.New().String()
	p.CreatedAt = time.Now()
	p.UpdatedAt = time.Now()
	p.PurchasedAt = time.Now()
	p.Status = "active"
	p.RemainingSessions = p.TotalSessions

	// Generate purchase number
	dateStr := p.CreatedAt.Format("20060102")
	var count int
	r.db.DB.QueryRow(`SELECT COUNT(*)+1 FROM course_purchases WHERE tenant_id=$1`, p.TenantID).Scan(&count)
	p.PurchaseNumber = fmt.Sprintf("CRS-%s-%03d", dateStr, count)

	// Calculate expiry
	bundle := &CourseBundle{}
	r.db.DB.QueryRow(`SELECT validity_days FROM course_bundles WHERE id=$1`, p.BundleID).Scan(&bundle.ValidityDays)
	if bundle.ValidityDays > 0 {
		exp := p.PurchasedAt.AddDate(0, 0, bundle.ValidityDays)
		p.ExpiresAt = &exp
	}

	query := `INSERT INTO course_purchases (id, tenant_id, bundle_id, patient_id, purchase_number, price_paid, total_sessions, used_sessions, remaining_sessions, status, purchased_at, expires_at, notes, created_by, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)`
	_, err := r.db.DB.Exec(query, p.ID, p.TenantID, p.BundleID, p.PatientID, p.PurchaseNumber, p.PricePaid, p.TotalSessions, p.UsedSessions, p.RemainingSessions, p.Status, p.PurchasedAt, p.ExpiresAt, p.Notes, p.CreatedBy, p.CreatedAt, p.UpdatedAt)
	if err != nil {
		return err
	}

	// A course sale is real money received: record it once in the ERP ledger.
	var bundleName, patientName string
	r.db.DB.QueryRow(`SELECT COALESCE(name,'') FROM course_bundles WHERE id=$1`, p.BundleID).Scan(&bundleName)
	r.db.DB.QueryRow(`SELECT COALESCE(first_name||' '||last_name,'') FROM patients WHERE id=$1`, p.PatientID).Scan(&patientName)
	_, err = clinicledger.New(r.db).RecordIncome(clinicledger.Income{
		TenantID:      p.TenantID,
		RefType:       clinicledger.RefCoursePurchase,
		RefID:         p.ID,
		Category:      clinicledger.CategoryCourse,
		Description:   fmt.Sprintf("ขายคอร์ส %s (%s)", bundleName, p.PurchaseNumber),
		CustomerName:  patientName,
		Amount:        p.PricePaid,
		PaymentMethod: p.PaymentMethod,
		BankAccountID: p.BankAccountID,
		CreatedBy:     p.CreatedBy,
		Source:        "course",
		Channel:       p.Channel,
		SlipURL:       p.SlipURL,
	})
	return err
}

func (r *Repository) GetPurchase(tenantID, id string) (*CoursePurchase, error) {
	p := &CoursePurchase{}
	query := `SELECT cp.id, cp.tenant_id, cp.bundle_id, COALESCE(cb.name,''), cp.patient_id, COALESCE(pt.first_name||' '||pt.last_name,''),
		cp.purchase_number, cp.price_paid, cp.total_sessions, cp.used_sessions, cp.remaining_sessions, cp.status,
		cp.purchased_at, cp.expires_at, COALESCE(cp.notes,''), COALESCE(cp.created_by,''), cp.created_at, cp.updated_at
		FROM course_purchases cp
		LEFT JOIN course_bundles cb ON cp.bundle_id=cb.id
		LEFT JOIN patients pt ON cp.patient_id=pt.id
		WHERE cp.tenant_id=$1 AND cp.id=$2`
	err := r.db.DB.QueryRow(query, tenantID, id).Scan(&p.ID, &p.TenantID, &p.BundleID, &p.BundleName, &p.PatientID, &p.PatientName,
		&p.PurchaseNumber, &p.PricePaid, &p.TotalSessions, &p.UsedSessions, &p.RemainingSessions, &p.Status,
		&p.PurchasedAt, &p.ExpiresAt, &p.Notes, &p.CreatedBy, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (r *Repository) ListPurchases(tenantID, patientID, status string) ([]*CoursePurchase, error) {
	query := `SELECT cp.id, cp.tenant_id, cp.bundle_id, COALESCE(cb.name,''), cp.patient_id, COALESCE(pt.first_name||' '||pt.last_name,''),
		cp.purchase_number, cp.price_paid, cp.total_sessions, cp.used_sessions, cp.remaining_sessions, cp.status,
		cp.purchased_at, cp.expires_at, COALESCE(cp.notes,''), COALESCE(cp.created_by,''), cp.created_at, cp.updated_at
		FROM course_purchases cp
		LEFT JOIN course_bundles cb ON cp.bundle_id=cb.id
		LEFT JOIN patients pt ON cp.patient_id=pt.id
		WHERE cp.tenant_id=$1`
	args := []interface{}{tenantID}
	idx := 2

	if patientID != "" {
		query += fmt.Sprintf(" AND cp.patient_id=$%d", idx)
		args = append(args, patientID)
		idx++
	}
	if status != "" {
		query += fmt.Sprintf(" AND cp.status=$%d", idx)
		args = append(args, status)
		idx++
	}
	query += " ORDER BY cp.created_at DESC LIMIT 500"

	rows, err := r.db.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var purchases []*CoursePurchase
	for rows.Next() {
		p := &CoursePurchase{}
		if err := rows.Scan(&p.ID, &p.TenantID, &p.BundleID, &p.BundleName, &p.PatientID, &p.PatientName,
			&p.PurchaseNumber, &p.PricePaid, &p.TotalSessions, &p.UsedSessions, &p.RemainingSessions, &p.Status,
			&p.PurchasedAt, &p.ExpiresAt, &p.Notes, &p.CreatedBy, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		purchases = append(purchases, p)
	}
	return purchases, nil
}

// ==================== Use Course (ตัดครั้ง) ====================

func (r *Repository) UseCourse(tenantID, purchaseID, bundleItemID, doctorID, notes, createdBy string) (*CourseUsageLog, error) {
	tx, err := r.db.DB.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// Check purchase is active and has remaining sessions
	var remaining int
	var patientID, status string
	err = tx.QueryRow(`SELECT remaining_sessions, patient_id, status FROM course_purchases WHERE tenant_id=$1 AND id=$2 FOR UPDATE`,
		tenantID, purchaseID).Scan(&remaining, &patientID, &status)
	if err != nil {
		return nil, fmt.Errorf("purchase not found")
	}
	if status != "active" {
		return nil, fmt.Errorf("คอร์สนี้ไม่ได้อยู่ในสถานะใช้งาน (สถานะ: %s)", status)
	}
	if remaining <= 0 {
		return nil, fmt.Errorf("คอร์สนี้ใช้ครบแล้ว")
	}

	// Get bundle item info
	var serviceID, serviceName, feeType string
	var feePerSession float64
	err = tx.QueryRow(`SELECT bi.service_id, COALESCE(cs.name,''), bi.doctor_fee_per_session, COALESCE(bi.doctor_fee_type,'fixed')
		FROM course_bundle_items bi LEFT JOIN clinic_services cs ON bi.service_id=cs.id
		WHERE bi.id=$1`, bundleItemID).Scan(&serviceID, &serviceName, &feePerSession, &feeType)
	if err != nil {
		return nil, fmt.Errorf("bundle item not found")
	}

	// Calculate doctor fee
	doctorFee := feePerSession
	if feeType == "percent" {
		// Get service price for percent calculation
		var servicePrice float64
		r.db.DB.QueryRow(`SELECT price FROM clinic_services WHERE id=$1`, serviceID).Scan(&servicePrice)
		doctorFee = servicePrice * feePerSession / 100
	}

	// Get doctor name
	doctorName := ""
	if doctorID != "" {
		r.db.DB.QueryRow(`SELECT COALESCE(name,'') FROM doctors WHERE id=$1`, doctorID).Scan(&doctorName)
	}

	// Create usage log
	log := &CourseUsageLog{
		ID:           uuid.New().String(),
		TenantID:     tenantID,
		PurchaseID:   purchaseID,
		BundleItemID: bundleItemID,
		ServiceID:    serviceID,
		ServiceName:  serviceName,
		DoctorID:     doctorID,
		DoctorName:   doctorName,
		PatientID:    patientID,
		DoctorFee:    doctorFee,
		FeeStatus:    "pending",
		Notes:        notes,
		UsedAt:       time.Now(),
		CreatedBy:    createdBy,
		CreatedAt:    time.Now(),
	}

	_, err = tx.Exec(`INSERT INTO course_usage_logs (id, tenant_id, purchase_id, bundle_item_id, service_id, doctor_id, patient_id, service_name, doctor_name, doctor_fee, notes, used_at, created_by, created_at)
		VALUES ($1,$2,$3,$4,$5,NULLIF($6,'')::uuid,$7,$8,$9,$10,$11,$12,$13,$14)`,
		log.ID, log.TenantID, log.PurchaseID, log.BundleItemID, log.ServiceID, log.DoctorID, log.PatientID,
		log.ServiceName, log.DoctorName, log.DoctorFee, log.Notes, log.UsedAt, log.CreatedBy, log.CreatedAt)
	if err != nil {
		return nil, err
	}

	// Update purchase: decrement remaining, increment used
	newRemaining := remaining - 1
	newStatus := "active"
	if newRemaining <= 0 {
		newStatus = "completed"
	}
	_, err = tx.Exec(`UPDATE course_purchases SET used_sessions=used_sessions+1, remaining_sessions=$1, status=$2, updated_at=NOW()
		WHERE tenant_id=$3 AND id=$4`, newRemaining, newStatus, tenantID, purchaseID)
	if err != nil {
		return nil, err
	}

	return log, tx.Commit()
}

// ==================== Usage Logs ====================

func (r *Repository) ListUsageLogs(tenantID, purchaseID, doctorID string) ([]*CourseUsageLog, error) {
	query := `SELECT ul.id, ul.tenant_id, ul.purchase_id, ul.bundle_item_id, ul.service_id, ul.service_name,
		COALESCE(ul.doctor_id::text,''), ul.doctor_name, ul.patient_id, COALESCE(pt.first_name||' '||pt.last_name,''),
		ul.doctor_fee, ul.fee_status, COALESCE(ul.notes,''), ul.used_at, COALESCE(ul.created_by,''), ul.created_at
		FROM course_usage_logs ul
		LEFT JOIN patients pt ON ul.patient_id=pt.id
		WHERE ul.tenant_id=$1`
	args := []interface{}{tenantID}
	idx := 2

	if purchaseID != "" {
		query += fmt.Sprintf(" AND ul.purchase_id=$%d", idx)
		args = append(args, purchaseID)
		idx++
	}
	if doctorID != "" {
		query += fmt.Sprintf(" AND ul.doctor_id=$%d", idx)
		args = append(args, doctorID)
		idx++
	}
	query += " ORDER BY ul.used_at DESC LIMIT 500"

	rows, err := r.db.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var logs []*CourseUsageLog
	for rows.Next() {
		l := &CourseUsageLog{}
		if err := rows.Scan(&l.ID, &l.TenantID, &l.PurchaseID, &l.BundleItemID, &l.ServiceID, &l.ServiceName,
			&l.DoctorID, &l.DoctorName, &l.PatientID, &l.PatientName,
			&l.DoctorFee, &l.FeeStatus, &l.Notes, &l.UsedAt, &l.CreatedBy, &l.CreatedAt); err != nil {
			return nil, err
		}
		logs = append(logs, l)
	}
	return logs, nil
}

// ==================== Doctor Fee Summary ====================

// feeRows unions both places a doctor fee is earned: a course session used
// (course_usage_logs) and a completed OPD visit (opd_visits.doctor_fee).
const feeRows = `
	SELECT COALESCE(doctor_id::text,'') AS doctor_id, COALESCE(doctor_name,'ไม่ระบุ') AS doctor_name,
		doctor_fee AS fee, fee_status AS status, used_at AS at
	FROM course_usage_logs WHERE tenant_id=$1
	UNION ALL
	SELECT COALESCE(v.doctor_id::text,''), COALESCE(d.name,'ไม่ระบุ'),
		v.doctor_fee, v.doctor_fee_status, v.visit_date::timestamptz
	FROM opd_visits v LEFT JOIN doctors d ON v.doctor_id=d.id
	WHERE v.tenant_id=$1 AND v.status='completed' AND v.doctor_fee > 0`

func (r *Repository) GetDoctorFeeSummary(tenantID, doctorID, dateFrom, dateTo string) ([]*DoctorFeeSummary, error) {
	query := `SELECT doctor_id, MAX(doctor_name), SUM(fee),
		COALESCE(SUM(CASE WHEN status='pending' THEN fee ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN status='paid' THEN fee ELSE 0 END),0), COUNT(*)
		FROM (` + feeRows + `) f WHERE fee > 0`
	args := []interface{}{tenantID}
	idx := 2

	if doctorID != "" {
		query += fmt.Sprintf(" AND doctor_id=$%d", idx)
		args = append(args, doctorID)
		idx++
	}
	if dateFrom != "" {
		query += fmt.Sprintf(" AND at >= $%d::date", idx)
		args = append(args, dateFrom)
		idx++
	}
	if dateTo != "" {
		query += fmt.Sprintf(" AND at < ($%d::date + interval '1 day')", idx)
		args = append(args, dateTo)
		idx++
	}
	query += " GROUP BY doctor_id ORDER BY SUM(fee) DESC"

	rows, err := r.db.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var summaries []*DoctorFeeSummary
	for rows.Next() {
		s := &DoctorFeeSummary{}
		if err := rows.Scan(&s.DoctorID, &s.DoctorName, &s.TotalFee, &s.PendingFee, &s.PaidFee, &s.TotalSession); err != nil {
			return nil, err
		}
		summaries = append(summaries, s)
	}
	return summaries, nil
}

// PayDoctorFees marks every pending fee of a doctor in the period as paid and
// books one expense for the total in the ERP ledger.
func (r *Repository) PayDoctorFees(tenantID, doctorID, dateFrom, dateTo, paidBy string) (float64, error) {
	tx, err := r.db.DB.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	var total float64
	var doctorName string
	tx.QueryRow(`SELECT COALESCE(name,'') FROM doctors WHERE id=$1`, doctorID).Scan(&doctorName)

	var courseTotal, visitTotal float64
	err = tx.QueryRow(`WITH u AS (
		UPDATE course_usage_logs SET fee_status='paid', fee_paid_at=NOW()
		WHERE tenant_id=$1 AND doctor_id=$2 AND fee_status='pending'
			AND (NULLIF($3,'') IS NULL OR used_at >= NULLIF($3,'')::date) AND (NULLIF($4,'') IS NULL OR used_at < NULLIF($4,'')::date + interval '1 day')
		RETURNING doctor_fee) SELECT COALESCE(SUM(doctor_fee),0) FROM u`,
		tenantID, doctorID, dateFrom, dateTo).Scan(&courseTotal)
	if err != nil {
		return 0, err
	}
	err = tx.QueryRow(`WITH u AS (
		UPDATE opd_visits SET doctor_fee_status='paid', doctor_fee_paid_at=NOW()
		WHERE tenant_id=$1 AND doctor_id=$2 AND doctor_fee_status='pending' AND status='completed'
			AND (NULLIF($3,'') IS NULL OR visit_date >= NULLIF($3,'')::date) AND (NULLIF($4,'') IS NULL OR visit_date <= NULLIF($4,'')::date)
		RETURNING doctor_fee) SELECT COALESCE(SUM(doctor_fee),0) FROM u`,
		tenantID, doctorID, dateFrom, dateTo).Scan(&visitTotal)
	if err != nil {
		return 0, err
	}
	total = courseTotal + visitTotal
	if total <= 0 {
		return 0, nil
	}

	notes := fmt.Sprintf("ช่วง %s - %s", dateFrom, dateTo)
	if err := clinicledger.New(r.db).RecordDoctorFeePayout(tenantID, doctorName, uuid.New().String(), total, paidBy, notes); err != nil {
		return 0, err
	}
	return total, tx.Commit()
}

// ListDoctorFeeDetails lists every fee behind the summary (course sessions and
// completed visits), newest first, with the same filters as GetDoctorFeeSummary.
func (r *Repository) ListDoctorFeeDetails(tenantID, doctorID, dateFrom, dateTo string) ([]*DoctorFeeDetail, error) {
	query := `SELECT id, source, at, patient_name, service_name, doctor_id, doctor_name, fee, status, notes, created_by FROM (
		SELECT ul.id::text AS id, 'course' AS source, ul.used_at AS at,
			COALESCE(pt.first_name||' '||pt.last_name,'') AS patient_name, COALESCE(ul.service_name,'') AS service_name,
			COALESCE(ul.doctor_id::text,'') AS doctor_id, COALESCE(ul.doctor_name,'ไม่ระบุ') AS doctor_name,
			ul.doctor_fee AS fee, ul.fee_status AS status, COALESCE(ul.notes,'') AS notes, COALESCE(ul.created_by,'') AS created_by
		FROM course_usage_logs ul LEFT JOIN patients pt ON ul.patient_id = pt.id
		WHERE ul.tenant_id=$1
		UNION ALL
		SELECT v.id::text, 'visit', v.visit_date::timestamptz,
			COALESCE(pt.first_name||' '||pt.last_name,''),
			COALESCE(NULLIF((SELECT string_agg(vs.service_name, ', ') FROM opd_visit_services vs WHERE vs.visit_id = v.id), ''), 'Visit ' || COALESCE(v.visit_number,'')),
			COALESCE(v.doctor_id::text,''), COALESCE(d.name,'ไม่ระบุ'),
			v.doctor_fee, v.doctor_fee_status, COALESCE(v.notes,''), COALESCE(v.created_by,'')
		FROM opd_visits v LEFT JOIN patients pt ON v.patient_id = pt.id LEFT JOIN doctors d ON v.doctor_id = d.id
		WHERE v.tenant_id=$1 AND v.status='completed' AND v.doctor_fee > 0
	) f WHERE fee > 0`
	args := []interface{}{tenantID}
	idx := 2
	if doctorID != "" {
		query += fmt.Sprintf(" AND doctor_id=$%d", idx)
		args = append(args, doctorID)
		idx++
	}
	if dateFrom != "" {
		query += fmt.Sprintf(" AND at >= $%d::date", idx)
		args = append(args, dateFrom)
		idx++
	}
	if dateTo != "" {
		query += fmt.Sprintf(" AND at < ($%d::date + interval '1 day')", idx)
		args = append(args, dateTo)
		idx++
	}
	query += " ORDER BY at DESC LIMIT 500"

	rows, err := r.db.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	details := []*DoctorFeeDetail{}
	for rows.Next() {
		d := &DoctorFeeDetail{}
		if err := rows.Scan(&d.ID, &d.Source, &d.Date, &d.PatientName, &d.ServiceName, &d.DoctorID, &d.DoctorName,
			&d.Fee, &d.FeeStatus, &d.Notes, &d.CreatedBy); err != nil {
			return nil, err
		}
		details = append(details, d)
	}
	return details, nil
}

// SetBundleActive opens/closes a course for sale without touching anything else.
func (r *Repository) SetBundleActive(tenantID, id string, active bool) error {
	_, err := r.db.DB.Exec(`UPDATE course_bundles SET is_active=$1, updated_at=NOW() WHERE tenant_id=$2 AND id=$3`, active, tenantID, id)
	return err
}
