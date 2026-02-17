package booking

import (
	"database/sql"
	"time"

	"github.com/ronnakrit/chat-api/internal/storage"
)

type Repository struct {
	db *storage.Postgres
}

func NewRepository(db *storage.Postgres) *Repository {
	return &Repository{db: db}
}

// ---- Google Calendar Token ----

func (r *Repository) GetToken(tenantID string) (*GoogleCalendarToken, error) {
	var t GoogleCalendarToken
	err := r.db.DB.QueryRow(
		`SELECT id, tenant_id, google_email, access_token, refresh_token, token_expiry, created_at, updated_at
		 FROM google_calendar_tokens WHERE tenant_id = $1`, tenantID,
	).Scan(&t.ID, &t.TenantID, &t.GoogleEmail, &t.AccessToken, &t.RefreshToken, &t.TokenExpiry, &t.CreatedAt, &t.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *Repository) SaveToken(t *GoogleCalendarToken) error {
	_, err := r.db.DB.Exec(
		`INSERT INTO google_calendar_tokens (tenant_id, google_email, access_token, refresh_token, token_expiry, updated_at)
		 VALUES ($1, $2, $3, $4, $5, NOW())
		 ON CONFLICT (tenant_id) DO UPDATE SET
		   google_email = EXCLUDED.google_email,
		   access_token = EXCLUDED.access_token,
		   refresh_token = EXCLUDED.refresh_token,
		   token_expiry = EXCLUDED.token_expiry,
		   updated_at = NOW()`,
		t.TenantID, t.GoogleEmail, t.AccessToken, t.RefreshToken, t.TokenExpiry,
	)
	return err
}

func (r *Repository) UpdateAccessToken(tenantID, accessToken string, expiry time.Time) error {
	_, err := r.db.DB.Exec(
		`UPDATE google_calendar_tokens SET access_token = $1, token_expiry = $2, updated_at = NOW() WHERE tenant_id = $3`,
		accessToken, expiry, tenantID,
	)
	return err
}

func (r *Repository) DeleteToken(tenantID string) error {
	_, err := r.db.DB.Exec(`DELETE FROM google_calendar_tokens WHERE tenant_id = $1`, tenantID)
	return err
}

// ---- Bookings ----

func (r *Repository) ListBookings(tenantID string, startTime, endTime time.Time) ([]Booking, error) {
	rows, err := r.db.DB.Query(
		`SELECT id, tenant_id, COALESCE(conversation_id::text, ''), COALESCE(google_event_id, ''),
		        title, description, customer_name, customer_phone,
		        start_time, end_time, channel_type, channel_name, status, created_at, updated_at
		 FROM bookings
		 WHERE tenant_id = $1 AND start_time >= $2 AND start_time <= $3
		 ORDER BY start_time ASC`, tenantID, startTime, endTime,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bookings []Booking
	for rows.Next() {
		var b Booking
		if err := rows.Scan(&b.ID, &b.TenantID, &b.ConversationID, &b.GoogleEventID,
			&b.Title, &b.Description, &b.CustomerName, &b.CustomerPhone,
			&b.StartTime, &b.EndTime, &b.ChannelType, &b.ChannelName, &b.Status, &b.CreatedAt, &b.UpdatedAt); err != nil {
			return nil, err
		}
		bookings = append(bookings, b)
	}
	return bookings, nil
}

func (r *Repository) GetBooking(tenantID, id string) (*Booking, error) {
	var b Booking
	err := r.db.DB.QueryRow(
		`SELECT id, tenant_id, COALESCE(conversation_id::text, ''), COALESCE(google_event_id, ''),
		        title, description, customer_name, customer_phone,
		        start_time, end_time, channel_type, channel_name, status, created_at, updated_at
		 FROM bookings WHERE tenant_id = $1 AND id = $2`, tenantID, id,
	).Scan(&b.ID, &b.TenantID, &b.ConversationID, &b.GoogleEventID,
		&b.Title, &b.Description, &b.CustomerName, &b.CustomerPhone,
		&b.StartTime, &b.EndTime, &b.ChannelType, &b.ChannelName, &b.Status, &b.CreatedAt, &b.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *Repository) CreateBooking(b *Booking) error {
	var convID interface{} = nil
	if b.ConversationID != "" {
		convID = b.ConversationID
	}
	return r.db.DB.QueryRow(
		`INSERT INTO bookings (tenant_id, conversation_id, google_event_id, title, description,
		  customer_name, customer_phone, start_time, end_time, channel_type, channel_name, status)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		 RETURNING id, created_at, updated_at`,
		b.TenantID, convID, b.GoogleEventID, b.Title, b.Description,
		b.CustomerName, b.CustomerPhone, b.StartTime, b.EndTime, b.ChannelType, b.ChannelName, b.Status,
	).Scan(&b.ID, &b.CreatedAt, &b.UpdatedAt)
}

func (r *Repository) UpdateBookingGoogleEventID(id, googleEventID string) error {
	_, err := r.db.DB.Exec(
		`UPDATE bookings SET google_event_id = $1, updated_at = NOW() WHERE id = $2`,
		googleEventID, id,
	)
	return err
}

func (r *Repository) CancelBooking(tenantID, id string) error {
	_, err := r.db.DB.Exec(
		`UPDATE bookings SET status = 'cancelled', updated_at = NOW() WHERE tenant_id = $1 AND id = $2`,
		tenantID, id,
	)
	return err
}
