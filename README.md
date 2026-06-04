# Payments Gate Easy Go Client

This is a Go SDK for PaymentsGate Easy API

## Features

- Get wallet
- Get banks list
- Payin orders
- Payout orders
- Quotes (pre-payout quote calculate)

## Installation

```bash
go get github.com/paymentsgate/easy-api-go
```

## Usage

```go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	paymentsgate "github.com/paymentsgate/easy-api-go"
)

func main() {
	client := paymentsgate.NewClient(paymentsgate.Config{
		Endpoint:        "https://api.example.com",
		CredentialsPath: "./examples/credentials.example.json",
	})

	banks, err := client.GetBanks(context.Background(), "", string(paymentsgate.DealSubtypeSBP))
	if err != nil {
		log.Fatal(err)
	}

	payin, err := client.CreatePayIn(context.Background(), paymentsgate.DealPayInRequest{
		Amount:    100,
		Currency:  paymentsgate.CurrencyKZT,
		InvoiceID: fmt.Sprintf("INV-%d", time.Now().Unix()),
		ClientID:  fmt.Sprintf("CLIENT-%d", time.Now().Unix()),
		Type:      paymentsgate.DealSubtypeP2P,
		Lang:      paymentsgate.DealLanguageRU,
	})
	if err != nil {
		log.Fatal(err)
	}

	quote, err := client.CalculateFXPost(context.Background(), paymentsgate.FxCalculationRequest{
		CurrencyFrom: paymentsgate.CurrencyUSDT,
		CurrencyTo:   paymentsgate.CurrencyKZT,
		Amount:       100,
		Subtype:      paymentsgate.DealSubtypeP2P,
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("%+v\n%+v\n%+v\n", banks, payin, quote)
}
```

## Methods

- `GetWallet(ctx)`
- `GetBanks(ctx, search, tag)`
- `GetDeal(ctx, dealID)`
- `CreatePayIn(ctx, payload)`
- `CreatePayOut(ctx, payload)`
- `CalculateFXGet(ctx, params)`
- `CalculateFXPost(ctx, payload)`

`payload` and `params` can be either `map[string]any` or typed DTO structs.

## Errors

All request failures return `*APIError`.

Available fields:

- `StatusCode`
- `Message`
- `Details`

Example:

```go
result, err := client.GetWallet(context.Background())
if err != nil {
	if apiErr, ok := err.(*paymentsgate.APIError); ok {
		log.Printf("API error: %s (HTTP %d)", apiErr.Message, apiErr.StatusCode)
		log.Printf("details: %#v", apiErr.Details)
		return
	}

	log.Fatal(err)
}

_ = result
```

## Enums and DTOs

Available enum-like exports:

- `CurrencyCode`
- `DealSubtype`
- `DealStatusName`
- `DealDirection`
- `DealLanguage`
- `RecipientType`
- `BankType`
- `BankPaymentSystem`
- `TTLUnit`
- `WidgetVersion`
- `PayOutBaseCalculationType`
- `PayOutFeesStrategy`

Available DTOs:

- `FxCalculationRequest`
- `DealPayInRequest`
- `DealPayOutRecipient`
- `DealPayOutRequest`

Examples of value constants:

- `CurrencyKZT`
- `CurrencyUSDT`
- `DealSubtypeP2P`
- `DealSubtypeSBP`
- `DealLanguageRU`
- `RecipientTypeCard`
- `TTLUnitMin`
- `WidgetVersionRedirect`

## Examples

Ready-to-run examples are available in:

- `examples/config/config.go`
- `examples/credentials.example.json`
- `examples/create_payin/main.go`
- `examples/get_quote/main.go`

Run them from the module directory:

```bash
go run ./examples/create_payin
go run ./examples/get_quote
```

## Available currencies

```text
USDT EUR USD TRY CNY JPY GEL AZN INR AED KZT UZS TJS EGP PKR IDR BDT GBP RUB
THB KGS PHP ZAR ARS GHS KES NGN AMD BYN TRX ETH XOF CAD AFN ALL AUD BAM BGN
BHD BIF BND BOB BRL BWP BZD CDF CHF CLP COP CRC CVE CZK DJF DKK DOP DZD EEK
ERN ETB GNF GTQ HKD HNL HRK HUF ILS IQD IRR ISK JMD JOD KHR KMF KRW KWD LBP
LKR LTL LVL LYD MAD MDL MGA MKD MMK MNT MOP MUR MXN MYR MZN NAD NIO NOK NPR
NZD OMR PAB PEN PLN PYG QAR RON RSD RWF SAR SDG SEK SGD SOS SYP TND TOP TTD
TWD TZS UAH UGX UYU VEF VND YER ZMK
```

## Available payment methods

```text
p2p
c2c
m10
mpay
sbp
sbpqr
iban
upi
imps
spei
pix
rps
ibps
bizum
rkgs
kgsphone
krungthainext
sber
kztphone
bkash
nagad
alipay
accountegp
accountphp
sberqr
maya
gcash
banktransferphp
banktransferars
phonepe
freecharge
instapay
instapayqr
vodafonecash
orangecash
razn
rtjs
skzt
scny
vtbcny
sgel
seur
stry
sthb
sberpay
sberpay_s
tpay
opay
moniepoint
palmpay
wave
orangemoney
orangemoneyjod
moovmoney
rtjscard
ruzs
amobile
payid
baridi
multiwidget
banktransfermad
cih
cashplus
elqr
odengi
banktransferdop
sinpemovil
tryqr
bsb
banktransfermnt
stcpay
upiqr
ifsc
tjsbank
sortgbp
unionpay
ecomazn
ecomrub
banktransferthb
banktransferzar
dcecomusd
dcecomeur
benefitpay
cliq
papara
blik
promptpayqr
applepay
ideal
napas
vndqr
inrqr
egpqr
oneclick
thaiqr
mobilecom
banktransferuyu
banktransferngn
mpesa
airtel
equitel
fib
```
