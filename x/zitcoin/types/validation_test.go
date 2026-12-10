package types

import "testing"

func TestTransactionValidate(t *testing.T) {
	tx := Transaction{
		ID:     "TX001",
		From:   "zit1sender",
		To:     "zit1receiver",
		Amount: 100,
	}

	if err := tx.Validate(); err != nil {
		t.Fatalf("valid transaction rejected: %v", err)
	}
}

func TestTransactionRejectsZeroAmount(t *testing.T) {
	tx := Transaction{
		ID:     "TX002",
		From:   "zit1sender",
		To:     "zit1receiver",
		Amount: 0,
	}

	if err := tx.Validate(); err == nil {
		t.Fatal("transaction with zero amount should be rejected")
	}
}
