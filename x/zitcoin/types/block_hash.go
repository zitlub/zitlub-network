package types

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
)

// CalculateHash generates the SHA-256 hash of a block.
func (b Block) CalculateHash() (string, error) {
	data, err := json.Marshal(struct {
		Height       uint64        `json:"height"`
		PreviousHash string        `json:"previous_hash"`
		Timestamp    string        `json:"timestamp"`
		Transactions []Transaction `json:"transactions"`
	}{
		Height:       b.Height,
		PreviousHash: b.PreviousHash,
		Timestamp:    b.Timestamp.UTC().Format("2006-01-02T15:04:05.999999999Z"),
		Transactions: b.Transactions,
	})
	if err != nil {
		return "", err
	}

	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:]), nil
}
