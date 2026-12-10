package main

import (
	"fmt"
	"os"

	"github.com/zitcoin-network/zitcoin/x/zitcoin/chain"
)

const (
	AppName    = "ZITCOIN"
	AppVersion = "0.1.0"
	DataPath   = "data/zitcoin.json"
)

func main() {
	fmt.Println("================================")
	fmt.Println("       ZITCOIN NETWORK")
	fmt.Println("================================")
	fmt.Println("Name    :", AppName)
	fmt.Println("Version :", AppVersion)
	fmt.Println("Status  : Initializing...")
	fmt.Println("================================")

	var (
		bc  *chain.Blockchain
		err error
	)

	if _, statErr := os.Stat(DataPath); statErr == nil {
		bc, err = chain.LoadBlockchain(DataPath)
		if err != nil {
			fmt.Println("Gagal memuat blockchain:", err)
			os.Exit(1)
		}
		fmt.Println("Blockchain berhasil dimuat.")
	} else if os.IsNotExist(statErr) {
		bc, err = chain.NewBlockchain()
		if err != nil {
			fmt.Println("Gagal membuat blockchain:", err)
			os.Exit(1)
		}
		fmt.Println("Genesis block berhasil dibuat.")
	} else {
		fmt.Println("Gagal memeriksa file blockchain:", statErr)
		os.Exit(1)
	}

	if err := chain.SaveBlockchain(bc, DataPath); err != nil {
		fmt.Println("Gagal menyimpan blockchain:", err)
		os.Exit(1)
	}

	fmt.Println("Jumlah block :", len(bc.Blocks))
	fmt.Println("Blockchain tersimpan.")
	fmt.Println("ZITCOIN node program started.")
}
