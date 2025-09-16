package domain

import "context"

// Repository defines the methods required for domain account data access
type Repository interface {
	BeginTx(ctx context.Context) (Transaction, error)
	OneAccountByID(ctx context.Context, id int64) (*Account, error)
	// ... other methods ...
}
