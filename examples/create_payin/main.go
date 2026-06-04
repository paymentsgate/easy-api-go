package main

import (
	"context"
	"fmt"
	"log"
	"time"

	paymentsgate "github.com/paymentsgate/easy-api-go"
	"github.com/paymentsgate/easy-api-go/examples/config"
)

func main() {
	client := paymentsgate.NewClient(paymentsgate.Config{
		Endpoint:        config.Endpoint,
		CredentialsPath: config.CredentialsPath(),
	})

	result, err := client.CreatePayIn(context.Background(), paymentsgate.DealPayInRequest{
		Amount:     1500,
		Currency:   paymentsgate.CurrencyKZT,
		InvoiceID:  fmt.Sprintf("INV-%d", time.Now().Unix()),
		ClientID:   fmt.Sprintf("CLIENT-%d", time.Now().Unix()),
		Type:       paymentsgate.DealSubtypeP2P,
		Lang:       paymentsgate.DealLanguageRU,
		SuccessURL: "https://example.com/success",
		FailURL:    "https://example.com/fail",
		BackURL:    "https://example.com/back",
	})
	if err != nil {
		if apiErr, ok := err.(*paymentsgate.APIError); ok {
			log.Printf("API error: %s (HTTP %d)", apiErr.Message, apiErr.StatusCode)
			if len(apiErr.Details) > 0 {
				log.Printf("details: %#v", apiErr.Details)
			}
			return
		}
		log.Fatalf("system error: %v", err)
	}

	fmt.Printf("%+v\n", result)
}
