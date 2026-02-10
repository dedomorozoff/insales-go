package insales

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"
)

// Client represents the InSales API client
type Client struct {
	config     *Config
	httpClient *http.Client
	baseURL    *url.URL

	// API rate limit tracking
	callLimits CallLimits
	limitsLock sync.RWMutex

	// Resources
	Account     *AccountResource
	Products    *ProductsResource
	Orders      *OrdersResource
	Clients     *ClientsResource
	Collections *CollectionsResource
	Coupons     *CouponsResource
	Files       *FilesResource
	Webhooks    *WebhooksResource
	Charges     *ChargesResource
}

// Config holds the configuration for the InSales client
type Config struct {
	AppID       string
	AppSecret   string
	ShopURL     string
	AccessToken string
	Timeout     time.Duration
	BaseURL     string
	HTTPClient  *http.Client
	Debug       bool
}

// CallLimits represents API rate limit information
type CallLimits struct {
	Current   int
	Max       int
	Remaining int
}

// APIError represents an error returned by the InSales API
type APIError struct {
	StatusCode int
	Message    string
	Errors     interface{}
	Response   *http.Response
}

func (e *APIError) Error() string {
	if e.Errors != nil {
		return fmt.Sprintf("InSales API Error (HTTP %d): %s - %v", e.StatusCode, e.Message, e.Errors)
	}
	return fmt.Sprintf("InSales API Error (HTTP %d): %s", e.StatusCode, e.Message)
}

// NewClient creates a new InSales API client
func NewClient(config *Config) (*Client, error) {
	if err := validateConfig(config); err != nil {
		return nil, err
	}

	// Set defaults
	if config.Timeout == 0 {
		config.Timeout = 30 * time.Second
	}

	// Create HTTP client
	httpClient := config.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{
			Timeout: config.Timeout,
		}
	}

	// Parse base URL
	baseURLStr := config.BaseURL
	if baseURLStr == "" {
		baseURLStr = fmt.Sprintf("https://%s/admin/", config.ShopURL)
	}

	baseURL, err := url.Parse(baseURLStr)
	if err != nil {
		return nil, fmt.Errorf("invalid base URL: %w", err)
	}

	client := &Client{
		config:     config,
		httpClient: httpClient,
		baseURL:    baseURL,
	}

	// Initialize resources
	client.Account = &AccountResource{client: client}
	client.Products = &ProductsResource{client: client}
	client.Orders = &OrdersResource{client: client}
	client.Clients = &ClientsResource{client: client}
	client.Collections = &CollectionsResource{client: client}
	client.Coupons = &CouponsResource{client: client}
	client.Files = &FilesResource{client: client}
	client.Webhooks = &WebhooksResource{client: client}
	client.Charges = &ChargesResource{client: client}

	return client, nil
}

// validateConfig validates the client configuration
func validateConfig(config *Config) error {
	if config == nil {
		return fmt.Errorf("config is required")
	}
	if config.AppID == "" {
		return fmt.Errorf("AppID is required")
	}
	if config.AppSecret == "" {
		return fmt.Errorf("AppSecret is required")
	}
	if config.ShopURL == "" {
		return fmt.Errorf("ShopURL is required")
	}
	if config.AccessToken == "" {
		return fmt.Errorf("AccessToken is required")
	}
	return nil
}

