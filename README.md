
Go SDK for the Coins.ph API. This is a Go port of the [coins-java-api](https://github.com/coins-docs/coins-java-api).

## Installation

```bash
go get github.com/coins-docs/coins-go-api
```

## API Modules Overview

The SDK provides complete implementations for major Coins API modules:

1. Spot Trading
   - My Trades (`GetMyTrades`) - Query user's trading history
   - Trade Fee (`GetTradeFee`) - Get trading fee information
   - Test Order (`TestNewOrder`) - Test order creation (no actual execution)
   - New Order (`NewOrder`) - Create new trading orders
   - Order Details (`GetOrder`) - Query specific order details
   - Open Orders (`GetOpenOrders`) - Get current unfilled orders
   - Cancel Order (`CancelOrder`) - Cancel specific orders
   - Cancel All Orders (`CancelAllOrders`) - Cancel all open orders
   - Order History (`GetHistoryOrders`) - Query historical orders
   - Cancel Replace Order (`CancelReplace`) - Cancel and replace orders in a single atomic operation

2. Wallet
   - Account Info (`GetAccount`) - Get account balance and asset information
   - All Asset Configurations (`GetAllConfigs`) - Get all wallet asset configurations
   - Deposit Address (`GetDepositAddress`) - Get deposit address for a coin/network
   - Apply Withdrawal (`ApplyWithdraw`) - Submit a withdrawal request
   - Deposit History (`GetDepositHistory`) - Query deposit records
   - Withdraw History (`GetWithdrawHistory`) - Query withdrawal records
   - Transaction History (`GetTransactionHistory`) - Query full transaction history
   - Address Whitelist (`GetAddressWhitelist`) - Get withdrawal address whitelist

3. Convert
   - Supported Trading Pairs (`GetSupportedTradingPairs`) - List available convert pairs
   - Get Quote (`GetQuote`) - Request a conversion quote
   - Accept Quote (`AcceptQuote`) - Accept and execute a conversion quote
   - Order History (`QueryOrderHistory`) - Query conversion order history

4. Fiat
   - Supported Channels (`GetSupportedChannels`) - Get available cash-in/cash-out channels
   - Order Details (`GetOrderDetails`) - Get details of a specific fiat order
   - Transaction History (`GetTransactionHistory`) - Query fiat transaction history
   - Cash Out (`CashOut`) - Initiate a cash-out to a fiat channel
   - Generate QR Code (`GenerateQrCode`) - Generate a dynamic payment QR code
   - Generate Static QR Code (`GenerateStaticQrCode`) - Generate a static payment QR code
   - Cancel QR Code (`CancelQrCode`) - Cancel a payment QR code
   - Update QR Code (`UpdateQrCode`) - Update an existing QR code
   - Get QR Code (`GetQrCode`) - Retrieve QR code information
   - Static QR Code List (`GetStaticQrCodeList`) - List all static QR codes

5. Payment Request (Invoice)
   - Create Payment Request (`CreatePaymentRequest`) - Create a new payment request
   - Get Payment Requests (`GetPaymentRequests`) - List payment requests
   - Cancel Payment Request (`CancelPaymentRequest`) - Cancel a payment request
   - Send Payment Reminder (`SendPaymentRequestReminder`) - Send a reminder for a payment request

6. P2P Transfer
   - Crypto Accounts (`GetCryptoAccounts`) - Get P2P crypto account balances
   - Execute Transfer (`ExecuteTransfer`) - Send a P2P crypto transfer
   - Query Transfers (`QueryTransfers`) - Query P2P transfer history

## Quick Start

```go
package main

import (
    "fmt"
    "log"

    "github.com/coins-docs/coins-go-api/client"
    "github.com/coins-docs/coins-go-api/config"
)

func main() {
    // Create configuration
    cfg, err := config.NewConfigBuilder().
        APIKey("your-api-key").
        SecretKey("your-secret-key").
        Build()
    if err != nil {
        log.Fatal(err)
    }

    // Create API client
    apiClient := client.NewCoinsApiClient(cfg)

    // Get account info
    accountInfo, err := apiClient.Wallet().GetAccount(nil)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Account: %+v\n", accountInfo)
}
```

## Configuration

```go
cfg, err := config.NewConfigBuilder().
    BaseURL("https://api.coins.ph").   // Optional, default: https://api.coins.ph
    APIKey("your-api-key").            // Required
    SecretKey("your-secret-key").      // Required
    RecvWindow(5000).                  // Optional, default: 5000ms
    Build()
```

## Available Clients

The `CoinsApiClient` provides access to the following sub-clients:

| Client | Access Method | Description |
|--------|--------------|-------------|
| **Wallet** | `apiClient.Wallet()` | Account info, deposit/withdraw, transaction history, address whitelist |
| **SpotTrading** | `apiClient.SpotTrading()` | New orders, cancel orders, cancel/replace, order & trade history |
| **Convert** | `apiClient.Convert()` | Trading pairs, quotes, accept quotes, order history |
| **Fiat** | `apiClient.Fiat()` | Fiat channels, cash out, QR codes, transaction history |
| **Payment** | `apiClient.Payment()` | Create/get/cancel payment requests, send reminders |
| **P2pTransfer** | `apiClient.P2pTransfer()` | Crypto accounts, P2P transfers, transfer history |

## API Reference

### Wallet

```go
wallet := apiClient.Wallet()

// Get account info
accountInfo, err := wallet.GetAccount(nil)            // nil = no recvWindow
accountInfo, err := wallet.GetAccount(&recvWindow)     // with custom recvWindow

// Get all wallet asset configurations
configs, err := wallet.GetAllConfigs()

// Get deposit address
address, err := wallet.GetDepositAddress(&model.DepositAddressApiRequest{
    Coin:    "BTC",
    Network: "BTC",
})

// Apply withdrawal
result, err := wallet.ApplyWithdraw(&model.WithdrawApplyRequest{
    Coin:    "USDT",
    Address: "0x...",
    Amount:  "100",
    Network: "ETH",
})

// Get deposit history (all params optional, pass nil to skip)
deposits, err := wallet.GetDepositHistory(nil, nil, nil, nil, nil, nil, nil, nil)

// Get withdraw history
withdraws, err := wallet.GetWithdrawHistory(&model.WithdrawHistoryQueryRequest{
    Coin: "BTC",
})

// Get transaction history
txHistory, err := wallet.GetTransactionHistory(&model.GetTransactionHistoryRequest{})

// Get address whitelist
whitelist, err := wallet.GetAddressWhitelist(&model.WithdrawWhitelistQueryRequest{})
```

### Spot Trading

```go
spot := apiClient.SpotTrading()

// Place a new order
order, err := spot.NewOrder(&model.NewOrderRequest{
    Symbol:   "BTCPHP",
    Side:     "BUY",
    Type:     "LIMIT",
    Quantity: "0.001",
    Price:    "1000000",
})

// Test new order (validation only, no execution)
_, err := spot.TestNewOrder(&model.NewOrderRequest{...})

// Get an order
result, err := spot.GetOrder(&model.GetOrderRequest{OrderId: 12345})

// Cancel an order
cancelResp, err := spot.CancelOrder(&model.CancelOrderRequest{OrderId: 12345})

// Get open orders
symbol := "BTCPHP"
openOrders, err := spot.GetOpenOrders(&model.OpenOrdersRequest{Symbol: &symbol})

// Cancel all open orders for a symbol
cancelAll, err := spot.CancelAllOrders(&model.CancelAllOrdersRequest{Symbol: "BTCPHP"})

// Get history orders
historyOrders, err := spot.GetHistoryOrders(&model.HistoryOrdersRequest{Symbol: &symbol})

// Get my trades
trades, err := spot.GetMyTrades(&model.HistoryTradeRequest{Symbol: "BTCPHP"})

// Get trade fee
fees, err := spot.GetTradeFee(nil)  // all symbols
fees, err := spot.GetTradeFee(&model.TradeFeeRequest{Symbol: &symbol})  // specific symbol

// Cancel and replace order
result, err := spot.CancelReplace(&model.CancelReplaceRequest{
    Symbol:            &symbol,
    Side:              &side,
    Type:              &orderType,
    CancelReplaceMode: &mode,
    CancelOrderId:     &cancelId,
    Quantity:           &qty,
    Price:              &price,
})
```

### Convert

```go
convert := apiClient.Convert()

// Get supported trading pairs
pairs, err := convert.GetSupportedTradingPairs(&model.GetSupportedTradingPairsRequest{})

// Get a quote
quote, err := convert.GetQuote(&model.GetQuoteRequest{
    SourceCurrency: "PHP",
    TargetCurrency: "BTC",
    SourceAmount:   "10000",
})

// Accept a quote
resp, err := convert.AcceptQuote(&model.AcceptQuoteRequest{QuoteId: quote.QuoteId})

// Query order history
history, err := convert.QueryOrderHistory(&model.GetOrderHistoryRequest{})
```

### Fiat

```go
fiat := apiClient.Fiat()

// Get supported channels
channels, err := fiat.GetSupportedChannels(&model.FiatChannelConfigRequest{
    TransactionType: "1",   // 1 = cash-in, -1 = cash-out
    Currency:        "PHP",
})

// Get order details
order, err := fiat.GetOrderDetails(&model.FiatOrderDetailsRequest{
    InternalOrderId: "order-id",
})

// Get transaction history
pageNum := 1
pageSize := 10
history, err := fiat.GetTransactionHistory(&model.QueryFiatOrderRequest{
    Currency: "PHP",
    PageNum:  &pageNum,
    PageSize: &pageSize,
})

// Cash out
cashOut, err := fiat.CashOut(&model.FiatCashOutRequest{
    InternalOrderId: "cashout-123",
    Currency:        "PHP",
    Amount:          "1000",
    ChannelName:     "SWIFTPAY_PESONET",
    ChannelSubject:  "gcash",
    ExtendInfo: map[string]string{
        "recipientName":          "John Doe",
        "recipientAccountNumber": "1234567890",
    },
})

// Generate QR code
qr, err := fiat.GenerateQrCode(&model.OpenApiQrCodeGenerateRequest{
    RequestId:          "qr-123",
    Source:             "payment-app",
    Amount:             "100",
    Currency:           "PHP",
    Remark:             "Payment for order",
    ExpiredSeconds:     "1800",
    QrCodeMerchantName: "My Store",
})

// Generate static QR code
staticQr, err := fiat.GenerateStaticQrCode(&model.OpenApiStaticQrCodeGenerateRequest{
    RequestId:          "static-qr-123",
    Source:             "my-store",
    Currency:           "PHP",
    Remark:             "Static QR for store",
    QrCodeMerchantName: "My Store Name",
})

// Cancel QR code
cancelQr, err := fiat.CancelQrCode(&model.FiatCancelQrCodeRequest{ReferenceId: "ref-id"})

// Update QR code
updateQr, err := fiat.UpdateQrCode(&model.OpenApiUpdateQrCodeRequest{RequestId: "req-id", Amount: "200"})

// Get QR code info
qrInfo, err := fiat.GetQrCode(&model.GetQrCodeRequest{RequestId: "req-id"})

// Get static QR code list
staticList, err := fiat.GetStaticQrCodeList(&model.GetStaticQrCodeListRequest{})
```

### Payment Request (Invoice)

```go
payment := apiClient.Payment()

// Create payment request
req, err := payment.CreatePaymentRequest(&model.CreatePaymentRequestRequest{
    PayerContactInfo: "test@example.com",
    ReceivingAccount: "coins_wallet",
    Amount:           "500",
    Message:          "Payment for order #123",
})

// Get payment requests
list, err := payment.GetPaymentRequests(&model.GetPaymentRequestRequest{})

// Cancel payment request
cancelResp, err := payment.CancelPaymentRequest(&model.PaymentRequestOperationRequest{
    Id: "payment-request-id",
})

// Send payment request reminder
result, err := payment.SendPaymentRequestReminder(&model.PaymentRequestOperationRequest{
    Id: "payment-request-id",
})
```

### P2P Transfer

```go
p2p := apiClient.P2pTransfer()

// Get crypto accounts
accounts, err := p2p.GetCryptoAccounts(nil)          // all currencies
accounts, err := p2p.GetCryptoAccounts(&currency)     // specific currency

// Execute transfer
transfer, err := p2p.ExecuteTransfer(&model.TransferApiRequest{
    Account:       "USDT",
    TargetAddress: "target@example.com",
    Amount:        "100",
    Currency:      "PHP",
    Message:       "Transfer payment",
})

// Query transfers (all params optional, pass nil to skip)
transfers, err := p2p.QueryTransfers(nil, nil, nil, nil, nil, nil)
```

## Running Examples

The `cmd/example/main.go` provides a CLI runner for all examples:

```bash
cd coins-go-api

# Show usage
go run ./cmd/example/main.go

# Run specific example
go run ./cmd/example/main.go wallet
go run ./cmd/example/main.go spot
go run ./cmd/example/main.go convert
go run ./cmd/example/main.go fiat
go run ./cmd/example/main.go p2p
go run ./cmd/example/main.go payment
```

> **Note:** Before running, update the API Key and Secret Key in `example/*.go` files.

## Project Structure

```
coins-go-api/
├── go.mod
├── config/
│   └── config.go                    # API configuration (Builder pattern)
├── exception/
│   └── coins_api_exception.go       # Custom exception type
├── util/
│   ├── signature_utils.go           # HMAC-SHA256 signature
│   ├── url_builder.go               # URL builder with sorted params
│   └── validation_util.go           # Struct validation
├── model/
│   ├── common.go                    # Common types (APIResponse, enums)
│   ├── wallet.go                    # Wallet models
│   ├── spot_trading.go              # Spot trading models
│   ├── convert.go                   # Convert models
│   ├── fiat.go                      # Fiat models
│   ├── payment_request.go           # Payment request models
│   └── p2p_transfer.go             # P2P transfer models
├── client/
│   ├── coins_api_client.go          # Main client aggregation
│   └── base/
│       ├── http_client.go           # HTTP client (Get/Post/PostWithBody/PostJSON/Delete)
│       ├── wallet_client.go
│       ├── spot_trading_client.go
│       ├── convert_client.go
│       ├── fiat_client.go
│       ├── invoice_payment_client.go
│       └── p2p_transfer_client.go
├── cmd/
│   └── example/
│       └── main.go                  # CLI runner for examples
└── example/
    ├── wallet_example.go
    ├── spot_trading_example.go
    ├── convert_example.go
    ├── fiat_example.go
    ├── invoice_payment_example.go
    └── p2p_transfer_example.go
```

## License

MIT License - see [LICENSE](LICENSE) for details.