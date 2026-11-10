package main

import (
	"fmt"
	"os"

	"github.com/coins-docs/coins-go-api/example"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run cmd/example/main.go <example-name>")
		fmt.Println()
		fmt.Println("Available examples:")
		fmt.Println("  wallet   - Wallet API examples")
		fmt.Println("  spot     - Spot Trading API examples")
		fmt.Println("  convert  - Convert API examples")
		fmt.Println("  fiat     - Fiat API examples")
		fmt.Println("  p2p      - P2P Transfer API examples")
		fmt.Println("  payment  - Invoice Payment API examples")
		return
	}

	switch os.Args[1] {
	case "wallet":
		example.WalletExample()
	case "spot":
		example.SpotTradingExample()
	case "convert":
		example.ConvertExample()
	case "fiat":
		example.FiatExample()
	case "p2p":
		example.P2pTransferExample()
	case "payment":
		example.InvoicePaymentExample()
	default:
		fmt.Printf("Unknown example: %s\n", os.Args[1])
		fmt.Println("Available: wallet, spot, convert, fiat, p2p, payment")
	}
}
