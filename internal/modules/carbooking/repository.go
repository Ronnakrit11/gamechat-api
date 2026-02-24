package carbooking

import (
	"fmt"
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

// ==================== Car Bookings ====================

func (r *Repository) CreateBooking(b *CarBooking) error {
	b.ID = uuid.New().String()
	b.CreatedAt = time.Now()
	b.UpdatedAt = time.Now()
	if b.Status == "" {
		b.Status = "pending"
	}

	tx, err := r.db.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	dateStr := b.CreatedAt.Format("20060102")
	var count int
	tx.QueryRow(`SELECT COUNT(*)+1 FROM car_bookings WHERE tenant_id=$1 FOR UPDATE`, b.TenantID).Scan(&count)
	b.BookingNumber = fmt.Sprintf("BK-%s-%03d", dateStr, count)

	_, err = tx.Exec(`INSERT INTO car_bookings (id,tenant_id,car_id,customer_id,booking_number,deposit,total_price,pickup_date,status,notes,created_by,created_at,updated_at) VALUES ($1,$2,$3,NULLIF($4,'')::uuid,$5,$6,$7,$8,$9,$10,$11,$12,$13)`,
		b.ID, b.TenantID, b.CarID, b.CustomerID, b.BookingNumber, b.Deposit, b.TotalPrice, b.PickupDate, b.Status, b.Notes, b.CreatedBy, b.CreatedAt, b.UpdatedAt)
	if err != nil {
		return err
	}

	if _, err := tx.Exec(`UPDATE cars SET status='reserved', updated_at=NOW() WHERE tenant_id=$1 AND id=$2`, b.TenantID, b.CarID); err != nil {
		return err
	}

	return tx.Commit()
}

func (r *Repository) ListBookings(tenantID, status string) ([]*CarBooking, error) {
	query := `SELECT b.id,b.tenant_id,b.car_id,COALESCE(c.brand||' '||c.model||' ('||c.year::text||')',''),b.customer_id,COALESCE(cu.first_name||' '||cu.last_name,''),b.booking_number,b.deposit,b.total_price,b.pickup_date,b.status,COALESCE(b.notes,''),COALESCE(b.created_by,''),b.created_at,b.updated_at
		FROM car_bookings b LEFT JOIN cars c ON b.car_id=c.id LEFT JOIN car_customers cu ON b.customer_id=cu.id WHERE b.tenant_id=$1`
	args := []interface{}{tenantID}
	idx := 2
	if status != "" {
		query += fmt.Sprintf(" AND b.status=$%d", idx)
		args = append(args, status)
		idx++
	}
	query += " ORDER BY b.created_at DESC LIMIT 500"
	rows, err := r.db.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []*CarBooking
	for rows.Next() {
		b := &CarBooking{}
		if err := rows.Scan(&b.ID, &b.TenantID, &b.CarID, &b.CarName, &b.CustomerID, &b.CustomerName, &b.BookingNumber, &b.Deposit, &b.TotalPrice, &b.PickupDate, &b.Status, &b.Notes, &b.CreatedBy, &b.CreatedAt, &b.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, b)
	}
	return list, nil
}

func (r *Repository) GetBooking(tenantID, id string) (*CarBooking, error) {
	b := &CarBooking{}
	query := `SELECT b.id,b.tenant_id,b.car_id,COALESCE(c.brand||' '||c.model||' ('||c.year::text||')',''),b.customer_id,COALESCE(cu.first_name||' '||cu.last_name,''),b.booking_number,b.deposit,b.total_price,b.pickup_date,b.status,COALESCE(b.notes,''),COALESCE(b.created_by,''),b.created_at,b.updated_at
		FROM car_bookings b LEFT JOIN cars c ON b.car_id=c.id LEFT JOIN car_customers cu ON b.customer_id=cu.id WHERE b.tenant_id=$1 AND b.id=$2`
	err := r.db.DB.QueryRow(query, tenantID, id).Scan(&b.ID, &b.TenantID, &b.CarID, &b.CarName, &b.CustomerID, &b.CustomerName, &b.BookingNumber, &b.Deposit, &b.TotalPrice, &b.PickupDate, &b.Status, &b.Notes, &b.CreatedBy, &b.CreatedAt, &b.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return b, nil
}

func (r *Repository) UpdateBookingStatus(tenantID, id, status string) error {
	tx, err := r.db.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var carID string
	if err := tx.QueryRow(`SELECT car_id FROM car_bookings WHERE tenant_id=$1 AND id=$2 FOR UPDATE`, tenantID, id).Scan(&carID); err != nil {
		return err
	}

	if _, err := tx.Exec(`UPDATE car_bookings SET status=$1, updated_at=NOW() WHERE tenant_id=$2 AND id=$3`, status, tenantID, id); err != nil {
		return err
	}

	var carStatus string
	switch status {
	case "completed":
		carStatus = "sold"
	case "cancelled":
		carStatus = "available"
	case "confirmed":
		carStatus = "reserved"
	}
	if carStatus != "" {
		if _, err := tx.Exec(`UPDATE cars SET status=$1, updated_at=NOW() WHERE tenant_id=$2 AND id=$3`, carStatus, tenantID, carID); err != nil {
			return err
		}
	}

	return tx.Commit()
}

// ==================== Service Jobs ====================

func (r *Repository) CreateJob(j *ServiceJob) error {
	j.ID = uuid.New().String()
	j.CreatedAt = time.Now()
	j.UpdatedAt = time.Now()
	if j.Status == "" {
		j.Status = "pending"
	}

	tx, err := r.db.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	dateStr := j.CreatedAt.Format("20060102")
	var count int
	tx.QueryRow(`SELECT COUNT(*)+1 FROM service_jobs WHERE tenant_id=$1 FOR UPDATE`, j.TenantID).Scan(&count)
	j.JobNumber = fmt.Sprintf("SJ-%s-%03d", dateStr, count)

	_, err = tx.Exec(`INSERT INTO service_jobs (id,tenant_id,car_id,customer_id,job_number,job_type,title,description,external_plate,external_brand,external_model,estimated_price,actual_price,status,started_at,completed_at,notes,created_by,created_at,updated_at) VALUES ($1,$2,NULLIF($3,'')::uuid,NULLIF($4,'')::uuid,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20)`,
		j.ID, j.TenantID, j.CarID, j.CustomerID, j.JobNumber, j.JobType, j.Title, j.Description, j.ExternalPlate, j.ExternalBrand, j.ExternalModel, j.EstimatedPrice, j.ActualPrice, j.Status, j.StartedAt, j.CompletedAt, j.Notes, j.CreatedBy, j.CreatedAt, j.UpdatedAt)
	if err != nil {
		return err
	}

	if _, err := tx.Exec(`INSERT INTO service_job_logs (id,job_id,status,note,created_by,created_at) VALUES ($1,$2,$3,$4,$5,$6)`,
		uuid.New().String(), j.ID, j.Status, "สร้างงานใหม่", j.CreatedBy, j.CreatedAt); err != nil {
		return err
	}

	if j.CarID != "" {
		if _, err := tx.Exec(`UPDATE cars SET status='service', updated_at=NOW() WHERE tenant_id=$1 AND id=$2`, j.TenantID, j.CarID); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *Repository) ListJobs(tenantID, status, jobType string) ([]*ServiceJob, error) {
	query := `SELECT j.id,j.tenant_id,COALESCE(j.car_id::text,''),COALESCE(c.brand||' '||c.model,''),COALESCE(j.customer_id::text,''),COALESCE(cu.first_name||' '||cu.last_name,''),j.job_number,j.job_type,j.title,COALESCE(j.description,''),COALESCE(j.external_plate,''),COALESCE(j.external_brand,''),COALESCE(j.external_model,''),j.estimated_price,j.actual_price,j.status,j.started_at,j.completed_at,COALESCE(j.notes,''),COALESCE(j.created_by,''),j.created_at,j.updated_at
		FROM service_jobs j LEFT JOIN cars c ON j.car_id=c.id LEFT JOIN car_customers cu ON j.customer_id=cu.id WHERE j.tenant_id=$1`
	args := []interface{}{tenantID}
	idx := 2
	if status != "" {
		query += fmt.Sprintf(" AND j.status=$%d", idx)
		args = append(args, status)
		idx++
	}
	if jobType != "" {
		query += fmt.Sprintf(" AND j.job_type=$%d", idx)
		args = append(args, jobType)
		idx++
	}
	query += " ORDER BY j.created_at DESC LIMIT 500"
	rows, err := r.db.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []*ServiceJob
	for rows.Next() {
		j := &ServiceJob{}
		if err := rows.Scan(&j.ID, &j.TenantID, &j.CarID, &j.CarName, &j.CustomerID, &j.CustomerName, &j.JobNumber, &j.JobType, &j.Title, &j.Description, &j.ExternalPlate, &j.ExternalBrand, &j.ExternalModel, &j.EstimatedPrice, &j.ActualPrice, &j.Status, &j.StartedAt, &j.CompletedAt, &j.Notes, &j.CreatedBy, &j.CreatedAt, &j.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, j)
	}
	return list, nil
}

func (r *Repository) GetJob(tenantID, id string) (*ServiceJob, error) {
	j := &ServiceJob{}
	query := `SELECT j.id,j.tenant_id,COALESCE(j.car_id::text,''),COALESCE(c.brand||' '||c.model,''),COALESCE(j.customer_id::text,''),COALESCE(cu.first_name||' '||cu.last_name,''),j.job_number,j.job_type,j.title,COALESCE(j.description,''),COALESCE(j.external_plate,''),COALESCE(j.external_brand,''),COALESCE(j.external_model,''),j.estimated_price,j.actual_price,j.status,j.started_at,j.completed_at,COALESCE(j.notes,''),COALESCE(j.created_by,''),j.created_at,j.updated_at
		FROM service_jobs j LEFT JOIN cars c ON j.car_id=c.id LEFT JOIN car_customers cu ON j.customer_id=cu.id WHERE j.tenant_id=$1 AND j.id=$2`
	err := r.db.DB.QueryRow(query, tenantID, id).Scan(&j.ID, &j.TenantID, &j.CarID, &j.CarName, &j.CustomerID, &j.CustomerName, &j.JobNumber, &j.JobType, &j.Title, &j.Description, &j.ExternalPlate, &j.ExternalBrand, &j.ExternalModel, &j.EstimatedPrice, &j.ActualPrice, &j.Status, &j.StartedAt, &j.CompletedAt, &j.Notes, &j.CreatedBy, &j.CreatedAt, &j.UpdatedAt)
	if err != nil {
		return nil, err
	}

	// Load items
	iRows, _ := r.db.DB.Query(`SELECT id,job_id,COALESCE(part_id::text,''),part_name,quantity,unit_price,total_price,is_labor FROM service_job_items WHERE job_id=$1 ORDER BY created_at`, id)
	if iRows != nil {
		defer iRows.Close()
		for iRows.Next() {
			item := ServiceJobItem{}
			iRows.Scan(&item.ID, &item.JobID, &item.PartID, &item.PartName, &item.Quantity, &item.UnitPrice, &item.TotalPrice, &item.IsLabor)
			j.Items = append(j.Items, item)
		}
	}

	// Load logs
	lRows, _ := r.db.DB.Query(`SELECT id,job_id,status,COALESCE(note,''),COALESCE(created_by,''),created_at FROM service_job_logs WHERE job_id=$1 ORDER BY created_at`, id)
	if lRows != nil {
		defer lRows.Close()
		for lRows.Next() {
			log := ServiceJobLog{}
			lRows.Scan(&log.ID, &log.JobID, &log.Status, &log.Note, &log.CreatedBy, &log.CreatedAt)
			j.Logs = append(j.Logs, log)
		}
	}

	return j, nil
}

func (r *Repository) UpdateJobStatus(tenantID, id, status, note, createdBy string) error {
	tx, err := r.db.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	now := time.Now()
	updates := "status=$1, updated_at=$2"
	args := []interface{}{status, now}
	idx := 3

	if status == "in_progress" {
		updates += fmt.Sprintf(", started_at=$%d", idx)
		args = append(args, now)
		idx++
	}
	if status == "completed" || status == "delivered" {
		updates += fmt.Sprintf(", completed_at=$%d", idx)
		args = append(args, now)
		idx++
	}

	args = append(args, tenantID, id)
	query := fmt.Sprintf("UPDATE service_jobs SET %s WHERE tenant_id=$%d AND id=$%d", updates, idx, idx+1)
	if _, err := tx.Exec(query, args...); err != nil {
		return err
	}

	if _, err := tx.Exec(`INSERT INTO service_job_logs (id,job_id,status,note,created_by,created_at) VALUES ($1,$2,$3,$4,$5,$6)`,
		uuid.New().String(), id, status, note, createdBy, now); err != nil {
		return err
	}

	if status == "completed" || status == "delivered" {
		var carID string
		tx.QueryRow(`SELECT COALESCE(car_id::text,'') FROM service_jobs WHERE id=$1`, id).Scan(&carID)
		if carID != "" {
			if _, err := tx.Exec(`UPDATE cars SET status='available', updated_at=NOW() WHERE tenant_id=$1 AND id=$2`, tenantID, carID); err != nil {
				return err
			}
		}
	}

	return tx.Commit()
}

func (r *Repository) AddJobItem(tenantID string, item *ServiceJobItem) error {
	item.ID = uuid.New().String()
	item.TotalPrice = item.Quantity * item.UnitPrice

	tx, err := r.db.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`INSERT INTO service_job_items (id,job_id,part_id,part_name,quantity,unit_price,total_price,is_labor,created_at) VALUES ($1,$2,NULLIF($3,'')::uuid,$4,$5,$6,$7,$8,$9)`,
		item.ID, item.JobID, item.PartID, item.PartName, item.Quantity, item.UnitPrice, item.TotalPrice, item.IsLabor, time.Now()); err != nil {
		return err
	}

	if !item.IsLabor && item.PartID != "" {
		if _, err := tx.Exec(`UPDATE car_parts SET current_stock=current_stock-$1, updated_at=NOW() WHERE tenant_id=$2 AND id=$3`, item.Quantity, tenantID, item.PartID); err != nil {
			return err
		}
	}

	if _, err := tx.Exec(`UPDATE service_jobs SET actual_price=(SELECT COALESCE(SUM(total_price),0) FROM service_job_items WHERE job_id=$1), updated_at=NOW() WHERE id=$1`, item.JobID); err != nil {
		return err
	}

	return tx.Commit()
}

func (r *Repository) DeleteJobItem(tenantID, jobID, itemID string) error {
	tx, err := r.db.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var partID string
	var qty float64
	var isLabor bool
	if err := tx.QueryRow(`SELECT COALESCE(part_id::text,''),quantity,is_labor FROM service_job_items WHERE id=$1 AND job_id=$2`, itemID, jobID).Scan(&partID, &qty, &isLabor); err != nil {
		return err
	}

	if !isLabor && partID != "" {
		if _, err := tx.Exec(`UPDATE car_parts SET current_stock=current_stock+$1, updated_at=NOW() WHERE tenant_id=$2 AND id=$3`, qty, tenantID, partID); err != nil {
			return err
		}
	}

	if _, err := tx.Exec(`DELETE FROM service_job_items WHERE id=$1 AND job_id=$2`, itemID, jobID); err != nil {
		return err
	}

	if _, err := tx.Exec(`UPDATE service_jobs SET actual_price=(SELECT COALESCE(SUM(total_price),0) FROM service_job_items WHERE job_id=$1), updated_at=NOW() WHERE id=$1`, jobID); err != nil {
		return err
	}

	return tx.Commit()
}

// ==================== Dashboard ====================

func (r *Repository) GetDashboard(tenantID string) (*CarDashboard, error) {
	d := &CarDashboard{}
	query := `
		SELECT
			(SELECT COUNT(*) FROM cars WHERE tenant_id=$1),
			(SELECT COUNT(*) FROM cars WHERE tenant_id=$1 AND status='available'),
			(SELECT COUNT(*) FROM cars WHERE tenant_id=$1 AND status='reserved'),
			(SELECT COUNT(*) FROM cars WHERE tenant_id=$1 AND status='sold'),
			(SELECT COUNT(*) FROM cars WHERE tenant_id=$1 AND status='service'),
			(SELECT COUNT(*) FROM car_bookings WHERE tenant_id=$1 AND status IN ('pending','confirmed')),
			(SELECT COUNT(*) FROM service_jobs WHERE tenant_id=$1 AND status IN ('pending','in_progress','waiting_parts')),
			(SELECT COALESCE(SUM(current_stock * cost_price),0) FROM car_parts WHERE tenant_id=$1),
			(SELECT COUNT(*) FROM car_parts WHERE tenant_id=$1 AND current_stock <= min_stock AND is_active=true),
			(SELECT COUNT(*) FROM car_customers WHERE tenant_id=$1)
	`
	err := r.db.DB.QueryRow(query, tenantID).Scan(
		&d.TotalCars, &d.AvailableCars, &d.ReservedCars, &d.SoldCars, &d.ServiceCars,
		&d.PendingBookings, &d.ActiveJobs, &d.TotalPartsValue, &d.LowStockParts, &d.TotalCustomers,
	)
	if err != nil {
		return nil, err
	}
	return d, nil
}
