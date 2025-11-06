package domain

import "context"

// Repository defines the methods required for domain account data access
type Repository interface {
	BeginTx(ctx context.Context) (Transaction, error)
	OneAccountByID(ctx context.Context, id int64) (*Account, error)
	// ... other methods ...

	// UpdateFieldsWithTx updates specified fields of an account within a transaction
	UpdateFieldsWithTx(tx Transaction, id int64, records map[string]interface{}) error
}
