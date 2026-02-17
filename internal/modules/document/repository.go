package document

import (
	"encoding/json"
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

func (r *Repository) Create(doc *Document) error {
	doc.ID = uuid.New().String()
	doc.CreatedAt = time.Now()
	doc.UpdatedAt = time.Now()

	itemsJSON, err := json.Marshal(doc.Items)
	if err != nil {
		return fmt.Errorf("failed to marshal items: %w", err)
	}

	query := `
		INSERT INTO documents (id, tenant_id, document_type, document_number, customer_name, customer_address,
			customer_phone, customer_email, items, subtotal, vat_rate, vat_amount, total, notes, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)
	`

	_, err = r.db.DB.Exec(query,
		doc.ID, doc.TenantID, doc.DocumentType, doc.DocumentNumber, doc.CustomerName, doc.CustomerAddress,
		doc.CustomerPhone, doc.CustomerEmail, string(itemsJSON), doc.Subtotal, doc.VatRate, doc.VatAmount,
		doc.Total, doc.Notes, doc.Status, doc.CreatedAt, doc.UpdatedAt,
	)
	return err
}

func (r *Repository) GetByID(id string) (*Document, error) {
	query := `
		SELECT id, tenant_id, document_type, document_number, COALESCE(customer_name, ''), COALESCE(customer_address, ''),
			COALESCE(customer_phone, ''), COALESCE(customer_email, ''), COALESCE(items, '[]'), subtotal, vat_rate, vat_amount,
			total, COALESCE(notes, ''), COALESCE(status, 'draft'), created_at, updated_at
		FROM documents
		WHERE id = $1
	`

	doc := &Document{}
	var itemsJSON string
	err := r.db.DB.QueryRow(query, id).Scan(
		&doc.ID, &doc.TenantID, &doc.DocumentType, &doc.DocumentNumber, &doc.CustomerName, &doc.CustomerAddress,
		&doc.CustomerPhone, &doc.CustomerEmail, &itemsJSON, &doc.Subtotal, &doc.VatRate, &doc.VatAmount,
		&doc.Total, &doc.Notes, &doc.Status, &doc.CreatedAt, &doc.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal([]byte(itemsJSON), &doc.Items); err != nil {
		doc.Items = []DocumentItem{}
	}

	return doc, nil
}

func (r *Repository) List(tenantID string) ([]*Document, error) {
	query := `
		SELECT id, tenant_id, document_type, document_number, COALESCE(customer_name, ''), COALESCE(customer_address, ''),
			COALESCE(customer_phone, ''), COALESCE(customer_email, ''), COALESCE(items, '[]'), subtotal, vat_rate, vat_amount,
			total, COALESCE(notes, ''), COALESCE(status, 'draft'), created_at, updated_at
		FROM documents
		WHERE tenant_id = $1
		ORDER BY created_at DESC
	`

	rows, err := r.db.DB.Query(query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var documents []*Document
	for rows.Next() {
		doc := &Document{}
		var itemsJSON string
		if err := rows.Scan(
			&doc.ID, &doc.TenantID, &doc.DocumentType, &doc.DocumentNumber, &doc.CustomerName, &doc.CustomerAddress,
			&doc.CustomerPhone, &doc.CustomerEmail, &itemsJSON, &doc.Subtotal, &doc.VatRate, &doc.VatAmount,
			&doc.Total, &doc.Notes, &doc.Status, &doc.CreatedAt, &doc.UpdatedAt,
		); err != nil {
			return nil, err
		}

		if err := json.Unmarshal([]byte(itemsJSON), &doc.Items); err != nil {
			doc.Items = []DocumentItem{}
		}

		documents = append(documents, doc)
	}
	return documents, nil
}

func (r *Repository) UpdateStatus(id string, status string) error {
	query := `UPDATE documents SET status = $1, updated_at = $2 WHERE id = $3`
	_, err := r.db.DB.Exec(query, status, time.Now(), id)
	return err
}

func (r *Repository) CountByTypeAndDate(tenantID string, docType DocumentType, datePrefix string) (int, error) {
	query := `
		SELECT COUNT(*) FROM documents
		WHERE tenant_id = $1 AND document_type = $2 AND document_number LIKE $3
	`
	var count int
	err := r.db.DB.QueryRow(query, tenantID, docType, datePrefix+"%").Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (r *Repository) Delete(id string) error {
	query := `DELETE FROM documents WHERE id = $1`
	_, err := r.db.DB.Exec(query, id)
	return err
}
