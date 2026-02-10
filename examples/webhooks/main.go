package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/dedomorozoff/insales-go/insales"
)

func main() {
	// Initialize the InSales client
	client, err := insales.NewClient(&insales.Config{
		AppID:       os.Getenv("INSALES_APP_ID"),
		AppSecret:   os.Getenv("INSALES_APP_SECRET"),
		ShopURL:     os.Getenv("INSALES_SHOP_URL"),
		AccessToken: os.Getenv("INSALES_ACCESS_TOKEN"),
	})
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}

	ctx := context.Background()

	// Create webhooks for different events
	webhooks := []struct {
		topic   insales.WebhookTopic
		address string
	}{
		{insales.WebhookTopicOrdersCreate, "https://your-domain.com/webhooks/orders/create"},
		{insales.WebhookTopicOrdersUpdate, "https://your-domain.com/webhooks/orders/update"},
		{insales.WebhookTopicProductsCreate, "https://your-domain.com/webhooks/products/create"},
		{insales.WebhookTopicProductsUpdate, "https://your-domain.com/webhooks/products/update"},
	}

	fmt.Println("=== Creating Webhooks ===")
	for _, wh := range webhooks {
		webhook, err := client.Webhooks.Create(ctx, &insales.WebhookCreateRequest{
			Address: wh.address,
			Topic:   string(wh.topic),
			Active:  true,
			Format:  "json",
		})
		if err != nil {
			log.Printf("Failed to create webhook for %s: %v", wh.topic, err)
			continue
		}
		fmt.Printf("Created webhook: %s -> %s (ID: %d)\n", webhook.Topic, webhook.Address, webhook.ID)
	}

	// List all webhooks
	fmt.Println("\n=== All Webhooks ===")
	allWebhooks, err := client.Webhooks.List(ctx, nil)
	if err != nil {
		log.Fatalf("Failed to list webhooks: %v", err)
	}
	for _, webhook := range allWebhooks {
		status := "active"
		if !webhook.Active {
			status = "inactive"
		}
		fmt.Printf("  - [%d] %s -> %s (%s)\n", webhook.ID, webhook.Topic, webhook.Address, status)
	}

	// Start webhook receiver server
	fmt.Println("\n=== Starting Webhook Server ===")
	fmt.Println("Server listening on :8080")
	fmt.Println("Press Ctrl+C to stop")

	http.HandleFunc("/webhooks/", handleWebhook(client))
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

// handleWebhook returns an HTTP handler for processing webhooks
func handleWebhook(client *insales.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Only accept POST requests
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// Read the request body
		body, err := io.ReadAll(r.Body)
		if err != nil {
			log.Printf("Error reading request body: %v", err)
			http.Error(w, "Bad request", http.StatusBadRequest)
			return
		}
		defer r.Body.Close()

		// Get the signature from headers
		signature := r.Header.Get("X-InSales-Signature")
		if signature == "" {
			log.Println("Warning: No signature provided")
		} else {
			// Verify the webhook signature
			if !client.Webhooks.VerifyWebhook(body, signature) {
				log.Println("Invalid webhook signature")
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}
		}

		// Get webhook topic
		topic := r.Header.Get("X-InSales-Topic")
		if topic == "" {
			// Try to extract from URL
			topic = r.URL.Path
		}

		log.Printf("Received webhook: %s", topic)

		// Parse the webhook payload
		var payload map[string]interface{}
		if err := json.Unmarshal(body, &payload); err != nil {
			log.Printf("Error parsing webhook payload: %v", err)
			http.Error(w, "Bad request", http.StatusBadRequest)
			return
		}

		// Process webhook based on topic
		switch topic {
		case string(insales.WebhookTopicOrdersCreate):
			handleOrderCreate(payload)
		case string(insales.WebhookTopicOrdersUpdate):
			handleOrderUpdate(payload)
		case string(insales.WebhookTopicOrdersPaid):
			handleOrderPaid(payload)
		case string(insales.WebhookTopicProductsCreate):
			handleProductCreate(payload)
		case string(insales.WebhookTopicProductsUpdate):
			handleProductUpdate(payload)
		case string(insales.WebhookTopicClientsCreate):
			handleClientCreate(payload)
		default:
			log.Printf("Unhandled webhook topic: %s", topic)
		}

		// Send success response
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}
}

func handleOrderCreate(payload map[string]interface{}) {
	log.Println("Processing new order creation...")
	if order, ok := payload["order"].(map[string]interface{}); ok {
		orderID := order["id"]
		orderNumber := order["number"]
		totalPrice := order["total_price"]
		log.Printf("  Order created: #%v (ID: %v) - Total: %v", orderNumber, orderID, totalPrice)
	}
}

func handleOrderUpdate(payload map[string]interface{}) {
	log.Println("Processing order update...")
	if order, ok := payload["order"].(map[string]interface{}); ok {
		orderID := order["id"]
		orderNumber := order["number"]
		status := order["payment_status"]
		log.Printf("  Order updated: #%v (ID: %v) - Status: %v", orderNumber, orderID, status)
	}
}

func handleOrderPaid(payload map[string]interface{}) {
	log.Println("Processing order payment...")
	if order, ok := payload["order"].(map[string]interface{}); ok {
		orderID := order["id"]
		orderNumber := order["number"]
		totalPrice := order["total_price"]
		log.Printf("  Order paid: #%v (ID: %v) - Amount: %v", orderNumber, orderID, totalPrice)
		// Here you could:
		// - Send confirmation email
		// - Update inventory
		// - Trigger fulfillment process
		// - Update external systems
	}
}

func handleProductCreate(payload map[string]interface{}) {
	log.Println("Processing new product creation...")
	if product, ok := payload["product"].(map[string]interface{}); ok {
		productID := product["id"]
		title := product["title"]
		price := product["price"]
		log.Printf("  Product created: %v (ID: %v) - Price: %v", title, productID, price)
	}
}

func handleProductUpdate(payload map[string]interface{}) {
	log.Println("Processing product update...")
	if product, ok := payload["product"].(map[string]interface{}); ok {
		productID := product["id"]
		title := product["title"]
		log.Printf("  Product updated: %v (ID: %v)", title, productID)
	}
}

func handleClientCreate(payload map[string]interface{}) {
	log.Println("Processing new client registration...")
	if client, ok := payload["client"].(map[string]interface{}); ok {
		clientID := client["id"]
		name := client["name"]
		email := client["email"]
		log.Printf("  Client registered: %v <%v> (ID: %v)", name, email, clientID)
		// Here you could:
		// - Send welcome email
		// - Add to mailing list
		// - Create profile in CRM
	}
}
