package chain

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSaveAndLoadBlockchain(t *testing.T) {
	bc, err := NewBlockchain()
	if err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(t.TempDir(), "zitcoin.json")

	if err := SaveBlockchain(bc, path); err != nil {
		t.Fatalf("gagal menyimpan blockchain: %v", err)
	}

	loaded, err := LoadBlockchain(path)
	if err != nil {
		t.Fatalf("gagal memuat blockchain: %v", err)
	}

	if len(loaded.Blocks) != len(bc.Blocks) {
		t.Fatal("jumlah block tidak sama")
	}

	if err := loaded.ValidateChain(); err != nil {
		t.Fatalf("blockchain hasil pemuatan tidak valid: %v", err)
	}
}

func TestLoadBlockchainRejectsMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tidak-ada.json")

	_, err := LoadBlockchain(path)
	if err == nil {
		t.Fatal("file yang tidak ada seharusnya menghasilkan error")
	}
}

func TestLoadBlockchainRejectsInvalidJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "rusak.json")

	if err := os.WriteFile(path, []byte("{json-rusak"), 0600); err != nil {
		t.Fatal(err)
	}

	_, err := LoadBlockchain(path)
	if err == nil {
		t.Fatal("JSON rusak seharusnya ditolak")
	}
}
