package example

import (
	"log"

	"github.com/coins-docs/coins-go-api/client"
	"github.com/coins-docs/coins-go-api/config"
	"github.com/coins-docs/coins-go-api/model"
)

func ConvertExample() {
	cfg, err := config.NewConfigBuilder().
		APIKey("your-api-key").
		SecretKey("your-secret-key").
		Build()
	if err != nil {
		log.Fatalf("Failed to build config: %v", err)
	}

	apiClient := client.NewCoinsApiClient(cfg)

	// Execute Convert examples
	runConvertExamples(apiClient)
}

func runConvertExamples(apiClient *client.CoinsApiClient) {
	log.Println("=== Convert API Examples ===")

	// Example 1: Get supported trading pairs
	log.Println("1. Getting supported trading pairs...")
	tradingPairs, err := apiClient.Convert().GetSupportedTradingPairs(&model.GetSupportedTradingPairsRequest{
		Type: "CONVERT",
	})
	if err != nil {
		log.Printf("Convert API Error: %v", err)
		return
	}
	log.Printf("Found %d supported trading pairs", len(tradingPairs))

	// Display first few trading pairs
	displayCount := 5
	if len(tradingPairs) < displayCount {
		displayCount = len(tradingPairs)
	}
	for i := 0; i < displayCount; i++ {
		pair := tradingPairs[i]
		log.Printf("Trading pair %d: %s -> %s (Min: %s, Max: %s)", i+1,
			pair.SourceCurrency, pair.TargetCurrency,
			pair.MinSourceAmount, pair.MaxSourceAmount)
	}
	if len(tradingPairs) > displayCount {
		log.Printf("... and %d more pairs", len(tradingPairs)-displayCount)
	}

	// Example 2: Get conversion quote
	log.Println("2. Getting conversion quote...")
	quote, err := apiClient.Convert().GetQuote(&model.GetQuoteRequest{
		SourceCurrency: "USDT",
		TargetCurrency: "PHP",
		SourceAmount:   "100",
	})
	if err != nil {
		log.Printf("Convert API Error: %v", err)
		return
	}
	log.Printf("Quote result: %+v", quote)

	// Example 3: Accept quote and execute conversion
	log.Println("3. Accepting quote and executing conversion...")
	acceptResult, err := apiClient.Convert().AcceptQuote(&model.AcceptQuoteRequest{
		QuoteId: quote.QuoteId,
	})
	if err != nil {
		log.Printf("Convert API Error: %v", err)
	} else {
		log.Printf("Conversion result: %+v", acceptResult)
	}

	// Example 4: Query conversion order history
	log.Println("4. Getting conversion order history...")
	page := 1
	size := 10
	history, err := apiClient.Convert().QueryOrderHistory(&model.GetOrderHistoryRequest{
		Page: &page,
		Size: &size,
	})
	if err != nil {
		log.Printf("Convert API Error: %v", err)
	} else {
		log.Printf("Conversion history: %+v", history)

		// Display history details if available
		if history.Orders != nil {
			orders := history.Orders
			log.Printf("Found %d conversion orders in history", len(orders))

			displayMax := 3
			if len(orders) < displayMax {
				displayMax = len(orders)
			}
			for i := 0; i < displayMax; i++ {
				order := orders[i]
				log.Printf("Order %d: %s -> %s | Status: %v", i+1,
					order.SourceCurrency, order.TargetCurrency,
					order.Status)
			}
		}
	}

	// Example 5: Get another quote with different parameters
	log.Println("5. Getting quote for PHP to USDT conversion...")
	phpToUsdtQuote, err := apiClient.Convert().GetQuote(&model.GetQuoteRequest{
		SourceCurrency: "PHP",
		TargetCurrency: "USDT",
		SourceAmount:   "100",
	})
	if err != nil {
		log.Printf("Could not get PHP to USDT quote: %v", err)
	} else {
		log.Println("PHP to USDT Quote:")
		log.Printf("Quote ID: %s", phpToUsdtQuote.QuoteId)
		log.Printf("Source: %s %s", phpToUsdtQuote.SourceAmount, phpToUsdtQuote.SourceCurrency)
		log.Printf("Target: %s %s", phpToUsdtQuote.TargetAmount, phpToUsdtQuote.TargetCurrency)
		log.Printf("Price: %s", phpToUsdtQuote.Price)
	}

	log.Println("=== Convert Examples Completed ===")
	log.Println("Note: Quote acceptance example is commented out to prevent accidental execution.")
	log.Println("Uncomment the acceptQuote section when ready to test with real conversions.")
}
