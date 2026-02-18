package spareview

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

func (r *Repository) Create(rev *SpaReview) error {
	rev.ID = uuid.New().String()
	rev.CreatedAt = time.Now()

	query := `
		INSERT INTO spa_reviews (id, tenant_id, booking_id, therapist_id, conversation_id, customer_name, rating, comment, created_at)
		VALUES ($1::uuid, $2::uuid,
			CASE WHEN $3='' THEN NULL ELSE $3::uuid END,
			CASE WHEN $4='' THEN NULL ELSE $4::uuid END,
			CASE WHEN $5='' THEN NULL ELSE $5::uuid END,
			$6, $7, $8, $9)
	`
	_, err := r.db.DB.Exec(query,
		rev.ID, rev.TenantID, rev.BookingID, rev.TherapistID, rev.ConversationID,
		rev.CustomerName, rev.Rating, rev.Comment, rev.CreatedAt,
	)
	return err
}

func (r *Repository) List(tenantID string) ([]*SpaReview, error) {
	query := `
		SELECT rv.id, rv.tenant_id, COALESCE(rv.booking_id::text,''), COALESCE(rv.therapist_id::text,''),
			COALESCE(rv.conversation_id::text,''), COALESCE(rv.customer_name,''), rv.rating, COALESCE(rv.comment,''),
			COALESCE(t.name,''),
			rv.created_at
		FROM spa_reviews rv
		LEFT JOIN therapists t ON rv.therapist_id = t.id
		WHERE rv.tenant_id=$1 ORDER BY rv.created_at DESC
	`
	rows, err := r.db.DB.Query(query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reviews []*SpaReview
	for rows.Next() {
		rv := &SpaReview{}
		if err := rows.Scan(
			&rv.ID, &rv.TenantID, &rv.BookingID, &rv.TherapistID,
			&rv.ConversationID, &rv.CustomerName, &rv.Rating, &rv.Comment,
			&rv.TherapistName,
			&rv.CreatedAt,
		); err != nil {
			return nil, err
		}
		reviews = append(reviews, rv)
	}
	return reviews, nil
}

func (r *Repository) GetAverageRating(tenantID string) (float64, int, error) {
	var avg float64
	var count int
	err := r.db.DB.QueryRow(`SELECT COALESCE(AVG(rating),0), COUNT(*) FROM spa_reviews WHERE tenant_id=$1`, tenantID).Scan(&avg, &count)
	return avg, count, err
}

func (r *Repository) GetTherapistRating(therapistID string) (float64, int, error) {
	var avg float64
	var count int
	err := r.db.DB.QueryRow(`SELECT COALESCE(AVG(rating),0), COUNT(*) FROM spa_reviews WHERE therapist_id=$1::uuid`, therapistID).Scan(&avg, &count)
	return avg, count, err
}
