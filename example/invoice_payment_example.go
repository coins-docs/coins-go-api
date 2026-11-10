package example

import (
	"log"

	"github.com/coins-docs/coins-go-api/client"
	"github.com/coins-docs/coins-go-api/config"
	"github.com/coins-docs/coins-go-api/model"
)

func InvoicePaymentExample() {
	cfg, err := config.NewConfigBuilder().
		APIKey("your-api-key").
		SecretKey("your-secret-key").
		Build()
	if err != nil {
		log.Fatalf("Failed to build config: %v", err)
	}

	apiClient := client.NewCoinsApiClient(cfg)
	paymentClient := apiClient.Payment()

	// Example 1: Create payment request
	log.Println("=== Creating Payment Request ===")
	paymentResponse, err := paymentClient.CreatePaymentRequest(&model.CreatePaymentRequestRequest{
		PayerContactInfo:           "jennins@coins.ph",
		ReceivingAccount:           "PHP",
		Amount:                     "100",
		Message:                    "Payment for services",
		SupportedPaymentCollectors: "[\"coins_peso_wallet\"]",
	})
	if err != nil {
		log.Printf("API Error: %v", err)
		return
	}
	log.Printf("Created payment request: %+v", *paymentResponse.PaymentRequest)

	// Example 2: Get payment request details
	log.Println("=== Getting Payment Request Details ===")
	limit := 1
	requestDetails, err := paymentClient.GetPaymentRequests(&model.GetPaymentRequestRequest{
		Id:    paymentResponse.PaymentRequest.Id,
		Limit: &limit,
	})
	if err != nil {
		log.Printf("API Error: %v", err)
	} else {
		log.Printf("Payment request details: %+v", requestDetails)
	}

	// Example 3: Send payment request reminder
	log.Println("=== Sending Payment Request Reminder ===")
	reminderResult, err := paymentClient.SendPaymentRequestReminder(&model.PaymentRequestOperationRequest{
		Id: paymentResponse.PaymentRequest.Id,
	})
	if err != nil {
		log.Printf("API Error: %v", err)
	} else {
		log.Printf("Reminder result: %v", *reminderResult)
	}

	// Example 4: Create another payment request with different parameters
	log.Println("=== Creating Another Payment Request ===")
	anotherResponse, err := paymentClient.CreatePaymentRequest(&model.CreatePaymentRequestRequest{
		PayerContactInfo:           "jennins@coins.ph",
		ReceivingAccount:           "PHP",
		Amount:                     "200",
		Message:                    "Monthly subscription",
		SupportedPaymentCollectors: "[\"coins_peso_wallet\"]",
	})
	if err != nil {
		log.Printf("API Error: %v", err)
		return
	}
	log.Printf("Another payment request: %+v", *anotherResponse.PaymentRequest)

	// Example 5: Cancel payment request
	log.Println("=== Cancelling Payment Request ===")
	cancelResult, err := paymentClient.CancelPaymentRequest(&model.PaymentRequestOperationRequest{
		Id: anotherResponse.PaymentRequest.Id,
	})
	if err != nil {
		log.Printf("API Error: %v", err)
	} else {
		log.Printf("Cancel result: %+v", *cancelResult.PaymentRequest)
	}

	// Example 6: Get cancelled payment request details
	log.Println("=== Getting Cancelled Payment Request Details ===")
	cancelledRequests, err := paymentClient.GetPaymentRequests(&model.GetPaymentRequestRequest{
		Id:    anotherResponse.PaymentRequest.Id,
		Limit: &limit,
	})
	if err != nil {
		log.Printf("API Error: %v", err)
	} else {
		log.Printf("Cancelled payment request: %+v", cancelledRequests)
	}
}
