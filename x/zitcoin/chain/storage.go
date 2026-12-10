package chain

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// SaveBlockchain menyimpan blockchain ke file JSON.
func SaveBlockchain(bc *Blockchain, path string) error {
	if bc == nil {
		return fmt.Errorf("blockchain tidak boleh nil")
	}

	if err := bc.ValidateChain(); err != nil {
		return fmt.Errorf("blockchain tidak valid: %w", err)
	}

	if path == "" {
		return fmt.Errorf("lokasi penyimpanan tidak boleh kosong")
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("gagal membuat folder: %w", err)
	}

	data, err := json.MarshalIndent(bc, "", "  ")
	if err != nil {
		return fmt.Errorf("gagal mengubah blockchain ke JSON: %w", err)
	}

	if err := os.WriteFile(path, data, 0600); err != nil {
		return fmt.Errorf("gagal menyimpan blockchain: %w", err)
	}

	return nil
}

// LoadBlockchain membaca blockchain dari file JSON.
func LoadBlockchain(path string) (*Blockchain, error) {
	if path == "" {
		return nil, fmt.Errorf("lokasi penyimpanan tidak boleh kosong")
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("gagal membaca blockchain: %w", err)
	}

	var bc Blockchain
	if err := json.Unmarshal(data, &bc); err != nil {
		return nil, fmt.Errorf("gagal membaca format blockchain: %w", err)
	}

	if err := bc.ValidateChain(); err != nil {
		return nil, fmt.Errorf("blockchain tidak valid: %w", err)
	}

	return &bc, nil
}
