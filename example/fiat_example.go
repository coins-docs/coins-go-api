package example

import (
	"fmt"
	"log"
	"time"

	"github.com/coins-docs/coins-go-api/client"
	"github.com/coins-docs/coins-go-api/config"
	"github.com/coins-docs/coins-go-api/model"
)

func FiatExample() {
	cfg, err := config.NewConfigBuilder().
		APIKey("your-api-key").
		SecretKey("your-secret-key").
		Build()
	if err != nil {
		log.Fatalf("Failed to build config: %v", err)
	}

	apiClient := client.NewCoinsApiClient(cfg)
	fiatClient := apiClient.Fiat()

	// Example 1: Get supported fiat channels for cash-in
	log.Println("=== Getting Supported Fiat Channels (Cash-In) ===")
	channels, err := fiatClient.GetSupportedChannels(&model.FiatChannelConfigRequest{
		TransactionType: "1",
		Currency:        "PHP",
	})
	if err != nil {
		log.Printf("API Error: %v", err)
		return
	}
	log.Printf("Supported cash-in channels: %+v", channels)

	// Example 2: Get supported fiat channels for cash-out
	log.Println("=== Getting Supported Fiat Channels (Cash-Out) ===")
	cashOutChannels, err := fiatClient.GetSupportedChannels(&model.FiatChannelConfigRequest{
		TransactionType: "-1",
		Currency:        "PHP",
	})
	if err != nil {
		log.Printf("API Error: %v", err)
		return
	}
	log.Printf("Supported cash-out channels: %+v", cashOutChannels)

	// Example 3: Get fiat transaction history
	log.Println("=== Getting Fiat Transaction History ===")
	pageNum := 1
	pageSize := 10
	history, err := fiatClient.GetTransactionHistory(&model.QueryFiatOrderRequest{
		PageNum:  &pageNum,
		PageSize: &pageSize,
		Currency: "PHP",
	})
	if err != nil {
		log.Printf("API Error: %v", err)
		return
	}
	log.Printf("Transaction history: %+v", history)

	// Example 4: Get fiat order details by internal order ID
	log.Println("=== Getting Fiat Order Details ===")
	if len(history) > 0 {
		orderDetails, err := fiatClient.GetOrderDetails(&model.FiatOrderDetailsRequest{
			InternalOrderId: history[0].InternalOrderId,
		})
		if err != nil {
			log.Printf("API Error: %v", err)
		} else {
			log.Printf("Order details: %+v", orderDetails)
		}
	}

	// Example 5: Execute fiat cash out (withdrawal)
	log.Println("=== Executing Fiat Cash Out ===")
	extendInfo := map[string]string{
		"recipientName":          "sandy openapitest",
		"recipientAccountNumber": "123456789",
	}
	cashOutRequest := &model.FiatCashOutRequest{
		InternalOrderId: fmt.Sprintf("cashout-%d", time.Now().UnixMilli()),
		Currency:        "PHP",
		Amount:          "100.00",
		ChannelName:     "SWIFTPAY_PESONET",
		ChannelSubject:  "gcash",
		ExtendInfo:      extendInfo,
	}
	cashOutResult, err := fiatClient.CashOut(cashOutRequest)
	if err != nil {
		log.Printf("API Error: %v", err)
	} else {
		log.Printf("Cash out result: %+v", cashOutResult)
	}

	// Example 6: Generate QR code for payment
	log.Println("=== Generating QR Code for Payment ===")
	qrCode, err := fiatClient.GenerateQrCode(&model.OpenApiQrCodeGenerateRequest{
		RequestId:          fmt.Sprintf("qr-%d", time.Now().UnixMilli()),
		Source:             "payment-app",
		Amount:             "50.00",
		Currency:           "PHP",
		Remark:             "Payment for services",
		ExpiredSeconds:     "1800",
		QrCodeMerchantName: "My Store",
	})
	if err != nil {
		log.Printf("API Error: %v", err)
		return
	}
	log.Printf("Generated QR code: %+v", qrCode)

	// Example 7: Get QR code information
	log.Println("=== Getting QR Code Information ===")
	qrCodeInfo, err := fiatClient.GetQrCode(&model.GetQrCodeRequest{
		RequestId: qrCode.RequestId,
	})
	if err != nil {
		log.Printf("API Error: %v", err)
	} else {
		log.Printf("QR code info: %+v", qrCodeInfo)
	}

	// Example 8: Cancel QR code
	log.Println("=== Canceling QR Code ===")
	cancelResult, err := fiatClient.CancelQrCode(&model.FiatCancelQrCodeRequest{
		ReferenceId: qrCode.ReferenceId,
	})
	if err != nil {
		log.Printf("API Error: %v", err)
	} else {
		log.Printf("Cancel result: %+v", cancelResult)
	}

	// Example 9: Generate static QR code
	log.Println("=== Generating Static QR Code ===")
	staticQrCode, err := fiatClient.GenerateStaticQrCode(&model.OpenApiStaticQrCodeGenerateRequest{
		RequestId:          fmt.Sprintf("static-qr-%d", time.Now().UnixMilli()),
		Source:             "my-store",
		Currency:           "PHP",
		Remark:             "Static QR for store",
		QrCodeMerchantName: "My Store Name",
	})
	if err != nil {
		log.Printf("API Error: %v", err)
	} else {
		log.Printf("Generated static QR code: %+v", staticQrCode)
	}

	// Example 10: Get static QR code list
	log.Println("=== Getting Static QR Code List ===")
	staticQrCodes, err := fiatClient.GetStaticQrCodeList(&model.GetStaticQrCodeListRequest{
		Status: "SUSPEND",
	})
	if err != nil {
		log.Printf("API Error: %v", err)
	} else {
		log.Printf("Static QR codes: %+v", staticQrCodes)
	}

	// Example 11: Update QR code status
	log.Println("=== Updating QR Code Status ===")
	if staticQrCodes != nil && len(staticQrCodes) > 0 {
		updateResult, err := fiatClient.UpdateQrCode(&model.OpenApiUpdateQrCodeRequest{
			RequestId: staticQrCodes[0].RequestId,
			Status:    "SUSPEND",
		})
		if err != nil {
			log.Printf("API Error: %v", err)
		} else {
			log.Printf("Update result: %+v", updateResult)
		}
	}
}
