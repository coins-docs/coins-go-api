package example

import (
	"fmt"
	"log"
	"time"

	"github.com/coins-docs/coins-go-api/client"
	"github.com/coins-docs/coins-go-api/config"
	"github.com/coins-docs/coins-go-api/model"
)

func P2pTransferExample() {
	cfg, err := config.NewConfigBuilder().
		APIKey("your-api-key").
		SecretKey("your-secret-key").
		Build()
	if err != nil {
		log.Fatalf("Failed to build config: %v", err)
	}

	apiClient := client.NewCoinsApiClient(cfg)
	p2pClient := apiClient.P2pTransfer()

	// Example 1: Get crypto accounts
	log.Println("=== Getting Crypto Accounts ===")
	phpCurrency := "ETH"
	accounts, err := p2pClient.GetCryptoAccounts(&phpCurrency)
	if err != nil {
		log.Printf("API Error: %v", err)
		return
	}
	log.Printf("Crypto accounts: %+v", accounts)

	// Example 2: Execute P2P transfer
	log.Println("=== Executing P2P Transfer ===")
	transfer, err := p2pClient.ExecuteTransfer(&model.TransferApiRequest{
		Account:          "USDT",
		TargetAddress:    "xxx",
		Amount:           "10",
		ClientTransferId: fmt.Sprintf("my-transfer-%d", time.Now().UnixMilli()),
		Message:          "Test transfer",
	})
	if err != nil {
		log.Printf("API Error: %v", err)
	} else {
		log.Printf("P2P transfer result: %+v", transfer)
	}

	// Example 3: Query transfer history
	log.Println("=== Querying Transfer History ===")
	page := 1
	perPage := 10
	transferHistory, err := p2pClient.QueryTransfers(
		nil,      // clientTransferId
		&page,    // page
		&perPage, // perPage
		nil,      // toAddress
		nil,      // fromAddress
		nil,      // recvWindow
	)
	if err != nil {
		log.Printf("API Error: %v", err)
	} else {
		log.Printf("Transfer history: %+v", transferHistory)
	}

	// Example 4: Query specific transfer by ID
	if transferHistory != nil && len(transferHistory.Transfers) > 0 {
		log.Println("=== Querying Specific Transfer ===")
		clientTransferId := transferHistory.Transfers[0].ClientTransferId
		specificPage := 1
		specificPerPage := 1
		specificTransfer, err := p2pClient.QueryTransfers(
			&clientTransferId, // clientTransferId
			&specificPage,     // page
			&specificPerPage,  // perPage
			nil,               // toAddress
			nil,               // fromAddress
			nil,               // recvWindow
		)
		if err != nil {
			log.Printf("API Error: %v", err)
		} else {
			log.Printf("Specific transfer: %+v", specificTransfer)
		}
	}

	// Example 5: Get accounts for different currency
	log.Println("=== Getting USD Crypto Accounts ===")
	usdtCurrency := "USDT"
	usdAccounts, err := p2pClient.GetCryptoAccounts(&usdtCurrency)
	if err != nil {
		log.Printf("API Error: %v", err)
	} else {
		log.Printf("USD crypto accounts: %+v", usdAccounts)
	}
}
