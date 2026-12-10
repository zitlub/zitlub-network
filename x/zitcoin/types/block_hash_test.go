package types

import (
	"testing"
	"time"
)

func TestBlockCalculateHash(t *testing.T) {
	block := Block{
		Height:       1,
		PreviousHash: "GENESIS",
		Timestamp:    time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC),
		Transactions: []Transaction{},
	}

	hash1, err := block.CalculateHash()
	if err != nil {
		t.Fatalf("failed to calculate hash: %v", err)
	}

	hash2, err := block.CalculateHash()
	if err != nil {
		t.Fatalf("failed to calculate hash: %v", err)
	}

	if hash1 == "" {
		t.Fatal("block hash should not be empty")
	}

	if hash1 != hash2 {
		t.Fatal("same block should produce the same hash")
	}
}
