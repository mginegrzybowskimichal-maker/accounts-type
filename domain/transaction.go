package domain

// Transaction is an interface representing basic domain transaction operations: commit & rollback
type Transaction interface {
	Commit() error
	Rollback() error
}
