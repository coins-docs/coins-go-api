package example

import (
	"fmt"
	"log"
	"time"

	"github.com/coins-docs/coins-go-api/client"
	"github.com/coins-docs/coins-go-api/config"
	"github.com/coins-docs/coins-go-api/model"
)

func SpotTradingExample() {
	cfg, err := config.NewConfigBuilder().
		APIKey("your-api-key").
		SecretKey("your-secret-key").
		Build()
	if err != nil {
		log.Fatalf("Failed to build config: %v", err)
	}

	apiClient := client.NewCoinsApiClient(cfg)
	spotClient := apiClient.SpotTrading()

	// Example 1: Get my trades
	getMyTradesExample(spotClient)

	// Example 2: Get trade fee
	getTradeFeeExample(spotClient)

	// Example 3: Test new order (validation only)
	testNewOrderExample(spotClient)

	// Example 4: Create new order and use the order ID for subsequent operations
	orderId := createOrderForExamples(spotClient)

	// Example 5: Get order information (using created order ID)
	getOrderExample(spotClient, orderId)

	// Example 6: Get history orders
	getHistoryOrdersExample(spotClient)

	// Example 7: Get open orders
	getOpenOrdersExample(spotClient)

	// Example 8: Cancel order (using created order ID)
	cancelOrderExample(spotClient, orderId)

	// Example 9: Cancel all orders
	cancelAllOrdersExample(spotClient)

	// Example 10: Cancel and replace order (create new order first)
	cancelReplaceExample(spotClient)
}

// createOrderForExamples creates an order for use in examples
func createOrderForExamples(spotClient interface {
	NewOrder(*model.NewOrderRequest) (*model.NewOrderResponse, error)
}) int64 {
	log.Println("=== Creating Order for Examples ===")

	response, err := spotClient.NewOrder(&model.NewOrderRequest{
		Symbol:           "BTCPHP",
		Side:             "BUY",
		Type:             "LIMIT",
		TimeInForce:      "GTC",
		Quantity:         "0.001",
		Price:            "5175000",
		NewClientOrderId: fmt.Sprintf("example-order-%d", time.Now().UnixMilli()),
	})
	if err != nil {
		log.Printf("API Error: %v", err)
		return 0
	}
	log.Printf("Created order with ID: %d", response.OrderId)
	return response.OrderId
}

// getTradeFeeExample gets trade fee for symbols
func getTradeFeeExample(spotClient interface {
	GetTradeFee(*model.TradeFeeRequest) ([]model.TradeFeeResponse, error)
}) {
	log.Println("=== Get Trade Fee Example ===")

	symbol := "BTCPHP"
	fees, err := spotClient.GetTradeFee(&model.TradeFeeRequest{
		Symbol: &symbol,
	})
	if err != nil {
		log.Printf("API Error: %v", err)
		return
	}
	log.Printf("Trade fees: %+v", fees)
}

// testNewOrderExample tests new order creation (validation only)
func testNewOrderExample(spotClient interface {
	TestNewOrder(*model.NewOrderRequest) (interface{}, error)
}) {
	log.Println("=== Test New Order Example ===")

	result, err := spotClient.TestNewOrder(&model.NewOrderRequest{
		Symbol:      "BTCPHP",
		Side:        "BUY",
		Type:        "LIMIT",
		TimeInForce: "GTC",
		Quantity:    "0.001",
		Price:       "5175000",
	})
	if err != nil {
		log.Printf("API Error: %v", err)
		return
	}
	log.Printf("Test order result: %+v", result)
}

// getOrderExample gets order information
func getOrderExample(spotClient interface {
	GetOrder(*model.GetOrderRequest) (interface{}, error)
}, orderId int64) {
	log.Println("=== Get Order Example ===")

	orderInfo, err := spotClient.GetOrder(&model.GetOrderRequest{
		OrderId: &orderId,
	})
	if err != nil {
		log.Printf("API Error: %v", err)
		return
	}
	log.Printf("Order info: %+v", orderInfo)
}

