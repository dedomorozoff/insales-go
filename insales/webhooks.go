package insales

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"time"
)

// WebhooksResource handles operations related to webhooks
type WebhooksResource struct {
	client *Client
}

// Webhook represents an InSales webhook
type Webhook struct {
	ID        int       `json:"id"`
	Address   string    `json:"address"`
	Topic     string    `json:"topic"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Format    string    `json:"format"`
}

// WebhookCreateRequest represents a request to create a webhook
type WebhookCreateRequest struct {
	Address string `json:"address"`
	Topic   string `json:"topic"`
	Active  bool   `json:"active,omitempty"`
	Format  string `json:"format,omitempty"`
}

// WebhookUpdateRequest represents a request to update a webhook
type WebhookUpdateRequest struct {
	Address *string `json:"address,omitempty"`
	Topic   *string `json:"topic,omitempty"`
	Active  *bool   `json:"active,omitempty"`
	Format  *string `json:"format,omitempty"`
}

// WebhookTopic represents available webhook topics
type WebhookTopic string

const (
	// Order webhooks
	WebhookTopicOrdersCreate    WebhookTopic = "orders/create"
	WebhookTopicOrdersUpdate    WebhookTopic = "orders/update"
	WebhookTopicOrdersPaid      WebhookTopic = "orders/paid"
	WebhookTopicOrdersCancelled WebhookTopic = "orders/cancelled"
	WebhookTopicOrdersFulfilled WebhookTopic = "orders/fulfilled"
	WebhookTopicOrdersDestroy   WebhookTopic = "orders/destroy"

	// Product webhooks
	WebhookTopicProductsCreate  WebhookTopic = "products/create"
	WebhookTopicProductsUpdate  WebhookTopic = "products/update"
	WebhookTopicProductsDestroy WebhookTopic = "products/destroy"

	// Client webhooks
	WebhookTopicClientsCreate  WebhookTopic = "clients/create"
	WebhookTopicClientsUpdate  WebhookTopic = "clients/update"
	WebhookTopicClientsDestroy WebhookTopic = "clients/destroy"

	// Collection webhooks
	WebhookTopicCollectionsCreate  WebhookTopic = "collections/create"
	WebhookTopicCollectionsUpdate  WebhookTopic = "collections/update"
	WebhookTopicCollectionsDestroy WebhookTopic = "collections/destroy"

	// Cart webhooks
	WebhookTopicCartsCreate WebhookTopic = "carts/create"
	WebhookTopicCartsUpdate WebhookTopic = "carts/update"

	// Application webhooks
	WebhookTopicAppUninstalled WebhookTopic = "app/uninstalled"
)

// List retrieves a list of webhooks
func (r *WebhooksResource) List(ctx context.Context, params *ListParams) ([]Webhook, error) {
	var webhooks []Webhook
	queryParams := params.ToQueryParams()
	err := r.client.get(ctx, "webhooks.json", queryParams, &webhooks)
	if err != nil {
		return nil, err
	}
	return webhooks, nil
}

// Get retrieves a single webhook by ID
func (r *WebhooksResource) Get(ctx context.Context, id int) (*Webhook, error) {
	var webhook Webhook
	endpoint := fmt.Sprintf("webhooks/%d.json", id)
	err := r.client.get(ctx, endpoint, nil, &webhook)
	if err != nil {
		return nil, err
	}
	return &webhook, nil
}

// Create creates a new webhook
func (r *WebhooksResource) Create(ctx context.Context, req *WebhookCreateRequest) (*Webhook, error) {
	var webhook Webhook
	err := r.client.post(ctx, "webhooks.json", map[string]interface{}{"webhook": req}, &webhook)
	if err != nil {
		return nil, err
	}
	return &webhook, nil
}

// Update updates an existing webhook
func (r *WebhooksResource) Update(ctx context.Context, id int, req *WebhookUpdateRequest) (*Webhook, error) {
	var webhook Webhook
	endpoint := fmt.Sprintf("webhooks/%d.json", id)
	err := r.client.put(ctx, endpoint, map[string]interface{}{"webhook": req}, &webhook)
	if err != nil {
		return nil, err
	}
	return &webhook, nil
}

// Delete deletes a webhook
func (r *WebhooksResource) Delete(ctx context.Context, id int) error {
	endpoint := fmt.Sprintf("webhooks/%d.json", id)
	return r.client.delete(ctx, endpoint)
}

// GetTopics returns a list of all available webhook topics
func (r *WebhooksResource) GetTopics() []WebhookTopic {
	return []WebhookTopic{
		// Orders
		WebhookTopicOrdersCreate,
		WebhookTopicOrdersUpdate,
		WebhookTopicOrdersPaid,
		WebhookTopicOrdersCancelled,
		WebhookTopicOrdersFulfilled,
		WebhookTopicOrdersDestroy,

		// Products
		WebhookTopicProductsCreate,
		WebhookTopicProductsUpdate,
		WebhookTopicProductsDestroy,

		// Clients
		WebhookTopicClientsCreate,
		WebhookTopicClientsUpdate,
		WebhookTopicClientsDestroy,

		// Collections
		WebhookTopicCollectionsCreate,
		WebhookTopicCollectionsUpdate,
		WebhookTopicCollectionsDestroy,

		// Carts
		WebhookTopicCartsCreate,
		WebhookTopicCartsUpdate,

		// Application
		WebhookTopicAppUninstalled,
	}
}

// VerifySignature verifies the HMAC signature of a webhook request
// data is the raw request body, signature is the X-InSales-Signature header value
func (r *WebhooksResource) VerifySignature(data []byte, signature string, secret string) bool {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(data)
	expectedSignature := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(signature), []byte(expectedSignature))
}

// VerifyWebhook is a convenience method that verifies webhook signature using client's app secret
func (r *WebhooksResource) VerifyWebhook(data []byte, signature string) bool {
	return r.VerifySignature(data, signature, r.client.config.AppSecret)
}
