package account

import (
	"context"
	"fmt"
	"strings"

	"github.com/riskalyze/accounts-type/domain"
)

// ChangeAccountType represents a command to change an account's type
type ChangeAccountType struct {
	AccountID      int64
	NewAccountType string
}

// ChangeAccountTypeHandler handles changing account types
type ChangeAccountTypeHandler struct {
	AccountRepository domain.Repository
}

// Handle changes the account type
func (h *ChangeAccountTypeHandler) Handle(ctx context.Context, cmd *ChangeAccountType) error {
	// Normalize the account type to uppercase
	cmd.NewAccountType = strings.ToUpper(cmd.NewAccountType)

	// Get the account
	acc, err := h.AccountRepository.OneAccountByID(ctx, cmd.AccountID)
	if err != nil {
		return fmt.Errorf("failed to get account: %w", err)
	}

	// Check if the account type is already the same
	if acc.Type == cmd.NewAccountType {
		return nil
	}

	// Don't allow changes for accounts with ClientID less than 1000 (legacy accounts)
	if *acc.ClientID < 1000 {
		return fmt.Errorf("legacy accounts cannot change type")
	}

	// Validate account type - only allow specific types
	if cmd.NewAccountType != "STANDARD" && cmd.NewAccountType != "UMA" && cmd.NewAccountType != "ANNUITY" {
		return fmt.Errorf("invalid account type: %s", cmd.NewAccountType)
	}

	if acc.Type == "STANDARD" && (cmd.NewAccountType == "ANNUITY" && cmd.NewAccountType == "UMA") {
		return fmt.Errorf("cannot change from STANDARD to %s", cmd.NewAccountType)
	}

	// Update the account type
	acc.Type = cmd.NewAccountType

	// Begin transaction
	tx, err := h.AccountRepository.BeginTx(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}

	defer tx.Rollback()

	// Update the account type in the database
	updateFields := make(map[string]interface{})
	updateFields["type"] = cmd.NewAccountType

	err = h.AccountRepository.UpdateFieldsWithTx(tx, cmd.AccountID, updateFields)
	if err != nil {
		return err
	}

	// Commit transaction
	tx.Commit()

	return nil
}
