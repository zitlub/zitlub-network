package chain

import (
	"errors"
	"time"

	"github.com/zitcoin-network/zitcoin/x/zitcoin/types"
)

type Blockchain struct {
	Blocks []types.Block
}

func NewBlockchain() (*Blockchain, error) {
	genesis := types.Block{
		Height:       0,
		PreviousHash: "GENESIS",
		Timestamp:    time.Now().UTC(),
		Transactions: []types.Transaction{},
	}

	hash, err := genesis.CalculateHash()
	if err != nil {
		return nil, err
	}

	genesis.Hash = hash

	return &Blockchain{
		Blocks: []types.Block{genesis},
	}, nil
}

func (bc *Blockchain) AddBlock(transactions []types.Transaction) error {
	if len(bc.Blocks) == 0 {
		return errors.New("blockchain belum memiliki genesis block")
	}

	for _, tx := range transactions {
		if err := tx.Validate(); err != nil {
			return err
		}
	}

	lastBlock := bc.Blocks[len(bc.Blocks)-1]

	newBlock := types.Block{
		Height:       lastBlock.Height + 1,
		PreviousHash: lastBlock.Hash,
		Timestamp:    time.Now().UTC(),
		Transactions: append([]types.Transaction{}, transactions...),
	}

	hash, err := newBlock.CalculateHash()
	if err != nil {
		return err
	}

	newBlock.Hash = hash
	bc.Blocks = append(bc.Blocks, newBlock)

	return nil
}

func (bc *Blockchain) ValidateChain() error {
	if len(bc.Blocks) == 0 {
		return errors.New("blockchain kosong")
	}

	for i, block := range bc.Blocks {
		for _, tx := range block.Transactions {
			if err := tx.Validate(); err != nil {
				return errors.New("transaksi dalam block tidak valid: " + err.Error())
			}
		}

		hash, err := block.CalculateHash()
		if err != nil {
			return err
		}

		if hash != block.Hash {
			return errors.New("hash blok tidak valid")
		}

		if i == 0 {
			if block.Height != 0 || block.PreviousHash != "GENESIS" {
				return errors.New("genesis block tidak valid")
			}
			continue
		}

		previousBlock := bc.Blocks[i-1]

		if block.Height != previousBlock.Height+1 {
			return errors.New("urutan tinggi blok tidak valid")
		}

		if block.PreviousHash != previousBlock.Hash {
			return errors.New("hubungan antarblok tidak valid")
		}
	}

	return nil
}
