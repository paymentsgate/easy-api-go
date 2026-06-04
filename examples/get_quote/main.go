package main

import (
	"context"
	"fmt"
	"log"

	paymentsgate "github.com/paymentsgate/easy-api-go"
	"github.com/paymentsgate/easy-api-go/examples/config"
)

func main() {
	client := paymentsgate.NewClient(paymentsgate.Config{
		Endpoint:        config.Endpoint,
		CredentialsPath: config.CredentialsPath(),
	})

	srcAmount := 100.0
	result, err := client.CalculateFXPost(context.Background(), paymentsgate.FxCalculationRequest{
		CurrencyFrom:     paymentsgate.CurrencyUSDT,
		CurrencyTo:       paymentsgate.CurrencyKZT,
		Amount:           1500,
		Subtype:          paymentsgate.DealSubtypeP2P,
		CurrencyOriginal: paymentsgate.CurrencyUSDT,
		SrcAmount:        &srcAmount,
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