// getHistoryOrdersExample gets history orders
func getHistoryOrdersExample(spotClient interface {
	GetHistoryOrders(*model.HistoryOrdersRequest) ([]model.OrderResponse, error)
}) {
	log.Println("=== Get History Orders Example ===")

	symbol := "BTCPHP"
	limit := 10
	historyOrders, err := spotClient.GetHistoryOrders(&model.HistoryOrdersRequest{
		Symbol: &symbol,
		Limit:  &limit,
	})
	if err != nil {
		log.Printf("API Error: %v", err)
		return
	}
	log.Printf("History orders: %+v", historyOrders)
}

// getOpenOrdersExample gets open orders
func getOpenOrdersExample(spotClient interface {
	GetOpenOrders(*model.OpenOrdersRequest) ([]model.OrderResponse, error)
}) {
	log.Println("=== Get Open Orders Example ===")

	symbol := "BTCPHP"
	openOrders, err := spotClient.GetOpenOrders(&model.OpenOrdersRequest{
		Symbol: &symbol,
	})
	if err != nil {
		log.Printf("API Error: %v", err)
		return
	}
	log.Printf("Open orders: %+v", openOrders)
}

// cancelOrderExample cancels an order
func cancelOrderExample(spotClient interface {
	CancelOrder(*model.CancelOrderRequest) (*model.CancelOrderResponse, error)
}, orderId int64) {
	log.Println("=== Cancel Order Example ===")

	response, err := spotClient.CancelOrder(&model.CancelOrderRequest{
		OrderId: &orderId,
	})
	if err != nil {
		log.Printf("API Error: %v", err)
		return
	}
	log.Printf("Cancel order response: %+v", response)
}

// cancelAllOrdersExample cancels all open orders
func cancelAllOrdersExample(spotClient interface {
	NewOrder(*model.NewOrderRequest) (*model.NewOrderResponse, error)
	CancelAllOrders(*model.CancelAllOrdersRequest) ([]model.CancelOrderResponse, error)
}) {
	log.Println("=== Cancel All Orders Example ===")

	_ = createOrderForExamples(spotClient)

	responses, err := spotClient.CancelAllOrders(&model.CancelAllOrdersRequest{
		Symbol: "BTCPHP",
	})
	if err != nil {
		log.Printf("API Error: %v", err)
		return
	}
	log.Printf("Cancel all orders responses: %+v", responses)
}

// cancelReplaceExample cancels and replaces an order
func cancelReplaceExample(spotClient interface {
	NewOrder(*model.NewOrderRequest) (*model.NewOrderResponse, error)
	CancelReplace(*model.CancelReplaceRequest) (interface{}, error)
}) {
	log.Println("=== Cancel Replace Order Example ===")
	orderId := createOrderForExamples(spotClient)

	response, err := spotClient.CancelReplace(&model.CancelReplaceRequest{
		Symbol:            "BTCPHP",
		Side:              "BUY",
		Type:              "LIMIT",
		CancelReplaceMode: "STOP_ON_FAILURE",
		CancelOrderId:     &orderId,
		Quantity:          "0.002",
		Price:             "5492210",
		TimeInForce:       "GTC",
	})
	if err != nil {
		log.Printf("API Error: %v", err)
		return
	}
	log.Printf("Cancel replace response: %+v", response)
}

// getMyTradesExample gets my trades
func getMyTradesExample(spotClient interface {
	GetMyTrades(*model.HistoryTradeRequest) ([]model.TradeVo, error)
}) {
	log.Println("=== Get My Trades Example ===")

	limit := 10
	trades, err := spotClient.GetMyTrades(&model.HistoryTradeRequest{
		Symbol: "BTCPHP",
		Limit:  &limit,
	})
	if err != nil {
		log.Printf("API Error: %v", err)
		return
	}
	log.Printf("My trades: %+v", trades)
}
