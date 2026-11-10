package example

import (
	"fmt"
	"log"
	"time"

	"github.com/coins-docs/coins-go-api/client"
	"github.com/coins-docs/coins-go-api/config"
	"github.com/coins-docs/coins-go-api/model"
)

func WalletExample() {
	cfg, err := config.NewConfigBuilder().
		APIKey("your-api-key").
		SecretKey("your-secret-key").
		Build()
	if err != nil {
		log.Fatalf("Failed to build config: %v", err)
	}

	apiClient := client.NewCoinsApiClient(cfg)
	walletClient := apiClient.Wallet()

	// Example 1: Get account information
	log.Println("=== Getting Account Information ===")
	recvWindow := int64(50000)
	account, err := walletClient.GetAccount(&recvWindow)
	if err != nil {
		log.Printf("API Error: %v", err)
		return
	}
	log.Printf("Account info: %+v", account)

	// Example 2: Get all wallet configurations
	log.Println("=== Getting All Wallet Configurations ===")
	configs, err := walletClient.GetAllConfigs()
	if err != nil {
		log.Printf("API Error: %v", err)
		return
	}
	log.Printf("Wallet configs: %+v", configs)

	// Example 3: Get deposit address
	log.Println("=== Getting Deposit Address ===")
	depositAddress, err := walletClient.GetDepositAddress(&model.DepositAddressApiRequest{
		Coin:    "TRX",
		Network: "TRX",
	})
	if err != nil {
		log.Printf("API Error: %v", err)
		return
	}
	log.Printf("Deposit address: %+v", depositAddress)

	// Example 4: Get deposit history
	log.Println("=== Getting Deposit History ===")
	coin := "TRX"
	offset := 0
	limit := 10
	depositHistory, err := walletClient.GetDepositHistory(&coin, nil, nil, nil, nil, nil, &offset, &limit)
	if err != nil {
		log.Printf("API Error: %v", err)
		return
	}
	log.Printf("Deposit history: %+v", depositHistory)

	// Example 5: Get withdraw history
	log.Println("=== Getting Withdraw History ===")
	loc, _ := time.LoadLocation("Asia/Shanghai")
	startTime := time.Date(2026, 1, 1, 11, 50, 2, 0, loc).UnixMilli()
	endTime := time.Date(2026, 1, 22, 9, 45, 23, 0, loc).UnixMilli()
	withdrawHistory, err := walletClient.GetWithdrawHistory(&model.WithdrawHistoryQueryRequest{
		StartTime: &startTime,
		EndTime:   &endTime,
		Offset:    &offset,
		Limit:     &limit,
	})
	if err != nil {
		log.Printf("API Error: %v", err)
		return
	}
	log.Printf("Withdraw history: %+v", withdrawHistory)

	// Example 6: Get transaction history
	log.Println("=== Getting Transaction History ===")
	pageNum := 1
	pageSize := 1
	txHistory, err := walletClient.GetTransactionHistory(&model.GetTransactionHistoryRequest{
		TokenId:  "BNB",
		PageNum:  &pageNum,
		PageSize: &pageSize,
	})
	if err != nil {
		log.Printf("API Error: %v", err)
		return
	}
	log.Printf("Transaction history: %+v", txHistory)

	// Example 7: Get address whitelist
	log.Println("=== Getting Address Whitelist ===")
	whitelist, err := walletClient.GetAddressWhitelist(&model.WithdrawWhitelistQueryRequest{
		Coin:    "TRX",
		Network: "TRX",
	})
	if err != nil {
		log.Printf("API Error: %v", err)
		return
	}
	log.Printf("Address whitelist: %+v", whitelist)

	// Example 8: Apply for withdrawal
	log.Println("=== Applying for Withdrawal ===")
	withdrawOrderId := fmt.Sprintf("w%d", time.Now().UnixMilli())
	withdrawResult, err := walletClient.ApplyWithdraw(&model.WithdrawApplyRequest{
		Coin:            "TRX",
		Network:         "TRX",
		Address:         "xxxxx",
		Amount:          "10",
		WithdrawOrderId: withdrawOrderId,
	})
	if err != nil {
		log.Printf("API Error: %v", err)
		return
	}
	log.Printf("Withdraw result: %+v", withdrawResult)
}
