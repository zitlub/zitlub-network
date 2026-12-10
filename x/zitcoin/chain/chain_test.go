package chain

import (
	"testing"
	"time"

	"github.com/zitcoin-network/zitcoin/x/zitcoin/types"
)

func TestNewBlockchain(t *testing.T) {
	bc, err := NewBlockchain()
	if err != nil {
		t.Fatalf("gagal membuat blockchain: %v", err)
	}

	if len(bc.Blocks) != 1 {
		t.Fatalf("seharusnya ada 1 genesis block")
	}

	if bc.Blocks[0].Height != 0 {
		t.Fatal("height genesis block harus 0")
	}

	if err := bc.ValidateChain(); err != nil {
		t.Fatalf("genesis block tidak valid: %v", err)
	}
}

func TestAddBlock(t *testing.T) {
	bc, err := NewBlockchain()
	if err != nil {
		t.Fatal(err)
	}

	tx := types.Transaction{
		ID:        "TX001",
		From:      "ALICE",
		To:        "BOB",
		Amount:    100,
		Timestamp: time.Now().UTC(),
	}

	if err := bc.AddBlock([]types.Transaction{tx}); err != nil {
		t.Fatalf("gagal menambahkan block: %v", err)
	}

	if len(bc.Blocks) != 2 {
		t.Fatal("seharusnya ada 2 block")
	}

	if err := bc.ValidateChain(); err != nil {
		t.Fatalf("blockchain tidak valid: %v", err)
	}
}

func TestAddBlockRejectsInvalidTransaction(t *testing.T) {
	bc, err := NewBlockchain()
	if err != nil {
		t.Fatal(err)
	}

	tx := types.Transaction{
		ID:     "TX002",
		From:   "ALICE",
		To:     "BOB",
		Amount: 0,
	}

	err = bc.AddBlock([]types.Transaction{tx})
	if err == nil {
		t.Fatal("transaksi tidak valid seharusnya ditolak")
	}

	if len(bc.Blocks) != 1 {
		t.Fatal("block tidak valid tidak boleh ditambahkan")
	}
}

func TestValidateChainRejectsTampering(t *testing.T) {
	bc, err := NewBlockchain()
	if err != nil {
		t.Fatal(err)
	}

	bc.Blocks[0].PreviousHash = "HASH_PALSU"

	if err := bc.ValidateChain(); err == nil {
		t.Fatal("blockchain yang diubah seharusnya ditolak")
	}
}
