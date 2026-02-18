package bankaccount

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

func (r *Repository) Create(ba *BankAccount) error {
	ba.ID = uuid.New().String()
	ba.CreatedAt = time.Now()
	ba.UpdatedAt = time.Now()
	if ba.AccountType == "" {
		ba.AccountType = "savings"
	}

	query := `
		INSERT INTO bank_accounts (id, tenant_id, name, bank_name, account_number, account_type, balance, is_default, is_active, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`
	_, err := r.db.DB.Exec(query,
		ba.ID, ba.TenantID, ba.Name, ba.BankName, ba.AccountNumber, ba.AccountType,
		ba.Balance, ba.IsDefault, ba.IsActive, ba.CreatedAt, ba.UpdatedAt,
	)
	return err
}

func (r *Repository) GetByID(tenantID, id string) (*BankAccount, error) {
	query := `
		SELECT id, tenant_id, name, COALESCE(bank_name,''), COALESCE(account_number,''),
			COALESCE(account_type,'savings'), balance, is_default, is_active, created_at, updated_at
		FROM bank_accounts WHERE id=$1 AND tenant_id=$2
	`
	ba := &BankAccount{}
	err := r.db.DB.QueryRow(query, id, tenantID).Scan(
		&ba.ID, &ba.TenantID, &ba.Name, &ba.BankName, &ba.AccountNumber,
		&ba.AccountType, &ba.Balance, &ba.IsDefault, &ba.IsActive, &ba.CreatedAt, &ba.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return ba, nil
}

func (r *Repository) List(tenantID string) ([]*BankAccount, error) {
	query := `
		SELECT id, tenant_id, name, COALESCE(bank_name,''), COALESCE(account_number,''),
			COALESCE(account_type,'savings'), balance, is_default, is_active, created_at, updated_at
		FROM bank_accounts WHERE tenant_id=$1 ORDER BY is_default DESC, name ASC
	`
	rows, err := r.db.DB.Query(query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []*BankAccount
	for rows.Next() {
		ba := &BankAccount{}
		if err := rows.Scan(
			&ba.ID, &ba.TenantID, &ba.Name, &ba.BankName, &ba.AccountNumber,
			&ba.AccountType, &ba.Balance, &ba.IsDefault, &ba.IsActive, &ba.CreatedAt, &ba.UpdatedAt,
		); err != nil {
			return nil, err
		}
		accounts = append(accounts, ba)
	}
	return accounts, nil
}

func (r *Repository) Update(ba *BankAccount) error {
	ba.UpdatedAt = time.Now()
	query := `
		UPDATE bank_accounts SET name=$1, bank_name=$2, account_number=$3, account_type=$4,
			balance=$5, is_default=$6, is_active=$7, updated_at=$8
		WHERE id=$9 AND tenant_id=$10
	`
	_, err := r.db.DB.Exec(query,
		ba.Name, ba.BankName, ba.AccountNumber, ba.AccountType,
		ba.Balance, ba.IsDefault, ba.IsActive, ba.UpdatedAt,
		ba.ID, ba.TenantID,
	)
	return err
}

func (r *Repository) Delete(tenantID, id string) error {
	query := `DELETE FROM bank_accounts WHERE id=$1 AND tenant_id=$2`
	_, err := r.db.DB.Exec(query, id, tenantID)
	return err
}

func (r *Repository) AdjustBalance(tenantID, id string, delta float64) error {
	query := `UPDATE bank_accounts SET balance = balance + $1, updated_at=$2 WHERE id=$3 AND tenant_id=$4`
	_, err := r.db.DB.Exec(query, delta, time.Now(), id, tenantID)
	return err
}
