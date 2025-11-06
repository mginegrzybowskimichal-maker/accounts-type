package domain

// Account represents a domain user account,
type Account struct {
	ID       int64
	ClientID *int64
	// ... other fields ...
	Type string
}
