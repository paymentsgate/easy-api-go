package paymentsgate

type FxCalculationRequest struct {
	CurrencyFrom     CurrencyCode `json:"currency_from"`
	CurrencyTo       CurrencyCode `json:"currency_to"`
	Amount           float64      `json:"amount"`
	Subtype          DealSubtype  `json:"subtype,omitempty"`
	CurrencyOriginal CurrencyCode `json:"currency_original,omitempty"`
	SrcAmount        *float64     `json:"src_amount,omitempty"`
}

type DealPayInRequest struct {
	Amount      float64       `json:"amount"`
	Currency    CurrencyCode  `json:"currency"`
	Country     string        `json:"country,omitempty"`
	InvoiceID   string        `json:"invoiceId,omitempty"`
	ClientID    string        `json:"clientId,omitempty"`
	BankID      string        `json:"bankId,omitempty"`
	Type        DealSubtype   `json:"type,omitempty"`
	Lang        DealLanguage  `json:"lang,omitempty"`
	SuccessURL  string        `json:"successUrl,omitempty"`
	FailURL     string        `json:"failUrl,omitempty"`
	BackURL     string        `json:"backUrl,omitempty"`
	HostToHost  *bool         `json:"hostToHost,omitempty"`
	Version     WidgetVersion `json:"version,omitempty"`
	Description string        `json:"description,omitempty"`
}

type DealPayOutRecipient struct {
	AccountOwner                string        `json:"account_owner"`
	Type                        RecipientType `json:"type"`
	AccountNumber               string        `json:"account_number,omitempty"`
	AccountIBAN                 string        `json:"account_iban,omitempty"`
	AccountPhone                string        `json:"account_phone,omitempty"`
	AccountBankID               string        `json:"account_bank_id,omitempty"`
	AccountEmail                string        `json:"account_email,omitempty"`
	AccountEWalletName          string        `json:"account_ewallet_name,omitempty"`
	AccountBIC                  string        `json:"account_bic,omitempty"`
	AccountInternalClientNumber string        `json:"account_internal_client_number,omitempty"`
}

type DealPayOutRequest struct {
	Recipient       DealPayOutRecipient       `json:"recipient"`
	Currency        CurrencyCode              `json:"currency,omitempty"`
	Amount          *float64                  `json:"amount,omitempty"`
	CurrencyTo      CurrencyCode              `json:"currencyTo,omitempty"`
	TTL             *int                      `json:"ttl,omitempty"`
	TTLUnit         TTLUnit                   `json:"ttl_unit,omitempty"`
	InvoiceID       string                    `json:"invoiceId,omitempty"`
	SrcAmount       *float64                  `json:"src_amount,omitempty"`
	ClientID        string                    `json:"clientId,omitempty"`
	FinalAmount     *float64                  `json:"finalAmount,omitempty"`
	QuoteID         string                    `json:"quoteId,omitempty"`
	BaseCurrency    PayOutBaseCalculationType `json:"baseCurrency,omitempty"`
	FeesStrategy    PayOutFeesStrategy        `json:"feesStrategy,omitempty"`
	RefundAvailable *bool                     `json:"refundAvailable,omitempty"`
	Type            DealSubtype               `json:"type,omitempty"`
}
