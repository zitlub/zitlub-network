package main

import (
	"fmt"
	"os"
)

const (
	AppName    = "ZITCOIN"
	AppVersion = "0.1.0"
)

func main() {
	fmt.Println("================================")
	fmt.Println("       ZITCOIN NETWORK")
	fmt.Println("================================")
	fmt.Println("Name    :", AppName)
	fmt.Println("Version :", AppVersion)
	fmt.Println("Status  : Initializing...")
	fmt.Println("================================")

	fmt.Println("ZITCOIN node program started.")

	os.Exit(0)
}