// request performs an HTTP request to the InSales API
func (c *Client) request(ctx context.Context, method, endpoint string, body interface{}, result interface{}) error {
	// Build URL
	u, err := c.baseURL.Parse(endpoint)
	if err != nil {
		return fmt.Errorf("failed to parse endpoint: %w", err)
	}

	// Encode body if present
	var bodyReader io.Reader
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("failed to marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(jsonBody)

		if c.config.Debug {
			fmt.Printf("[DEBUG] Request body: %s\n", string(jsonBody))
		}
	}

	// Create request
	req, err := http.NewRequestWithContext(ctx, method, u.String(), bodyReader)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	// Set basic auth
	req.SetBasicAuth(c.config.AppID, c.config.AccessToken)

	if c.config.Debug {
		fmt.Printf("[DEBUG] %s %s\n", method, u.String())
	}

	// Perform request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	// Update call limits
	c.updateCallLimits(resp.Header)

	// Read response body
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response body: %w", err)
	}

	if c.config.Debug {
		fmt.Printf("[DEBUG] Response status: %d\n", resp.StatusCode)
		fmt.Printf("[DEBUG] Response body: %s\n", string(respBody))
	}

	// Check for errors
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return c.handleErrorResponse(resp, respBody)
	}

	// Decode response if result is provided
	if result != nil && len(respBody) > 0 {
		if err := json.Unmarshal(respBody, result); err != nil {
			return fmt.Errorf("failed to unmarshal response: %w", err)
		}
	}

	return nil
}

// updateCallLimits updates the API rate limit information from response headers
func (c *Client) updateCallLimits(headers http.Header) {
	limitHeader := headers.Get("API-Usage-Limit")
	if limitHeader == "" {
		return
	}

	// Parse format: "current/max"
	var current, max int
	if _, err := fmt.Sscanf(limitHeader, "%d/%d", &current, &max); err == nil {
		c.limitsLock.Lock()
		c.callLimits = CallLimits{
			Current:   current,
			Max:       max,
			Remaining: max - current,
		}
		c.limitsLock.Unlock()
	}
}

// handleErrorResponse handles API error responses
func (c *Client) handleErrorResponse(resp *http.Response, body []byte) error {
	apiErr := &APIError{
		StatusCode: resp.StatusCode,
		Message:    resp.Status,
		Response:   resp,
	}

	// Try to parse error response
	if len(body) > 0 {
		var errResp struct {
			Error  string      `json:"error"`
			Errors interface{} `json:"errors"`
		}
		if err := json.Unmarshal(body, &errResp); err == nil {
			if errResp.Error != "" {
				apiErr.Message = errResp.Error
			}
			if errResp.Errors != nil {
				apiErr.Errors = errResp.Errors
			}
		}
	}

	return apiErr
}

// GetCallLimits returns the current API rate limit information
func (c *Client) GetCallLimits() CallLimits {
	c.limitsLock.RLock()
	defer c.limitsLock.RUnlock()
	return c.callLimits
}

// get performs a GET request
func (c *Client) get(ctx context.Context, endpoint string, params map[string]string, result interface{}) error {
	// Add query parameters
	if len(params) > 0 {
		u, err := url.Parse(endpoint)
		if err != nil {
			return err
		}
		q := u.Query()
		for key, value := range params {
			q.Set(key, value)
		}
		u.RawQuery = q.Encode()
		endpoint = u.String()
	}

	return c.request(ctx, http.MethodGet, endpoint, nil, result)
}

// post performs a POST request
func (c *Client) post(ctx context.Context, endpoint string, body interface{}, result interface{}) error {
	return c.request(ctx, http.MethodPost, endpoint, body, result)
}

// put performs a PUT request
func (c *Client) put(ctx context.Context, endpoint string, body interface{}, result interface{}) error {
	return c.request(ctx, http.MethodPut, endpoint, body, result)
}

// delete performs a DELETE request
func (c *Client) delete(ctx context.Context, endpoint string) error {
	return c.request(ctx, http.MethodDelete, endpoint, nil, nil)
}

// ListParams represents common list request parameters
type ListParams struct {
	Page    int
	PerPage int
	Filters map[string]string
}

// ToQueryParams converts ListParams to query parameters map
func (p *ListParams) ToQueryParams() map[string]string {
	if p == nil {
		return nil
	}

	params := make(map[string]string)

	if p.Page > 0 {
		params["page"] = strconv.Itoa(p.Page)
	}
	if p.PerPage > 0 {
		params["per_page"] = strconv.Itoa(p.PerPage)
	}

	// Add filters
	for key, value := range p.Filters {
		params[key] = value
	}

	return params
}
