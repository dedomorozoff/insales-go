package insales

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewClient(t *testing.T) {
	tests := []struct {
		name    string
		config  *Config
		wantErr bool
	}{
		{
			name: "valid config",
			config: &Config{
				AppID:       "test_app_id",
				AppSecret:   "test_app_secret",
				ShopURL:     "test-shop.myinsales.ru",
				AccessToken: "test_access_token",
			},
			wantErr: false,
		},
		{
			name:    "nil config",
			config:  nil,
			wantErr: true,
		},
		{
			name: "missing app_id",
			config: &Config{
				AppSecret:   "test_app_secret",
				ShopURL:     "test-shop.myinsales.ru",
				AccessToken: "test_access_token",
			},
			wantErr: true,
		},
		{
			name: "missing app_secret",
			config: &Config{
				AppID:       "test_app_id",
				ShopURL:     "test-shop.myinsales.ru",
				AccessToken: "test_access_token",
			},
			wantErr: true,
		},
		{
			name: "missing shop_url",
			config: &Config{
				AppID:       "test_app_id",
				AppSecret:   "test_app_secret",
				AccessToken: "test_access_token",
			},
			wantErr: true,
		},
		{
			name: "missing access_token",
			config: &Config{
				AppID:     "test_app_id",
				AppSecret: "test_app_secret",
				ShopURL:   "test-shop.myinsales.ru",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := NewClient(tt.config)
			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, client)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, client)
				assert.NotNil(t, client.Account)
				assert.NotNil(t, client.Products)
				assert.NotNil(t, client.Orders)
				assert.NotNil(t, client.Clients)
				assert.NotNil(t, client.Collections)
				assert.NotNil(t, client.Coupons)
				assert.NotNil(t, client.Files)
				assert.NotNil(t, client.Webhooks)
				assert.NotNil(t, client.Charges)
			}
		})
	}
}

func TestClientTimeout(t *testing.T) {
	config := &Config{
		AppID:       "test_app_id",
		AppSecret:   "test_app_secret",
		ShopURL:     "test-shop.myinsales.ru",
		AccessToken: "test_access_token",
		Timeout:     5 * time.Second,
	}

	client, err := NewClient(config)
	require.NoError(t, err)
	assert.Equal(t, 5*time.Second, client.httpClient.Timeout)
}

func TestClientDefaultTimeout(t *testing.T) {
	config := &Config{
		AppID:       "test_app_id",
		AppSecret:   "test_app_secret",
		ShopURL:     "test-shop.myinsales.ru",
		AccessToken: "test_access_token",
	}

	client, err := NewClient(config)
	require.NoError(t, err)
	assert.Equal(t, 30*time.Second, client.httpClient.Timeout)
}

func TestClientRequest(t *testing.T) {
	// Create a test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify authentication
		username, password, ok := r.BasicAuth()
		assert.True(t, ok)
		assert.Equal(t, "test_app_id", username)
		assert.Equal(t, "test_access_token", password)

		// Verify headers
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
		assert.Equal(t, "application/json", r.Header.Get("Accept"))

		// Set rate limit headers
		w.Header().Set("API-Usage-Limit", "5/500")

		// Return test response
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":    123,
			"title": "Test Product",
			"price": 1000.0,
		})
	}))
	defer server.Close()

	config := &Config{
		AppID:       "test_app_id",
		AppSecret:   "test_app_secret",
		ShopURL:     "test-shop.myinsales.ru",
		AccessToken: "test_access_token",
		BaseURL:     server.URL + "/",
	}

	client, err := NewClient(config)
	require.NoError(t, err)

	var result map[string]interface{}
	err = client.get(context.Background(), "products/123.json", nil, &result)
	require.NoError(t, err)

	assert.Equal(t, float64(123), result["id"])
	assert.Equal(t, "Test Product", result["title"])
	assert.Equal(t, 1000.0, result["price"])

	// Check rate limits
	limits := client.GetCallLimits()
	assert.Equal(t, 5, limits.Current)
	assert.Equal(t, 500, limits.Max)
	assert.Equal(t, 495, limits.Remaining)
}

func TestClientRequestError(t *testing.T) {
	// Create a test server that returns errors
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"error":  "Not Found",
			"errors": []string{"Product not found"},
		})
	}))
	defer server.Close()

	config := &Config{
		AppID:       "test_app_id",
		AppSecret:   "test_app_secret",
		ShopURL:     "test-shop.myinsales.ru",
		AccessToken: "test_access_token",
		BaseURL:     server.URL + "/",
	}

	client, err := NewClient(config)
	require.NoError(t, err)

	var result map[string]interface{}
	err = client.get(context.Background(), "products/999.json", nil, &result)
	require.Error(t, err)

	apiErr, ok := err.(*APIError)
	assert.True(t, ok)
	assert.Equal(t, http.StatusNotFound, apiErr.StatusCode)
	assert.Equal(t, "Not Found", apiErr.Message)
	assert.NotNil(t, apiErr.Errors)
}

