package paymentsgate

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

type Config struct {
	Endpoint        string
	APIKey          string
	CredentialsPath string
	Timeout         time.Duration
}

type Client struct {
	endpoint   string
	apiKey     string
	httpClient *http.Client
}

func NewClient(config Config) *Client {
	credentials := loadCredentials(config.CredentialsPath)
	timeout := config.Timeout
	if timeout == 0 {
		timeout = 20 * time.Second
	}

	apiKey := config.APIKey
	if apiKey == "" {
		apiKey, _ = credentials["api_key"].(string)
	}

	if apiKey == "" {
		panic("APIKey is required or should be provided via CredentialsPath")
	}

	return &Client{
		endpoint:   strings.TrimRight(config.Endpoint, "/"),
		apiKey:     apiKey,
		httpClient: &http.Client{Timeout: timeout},
	}
}

func (c *Client) GetWallet(ctx context.Context) (*WalletResponse, error) {
	var response WalletResponse
	err := c.request(ctx, http.MethodGet, "/wallet", nil, nil, nil, &response)
	return &response, err
}

func (c *Client) GetBanks(ctx context.Context, search, tag string) (*BanksResponse, error) {
	query := map[string]any{}
	if search != "" {
		query["search"] = search
	}
	if tag != "" {
		query["tag"] = tag
	}

	var response BanksResponse
	err := c.request(ctx, http.MethodGet, "/banks", query, nil, nil, &response)
	return &response, err
}

func (c *Client) GetDeal(ctx context.Context, dealID string) (*Deal, error) {
	var response Deal
	err := c.request(ctx, http.MethodGet, "/deals/"+url.PathEscape(dealID), nil, nil, nil, &response)
	return &response, err
}

func (c *Client) CreatePayIn(ctx context.Context, payload any) (*CreatePayInResponse, error) {
	var response CreatePayInResponse
	err := c.request(ctx, http.MethodPost, "/deals/payin", nil, payload, nil, &response)
	return &response, err
}

func (c *Client) CreatePayOut(ctx context.Context, payload any) (*CreatePayOutResponse, error) {
	var response CreatePayOutResponse
	err := c.request(ctx, http.MethodPost, "/deals/payout", nil, payload, nil, &response)
	return &response, err
}

func (c *Client) CalculateFXGet(ctx context.Context, params any) (*FxCalculationResponse, error) {
	var response FxCalculationResponse
	err := c.request(ctx, http.MethodGet, "/fx/calculatenew", params, nil, nil, &response)
	return &response, err
}

func (c *Client) CalculateFXPost(ctx context.Context, payload any) (*FxCalculationResponse, error) {
	var response FxCalculationResponse
	err := c.request(ctx, http.MethodPost, "/fx/calculatenew", nil, payload, nil, &response)
	return &response, err
}

func (c *Client) request(
	ctx context.Context,
	method string,
	path string,
	query any,
	body any,
	headers map[string]string,
	target any,
) error {
	requestURL := c.endpoint + path
	queryValues, err := normalizeJSONPayload(query)
	if err != nil {
		return err
	}
	if len(queryValues) > 0 {
		values := url.Values{}
		for key, value := range queryValues {
			if value != nil {
				values.Set(key, fmt.Sprint(value))
			}
		}
		encoded := values.Encode()
		if encoded != "" {
			requestURL += "?" + encoded
		}
	}

	var payload io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return err
		}
		payload = bytes.NewReader(data)
	}

	request, err := http.NewRequestWithContext(ctx, method, requestURL, payload)
	if err != nil {
		return err
	}

	request.Header.Set("Accept", "application/json")
	request.Header.Set("Authorization", "Bearer "+c.apiKey)
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	for key, value := range headers {
		request.Header.Set(key, value)
	}

	response, err := c.httpClient.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	raw, err := io.ReadAll(response.Body)
	if err != nil {
		return err
	}

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		details := map[string]any{}
		_ = json.Unmarshal(raw, &details)
		message, _ := details["message"].(string)
		if message == "" {
			message = response.Status
		}
		return &APIError{
			StatusCode: response.StatusCode,
			Message:    message,
			Details:    details,
		}
	}

	if len(raw) == 0 {
		return nil
	}

	return json.Unmarshal(raw, target)
}

func normalizeJSONPayload(value any) (map[string]any, error) {
	if value == nil {
		return nil, nil
	}

	if payload, ok := value.(map[string]any); ok {
		return payload, nil
	}

	raw, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	if string(raw) == "null" {
		return nil, nil
	}

	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, err
	}

	return payload, nil
}

func loadCredentials(path string) map[string]any {
	if path == "" {
		return map[string]any{}
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}

	data := map[string]any{}
	if err := json.Unmarshal(raw, &data); err != nil {
		panic(err)
	}

	return data
}
