package types

import "errors"

// Validate checks whether a transaction is valid.
func (tx Transaction) Validate() error {
	if tx.ID == "" {
		return errors.New("transaction ID is required")
	}

	if tx.From == "" {
		return errors.New("sender address is required")
	}

	if tx.To == "" {
		return errors.New("receiver address is required")
	}

	if tx.Amount == 0 {
		return errors.New("amount must be greater than zero")
	}

	return nil
}