func TestClientPost(t *testing.T) {
	// Create a test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)

		var body map[string]interface{}
		err := json.NewDecoder(r.Body).Decode(&body)
		assert.NoError(t, err)

		product := body["product"].(map[string]interface{})
		assert.Equal(t, "New Product", product["title"])
		assert.Equal(t, 2000.0, product["price"])

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":    456,
			"title": product["title"],
			"price": product["price"],
		})
	}))
	defer server.Close()

	config := &Config{
		AppID:       "test_app_id",
		AppSecret:   "test_app_secret",
		ShopURL:     "test-shop.myinsales.ru",
		AccessToken: "test_access_token",
		BaseURL:     server.URL + "/",
	}

	client, err := NewClient(config)
	require.NoError(t, err)

	requestBody := map[string]interface{}{
		"product": map[string]interface{}{
			"title": "New Product",
			"price": 2000.0,
		},
	}

	var result map[string]interface{}
	err = client.post(context.Background(), "products.json", requestBody, &result)
	require.NoError(t, err)

	assert.Equal(t, float64(456), result["id"])
	assert.Equal(t, "New Product", result["title"])
	assert.Equal(t, 2000.0, result["price"])
}

func TestClientPut(t *testing.T) {
	// Create a test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPut, r.Method)

		var body map[string]interface{}
		err := json.NewDecoder(r.Body).Decode(&body)
		assert.NoError(t, err)

		product := body["product"].(map[string]interface{})
		assert.Equal(t, "Updated Product", product["title"])

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":    123,
			"title": product["title"],
			"price": 1500.0,
		})
	}))
	defer server.Close()

	config := &Config{
		AppID:       "test_app_id",
		AppSecret:   "test_app_secret",
		ShopURL:     "test-shop.myinsales.ru",
		AccessToken: "test_access_token",
		BaseURL:     server.URL + "/",
	}

	client, err := NewClient(config)
	require.NoError(t, err)

	requestBody := map[string]interface{}{
		"product": map[string]interface{}{
			"title": "Updated Product",
		},
	}

	var result map[string]interface{}
	err = client.put(context.Background(), "products/123.json", requestBody, &result)
	require.NoError(t, err)

	assert.Equal(t, float64(123), result["id"])
	assert.Equal(t, "Updated Product", result["title"])
}

func TestClientDelete(t *testing.T) {
	// Create a test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodDelete, r.Method)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	config := &Config{
		AppID:       "test_app_id",
		AppSecret:   "test_app_secret",
		ShopURL:     "test-shop.myinsales.ru",
		AccessToken: "test_access_token",
		BaseURL:     server.URL + "/",
	}

	client, err := NewClient(config)
	require.NoError(t, err)

	err = client.delete(context.Background(), "products/123.json")
	assert.NoError(t, err)
}

func TestListParams(t *testing.T) {
	tests := []struct {
		name   string
		params *ListParams
		want   map[string]string
	}{
		{
			name:   "nil params",
			params: nil,
			want:   nil,
		},
		{
			name:   "empty params",
			params: &ListParams{},
			want:   map[string]string{},
		},
		{
			name: "with page and per_page",
			params: &ListParams{
				Page:    2,
				PerPage: 50,
			},
			want: map[string]string{
				"page":     "2",
				"per_page": "50",
			},
		},
		{
			name: "with filters",
			params: &ListParams{
				Page:    1,
				PerPage: 25,
				Filters: map[string]string{
					"title":     "iPhone",
					"published": "true",
				},
			},
			want: map[string]string{
				"page":      "1",
				"per_page":  "25",
				"title":     "iPhone",
				"published": "true",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.params.ToQueryParams()
			if tt.want == nil {
				assert.Nil(t, result)
			} else {
				assert.Equal(t, tt.want, result)
			}
		})
	}
}

func TestAPIError(t *testing.T) {
	tests := []struct {
		name    string
		err     *APIError
		wantMsg string
	}{
		{
			name: "simple error",
			err: &APIError{
				StatusCode: 404,
				Message:    "Not Found",
			},
			wantMsg: "InSales API Error (HTTP 404): Not Found",
		},
		{
			name: "error with details",
			err: &APIError{
				StatusCode: 422,
				Message:    "Validation Failed",
				Errors:     []string{"Title can't be blank", "Price must be greater than 0"},
			},
			wantMsg: "InSales API Error (HTTP 422): Validation Failed - [Title can't be blank Price must be greater than 0]",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.wantMsg, tt.err.Error())
		})
	}
}

func TestUpdateCallLimits(t *testing.T) {
	client, err := NewClient(&Config{
		AppID:       "test_app_id",
		AppSecret:   "test_app_secret",
		ShopURL:     "test-shop.myinsales.ru",
		AccessToken: "test_access_token",
	})
	require.NoError(t, err)

	headers := http.Header{}
	headers.Set("API-Usage-Limit", "42/500")

	client.updateCallLimits(headers)

	limits := client.GetCallLimits()
	assert.Equal(t, 42, limits.Current)
	assert.Equal(t, 500, limits.Max)
	assert.Equal(t, 458, limits.Remaining)
}

func TestContextCancellation(t *testing.T) {
	// Create a test server that delays response
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second)
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{"id": 123})
	}))
	defer server.Close()

	config := &Config{
		AppID:       "test_app_id",
		AppSecret:   "test_app_secret",
		ShopURL:     "test-shop.myinsales.ru",
		AccessToken: "test_access_token",
		BaseURL:     server.URL + "/",
	}

	client, err := NewClient(config)
	require.NoError(t, err)

	// Create context with short timeout
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	var result map[string]interface{}
	err = client.get(ctx, "products/123.json", nil, &result)
	assert.Error(t, err)
}
