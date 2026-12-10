package types

import "time"

// Block represents a block in the ZITCOIN blockchain.
type Block struct {
	Height       uint64        `json:"height"`
	PreviousHash string        `json:"previous_hash"`
	Hash         string        `json:"hash"`
	Timestamp    time.Time     `json:"timestamp"`
	Transactions []Transaction `json:"transactions"`
}
