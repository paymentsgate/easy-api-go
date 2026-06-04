package paymentsgate

import "encoding/json"

type Currency struct {
	ID                     string  `json:"_id"`
	Type                   string  `json:"type"`
	Code                   string  `json:"code"`
	Symbol                 string  `json:"symbol"`
	Label                  string  `json:"label"`
	Decimal                float64 `json:"decimal"`
	Logo                   string  `json:"logo,omitempty"`
	TokenType              string  `json:"tokenType,omitempty"`
	BlockchainSymbol       string  `json:"blockchainSymbol,omitempty"`
	BlockchainMetaAlias    string  `json:"blockchainMetaAlias,omitempty"`
	IsNative               *bool   `json:"isNative,omitempty"`
	TokenAddress           string  `json:"tokenAddress,omitempty"`
	AddressExplorerURL     string  `json:"addressExplorerUrl,omitempty"`
	TransactionExplorerURL string  `json:"transactionExplorerUrl,omitempty"`
	CountryName            string  `json:"countryName,omitempty"`
	CountryCode            string  `json:"countryCode,omitempty"`
}

type WalletAsset struct {
	Currency  Currency `json:"currency"`
	Total     float64  `json:"total"`
	Pending   float64  `json:"pending"`
	Available float64  `json:"available"`
	PendingIn *float64 `json:"pendingIn,omitempty"`
}

type WalletResponse struct {
	Assets []WalletAsset `json:"assets"`
}

type BankLogo struct {
	Short string `json:"short"`
	Full  string `json:"full"`
	Alt1  string `json:"alt1,omitempty"`
	Alt2  string `json:"alt2,omitempty"`
}

type Bank struct {
	ID                      string   `json:"_id,omitempty"`
	Name                    string   `json:"name"`
	Title                   string   `json:"title,omitempty"`
	TitleEn                 string   `json:"title_en,omitempty"`
	Alias                   string   `json:"alias,omitempty"`
	Logo                    BankLogo `json:"logo"`
	Currency                string   `json:"currency"`
	CurrencyID              string   `json:"currencyId"`
	Type                    string   `json:"type"`
	SupportedPaymentSystems []string `json:"supportedPaymentSystems"`
	Country                 string   `json:"country"`
	AutomationAvailable     *bool    `json:"automationAvailable,omitempty"`
	Enabled                 bool     `json:"enabled"`
	IsTopBank               bool     `json:"isTopBank"`
	TagColor                string   `json:"tagColor,omitempty"`
	FPSID                   string   `json:"fpsId,omitempty"`
	TID                     string   `json:"tid,omitempty"`
	URL                     string   `json:"url,omitempty"`
	TextColor               string   `json:"textColor,omitempty"`
	IsAnyBank               *bool    `json:"isAnyBank,omitempty"`
}

type BanksResponse struct {
	Rows []Bank `json:"rows"`
}

type FxQuote struct {
	CurrencyFrom string  `json:"currencyFrom"`
	CurrencyTo   string  `json:"currencyTo"`
	Pair         string  `json:"pair"`
	Rate         float64 `json:"rate"`
}

type FxCalculationResponse struct {
	ID              string    `json:"id"`
	FinalAmount     float64   `json:"finalAmount"`
	Direction       string    `json:"direction"`
	FullRate        float64   `json:"fullRate"`
	FullRateReverse float64   `json:"fullRateReverse"`
	Fees            float64   `json:"fees"`
	FeesPercent     float64   `json:"fees_percent"`
	Quotes          []FxQuote `json:"quotes"`
	ExpiredAt       string    `json:"expiredAt,omitempty"`
}

type DealAmounts struct {
	Crypto  float64 `json:"crypto"`
	Fiat    float64 `json:"fiat"`
	FiatNet float64 `json:"fiat_net"`
}

type DealMetadata struct {
	InvoiceID  string   `json:"invoiceId,omitempty"`
	ClientID   string   `json:"clientId,omitempty"`
	FiatAmount *float64 `json:"fiatAmount,omitempty"`
}

type DealStatus struct {
	Name      DealStatusName `json:"name"`
	CreatedAt string         `json:"createdAt,omitempty"`
	UpdatedAt string         `json:"updatedAt,omitempty"`
	Reason    string         `json:"reason,omitempty"`
}

func (s *DealStatus) UnmarshalJSON(data []byte) error {
	var name string
	if err := json.Unmarshal(data, &name); err == nil {
		s.Name = DealStatusName(name)
		s.CreatedAt = ""
		s.UpdatedAt = ""
		s.Reason = ""
		return nil
	}

	type alias DealStatus
	var payload alias
	if err := json.Unmarshal(data, &payload); err != nil {
		return err
	}

	*s = DealStatus(payload)
	return nil
}

type Deal struct {
	ID           string       `json:"_id"`
	MerchantID   string       `json:"merchantId"`
	OrderID      string       `json:"orderId"`
	ProjectID    string       `json:"projectId"`
	CurrencyFrom Currency     `json:"currencyFrom"`
	CurrencyTo   Currency     `json:"currencyTo"`
	ExchangePair string       `json:"exchangePair"`
	Direction    string       `json:"direction"`
	Amount       float64      `json:"amount"`
	Status       DealStatus   `json:"status"`
	ReceiptURLs  []string     `json:"receiptUrls"`
	Amounts      DealAmounts  `json:"amounts"`
	Metadata     DealMetadata `json:"metadata"`
	Reason       string       `json:"reason,omitempty"`
	Subtype      string       `json:"subtype,omitempty"`
}

type CreatePayInResponse struct {
	ID             string     `json:"id"`
	Status         DealStatus `json:"status"`
	URL            string     `json:"url,omitempty"`
	DeepLink       string     `json:"deeplink,omitempty"`
	Type           string     `json:"type,omitempty"`
	Subtype        string     `json:"subtype,omitempty"`
	M10            string     `json:"m10,omitempty"`
	Cardholder     string     `json:"cardholder,omitempty"`
	Account        string     `json:"account,omitempty"`
	BankID         string     `json:"bankId,omitempty"`
	AccountSubType string     `json:"accountSubType,omitempty"`
	DeepLinkInfo   any        `json:"deepLinkInfo,omitempty"`
	Credentials    any        `json:"credentials,omitempty"`
}

type CreatePayOutResponse struct {
	ID     string         `json:"id"`
	Status DealStatusName `json:"status"`
}

func (r *CreatePayInResponse) UnmarshalJSON(data []byte) error {
	type alias CreatePayInResponse
	var payload struct {
		alias
		LegacyID string `json:"_id"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return err
	}
	*r = CreatePayInResponse(payload.alias)
	if r.ID == "" {
		r.ID = payload.LegacyID
	}
	return nil
}

func (r *CreatePayOutResponse) UnmarshalJSON(data []byte) error {
	type alias CreatePayOutResponse
	var payload struct {
		alias
		LegacyID string `json:"_id"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return err
	}
	*r = CreatePayOutResponse(payload.alias)
	if r.ID == "" {
		r.ID = payload.LegacyID
	}
	return nil
}

type APIError struct {
	StatusCode int
	Message    string
	Details    map[string]any
}

func (e *APIError) Error() string {
	return e.Message
}
