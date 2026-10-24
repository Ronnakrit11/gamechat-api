package clinicbooking

import (
	"database/sql"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"github.com/ronnakrit/chat-api/internal/storage"
)

type Repository struct {
	db *storage.Postgres
}

func NewRepository(db *storage.Postgres) *Repository {
	r := &Repository{db: db}
	r.ensureSchema()
	return r
}

func (r *Repository) ensureSchema() {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS clinic_booking_settings (
			tenant_id UUID PRIMARY KEY,
			open_time VARCHAR(5) NOT NULL DEFAULT '09:00',
			close_time VARCHAR(5) NOT NULL DEFAULT '18:00',
			closed_weekdays TEXT NOT NULL DEFAULT '',
			slot_step_minutes INT NOT NULL DEFAULT 0,
			advance_days INT NOT NULL DEFAULT 30,
			hold_minutes INT NOT NULL DEFAULT 30,
			slip2go_secret TEXT NOT NULL DEFAULT '',
			slip2go_base_url TEXT NOT NULL DEFAULT '',
			receiver_account_type VARCHAR(10) NOT NULL DEFAULT '',
			receiver_account_number VARCHAR(50) NOT NULL DEFAULT '',
			payment_instructions TEXT NOT NULL DEFAULT '',
			updated_at TIMESTAMP NOT NULL DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS booking_item_config (
			tenant_id UUID NOT NULL,
			item_type VARCHAR(10) NOT NULL,
			item_id UUID NOT NULL,
			slot_capacity INT NOT NULL DEFAULT 1,
			deposit_amount NUMERIC(14,2) NOT NULL DEFAULT 0,
			duration_minutes INT NOT NULL DEFAULT 0,
			PRIMARY KEY (tenant_id, item_type, item_id)
		)`,
		`CREATE TABLE IF NOT EXISTS slot_reservations (
			id UUID PRIMARY KEY,
			tenant_id UUID NOT NULL,
			item_type VARCHAR(10) NOT NULL,
			item_id UUID NOT NULL,
			item_name VARCHAR(255) NOT NULL DEFAULT '',
			conversation_id TEXT NOT NULL DEFAULT '',
			channel VARCHAR(30) NOT NULL DEFAULT '',
			customer_name VARCHAR(255) NOT NULL DEFAULT '',
			customer_phone VARCHAR(50) NOT NULL DEFAULT '',
			slot_date DATE NOT NULL,
			start_time TIMESTAMPTZ NOT NULL,
			end_time TIMESTAMPTZ NOT NULL,
			status VARCHAR(20) NOT NULL,
			deposit_amount NUMERIC(14,2) NOT NULL DEFAULT 0,
			deposit_paid BOOLEAN NOT NULL DEFAULT FALSE,
			slip_trans_ref VARCHAR(100) NOT NULL DEFAULT '',
			slip_amount NUMERIC(14,2) NOT NULL DEFAULT 0,
			slip_verified_at TIMESTAMPTZ,
			hold_expires_at TIMESTAMPTZ,
			appointment_id TEXT NOT NULL DEFAULT '',
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`ALTER TABLE clinic_booking_settings ADD COLUMN IF NOT EXISTS promptpay_qr_url TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE clinic_booking_settings ADD COLUMN IF NOT EXISTS receiver_account_name VARCHAR(255) NOT NULL DEFAULT ''`,
		`CREATE INDEX IF NOT EXISTS idx_slot_res_lookup ON slot_reservations(tenant_id, item_type, item_id, slot_date)`,
		`CREATE INDEX IF NOT EXISTS idx_slot_res_conv ON slot_reservations(conversation_id, status)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_slot_res_slip_ref ON slot_reservations(tenant_id, slip_trans_ref) WHERE slip_trans_ref <> ''`,
	}
	for _, s := range stmts {
		r.db.DB.Exec(s)
	}
}

func (r *Repository) GetSettings(tenantID string) (*Settings, error) {
	s := &Settings{TenantID: tenantID}
	var closed string
	err := r.db.DB.QueryRow(`
		SELECT open_time, close_time, closed_weekdays, slot_step_minutes, advance_days, hold_minutes,
			slip2go_secret, slip2go_base_url, receiver_account_type, receiver_account_number, payment_instructions, promptpay_qr_url, receiver_account_name, updated_at
		FROM clinic_booking_settings WHERE tenant_id = $1::uuid`, tenantID).Scan(
		&s.OpenTime, &s.CloseTime, &closed, &s.SlotStepMinutes, &s.AdvanceDays, &s.HoldMinutes,
		&s.Slip2GoSecret, &s.Slip2GoBaseURL, &s.ReceiverAccountType, &s.ReceiverAccountNumber, &s.PaymentInstructions, &s.PromptPayQRURL, &s.ReceiverAccountName, &s.UpdatedAt)
	if err == sql.ErrNoRows {
		return defaultSettings(tenantID), nil
	}
	if err != nil {
		return nil, err
	}
	s.ClosedWeekdays = parseWeekdays(closed)
	s.Slip2GoConfigured = s.Slip2GoSecret != ""
	return s, nil
}

func defaultSettings(tenantID string) *Settings {
	return &Settings{TenantID: tenantID, OpenTime: "09:00", CloseTime: "18:00", ClosedWeekdays: []int{}, AdvanceDays: 30, HoldMinutes: 30}
}

func (r *Repository) SaveSettings(s *Settings) error {
	closed := make([]string, 0, len(s.ClosedWeekdays))
	for _, d := range s.ClosedWeekdays {
		closed = append(closed, strconv.Itoa(d))
	}
	_, err := r.db.DB.Exec(`
		INSERT INTO clinic_booking_settings (tenant_id, open_time, close_time, closed_weekdays, slot_step_minutes, advance_days, hold_minutes,
			slip2go_secret, slip2go_base_url, receiver_account_type, receiver_account_number, payment_instructions, promptpay_qr_url, receiver_account_name, updated_at)
		VALUES ($1::uuid,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,NOW())
		ON CONFLICT (tenant_id) DO UPDATE SET open_time=$2, close_time=$3, closed_weekdays=$4, slot_step_minutes=$5, advance_days=$6, hold_minutes=$7,
			slip2go_secret=$8, slip2go_base_url=$9, receiver_account_type=$10, receiver_account_number=$11, payment_instructions=$12, promptpay_qr_url=$13, receiver_account_name=$14, updated_at=NOW()`,
		s.TenantID, s.OpenTime, s.CloseTime, strings.Join(closed, ","), s.SlotStepMinutes, s.AdvanceDays, s.HoldMinutes,
		s.Slip2GoSecret, s.Slip2GoBaseURL, s.ReceiverAccountType, s.ReceiverAccountNumber, s.PaymentInstructions, s.PromptPayQRURL, s.ReceiverAccountName)
	return err
}

func parseWeekdays(csv string) []int {
	out := []int{}
	for _, p := range strings.Split(csv, ",") {
		if n, err := strconv.Atoi(strings.TrimSpace(p)); err == nil && n >= 0 && n <= 6 {
			out = append(out, n)
		}
	}
	return out
}

// ListItems returns every active service and bundle with its booking config (defaults when unset).
func (r *Repository) ListItems(tenantID string) ([]*Item, error) {
	rows, err := r.db.DB.Query(`
		SELECT 'service', s.id::text, s.name, COALESCE(s.description,''), s.price, s.duration_minutes,
			COALESCE(c.slot_capacity, 1), COALESCE(c.deposit_amount, 0), COALESCE(c.duration_minutes, 0)
		FROM clinic_services s
		LEFT JOIN booking_item_config c ON c.tenant_id = s.tenant_id AND c.item_type='service' AND c.item_id = s.id
		WHERE s.tenant_id = $1::uuid AND s.is_active = TRUE
		UNION ALL
		SELECT 'bundle', b.id::text, b.name, COALESCE(b.description,''), b.selling_price, 0,
			COALESCE(c.slot_capacity, 1), COALESCE(c.deposit_amount, 0), COALESCE(c.duration_minutes, 0)
		FROM course_bundles b
		LEFT JOIN booking_item_config c ON c.tenant_id = b.tenant_id AND c.item_type='bundle' AND c.item_id = b.id
		WHERE b.tenant_id = $1::uuid AND b.is_active = TRUE
		ORDER BY 1, 3`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []*Item
	for rows.Next() {
		it := &Item{}
		var cfgDuration int
		if err := rows.Scan(&it.Type, &it.ID, &it.Name, &it.Description, &it.Price, &it.DurationMinutes,
			&it.SlotCapacity, &it.DepositAmount, &cfgDuration); err != nil {
			return nil, err
		}
		if cfgDuration > 0 {
			it.DurationMinutes = cfgDuration
		}
		if it.DurationMinutes <= 0 {
			it.DurationMinutes = 60
		}
		if it.SlotCapacity < 1 {
			it.SlotCapacity = 1
		}
		items = append(items, it)
	}
	return items, rows.Err()
}

func (r *Repository) GetItem(tenantID, itemType, itemID string) (*Item, error) {
	items, err := r.ListItems(tenantID)
	if err != nil {
		return nil, err
	}
	for _, it := range items {
		if it.Type == itemType && it.ID == itemID {
			return it, nil
		}
	}
	return nil, sql.ErrNoRows
}

func (r *Repository) SaveItemConfig(tenantID string, c *ItemConfig) error {
	_, err := r.db.DB.Exec(`
		INSERT INTO booking_item_config (tenant_id, item_type, item_id, slot_capacity, deposit_amount, duration_minutes)
		VALUES ($1::uuid,$2,$3::uuid,$4,$5,$6)
		ON CONFLICT (tenant_id, item_type, item_id) DO UPDATE SET slot_capacity=$4, deposit_amount=$5, duration_minutes=$6`,
		tenantID, c.ItemType, c.ItemID, c.SlotCapacity, c.DepositAmount, c.DurationMinutes)
	return err
}

// CountTaken returns reservations of the same item overlapping [start,end) that still occupy a seat.
func (r *Repository) CountTaken(q querier, tenantID, itemType, itemID string, start, end time.Time) (int, error) {
	var n int
	err := q.QueryRow(`
		SELECT COUNT(*) FROM slot_reservations
		WHERE tenant_id=$1::uuid AND item_type=$2 AND item_id=$3::uuid
		  AND start_time < $5 AND end_time > $4
		  AND (status IN ('confirmed','paid_conflict') OR (status='held' AND hold_expires_at > NOW()))`,
		tenantID, itemType, itemID, start, end).Scan(&n)
	return n, err
}

type querier interface {
	QueryRow(query string, args ...interface{}) *sql.Row
}

// TakenForDay returns every seat-occupying reservation of an item on a date, for slot-grid computation.
func (r *Repository) TakenForDay(tenantID, itemType, itemID, date string) ([]Reservation, error) {
	rows, err := r.db.DB.Query(`
		SELECT start_time, end_time FROM slot_reservations
		WHERE tenant_id=$1::uuid AND item_type=$2 AND item_id=$3::uuid AND slot_date=$4::date
		  AND (status IN ('confirmed','paid_conflict') OR (status='held' AND hold_expires_at > NOW()))`,
		tenantID, itemType, itemID, date)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Reservation
	for rows.Next() {
		var res Reservation
		if err := rows.Scan(&res.StartTime, &res.EndTime); err != nil {
			return nil, err
		}
		out = append(out, res)
	}
	return out, rows.Err()
}

// HoldTx atomically re-checks capacity (serialised per item+day) and inserts a held reservation.
// Returns ok=false when the slot filled up in the meantime.
func (r *Repository) HoldTx(res *Reservation, capacity int) (bool, error) {
	tx, err := r.db.DB.Begin()
	if err != nil {
		return false, err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`SELECT pg_advisory_xact_lock(hashtext($1))`, res.TenantID+res.ItemID+res.SlotDate); err != nil {
		return false, err
	}
	taken, err := r.CountTaken(tx, res.TenantID, res.ItemType, res.ItemID, res.StartTime, res.EndTime)
	if err != nil {
		return false, err
	}
	if taken >= capacity {
		return false, nil
	}
	res.ID = uuid.New().String()
	_, err = tx.Exec(`
		INSERT INTO slot_reservations (id, tenant_id, item_type, item_id, item_name, conversation_id, channel, customer_name, customer_phone,
			slot_date, start_time, end_time, status, deposit_amount, hold_expires_at)
		VALUES ($1::uuid,$2::uuid,$3,$4::uuid,$5,$6,$7,$8,$9,$10::date,$11,$12,$13,$14,$15)`,
		res.ID, res.TenantID, res.ItemType, res.ItemID, res.ItemName, res.ConversationID, res.Channel, res.CustomerName, res.CustomerPhone,
		res.SlotDate, res.StartTime, res.EndTime, res.Status, res.DepositAmount, res.HoldExpiresAt)
	if err != nil {
		return false, err
	}
	return true, tx.Commit()
}

const reservationCols = `id::text, tenant_id::text, item_type, item_id::text, item_name, conversation_id, channel, customer_name, customer_phone,
	slot_date::text, start_time, end_time, status, deposit_amount, deposit_paid, slip_trans_ref, slip_amount, slip_verified_at, hold_expires_at, appointment_id, created_at`

func scanReservation(sc interface{ Scan(...interface{}) error }) (*Reservation, error) {
	res := &Reservation{}
	err := sc.Scan(&res.ID, &res.TenantID, &res.ItemType, &res.ItemID, &res.ItemName, &res.ConversationID, &res.Channel, &res.CustomerName, &res.CustomerPhone,
		&res.SlotDate, &res.StartTime, &res.EndTime, &res.Status, &res.DepositAmount, &res.DepositPaid, &res.SlipTransRef, &res.SlipAmount,
		&res.SlipVerifiedAt, &res.HoldExpiresAt, &res.AppointmentID, &res.CreatedAt)
	return res, err
}

func (r *Repository) GetReservation(id string) (*Reservation, error) {
	return scanReservation(r.db.DB.QueryRow(`SELECT `+reservationCols+` FROM slot_reservations WHERE id=$1::uuid`, id))
}

// LatestHeldForConversation finds the reservation awaiting a slip (not yet confirmed) for a conversation.
func (r *Repository) LatestHeldForConversation(conversationID string) (*Reservation, error) {
	return scanReservation(r.db.DB.QueryRow(`SELECT `+reservationCols+` FROM slot_reservations
		WHERE conversation_id=$1 AND status IN ('held','expired') AND deposit_paid=FALSE
		ORDER BY created_at DESC LIMIT 1`, conversationID))
}

func (r *Repository) ListReservations(tenantID, from, to string) ([]*Reservation, error) {
	rows, err := r.db.DB.Query(`SELECT `+reservationCols+` FROM slot_reservations
		WHERE tenant_id=$1::uuid AND slot_date BETWEEN $2::date AND $3::date ORDER BY start_time`, tenantID, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Reservation
	for rows.Next() {
		res, err := scanReservation(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, res)
	}
	return out, rows.Err()
}

func (r *Repository) SetStatus(id, status string) error {
	_, err := r.db.DB.Exec(`UPDATE slot_reservations SET status=$2 WHERE id=$1::uuid`, id, status)
	return err
}

// MarkPaid records a verified slip. The unique slip index rejects a transRef reused by another reservation.
func (r *Repository) MarkPaid(id, status, transRef string, amount float64, appointmentID string) error {
	_, err := r.db.DB.Exec(`
		UPDATE slot_reservations SET status=$2, deposit_paid=TRUE, slip_trans_ref=$3, slip_amount=$4, slip_verified_at=NOW(),
			hold_expires_at=NULL, appointment_id=$5 WHERE id=$1::uuid`, id, status, transRef, amount, appointmentID)
	return err
}

func (r *Repository) IsUniqueViolation(err error) bool {
	if pe, ok := err.(*pq.Error); ok {
		return pe.Code == "23505"
	}
	return false
}

// DefaultBankAccount returns a printable line for the tenant's default active bank account.
func (r *Repository) DefaultBankAccount(tenantID string) string {
	var bank, no, name string
	err := r.db.DB.QueryRow(`SELECT COALESCE(bank_name,''), COALESCE(account_number,''), COALESCE(name,'')
		FROM bank_accounts WHERE tenant_id=$1::uuid AND is_active=TRUE ORDER BY is_default DESC, created_at LIMIT 1`, tenantID).Scan(&bank, &no, &name)
	if err != nil || no == "" {
		return ""
	}
	return strings.TrimSpace(bank + " " + no + " " + name)
}
