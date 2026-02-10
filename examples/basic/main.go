package main

import (
	"context"
	"fmt"
	"log"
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
		Debug:       true, // Enable debug mode to see API requests
	})
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}

	ctx := context.Background()

	// Get account information
	fmt.Println("=== Account Information ===")
	account, err := client.Account.Get(ctx)
	if err != nil {
		log.Fatalf("Failed to get account: %v", err)
	}
	fmt.Printf("Shop: %s\n", account.Title)
	fmt.Printf("Domain: %s\n", account.Domain)
	fmt.Printf("Email: %s\n", account.Email)
	fmt.Printf("Currency: %s\n", account.Currency)
	fmt.Printf("Products Count: %d\n", account.ProductsCount)
	fmt.Printf("Orders Count: %d\n", account.OrdersCount)
	fmt.Printf("Clients Count: %d\n\n", account.ClientsCount)

	// Get list of products
	fmt.Println("=== Products ===")
	products, err := client.Products.List(ctx, &insales.ListParams{
		Page:    1,
		PerPage: 5,
	})
	if err != nil {
		log.Fatalf("Failed to get products: %v", err)
	}
	fmt.Printf("Found %d products:\n", len(products))
	for _, product := range products {
		fmt.Printf("  - [%d] %s - %.2f %s\n", product.ID, product.Title, product.Price, account.Currency)
	}
	fmt.Println()

	// Get list of orders
	fmt.Println("=== Recent Orders ===")
	orders, err := client.Orders.List(ctx, &insales.ListParams{
		Page:    1,
		PerPage: 5,
	})
	if err != nil {
		log.Fatalf("Failed to get orders: %v", err)
	}
	fmt.Printf("Found %d orders:\n", len(orders))
	for _, order := range orders {
		fmt.Printf("  - Order #%s - %.2f %s - Status: %s\n",
			order.Number, order.TotalPrice, order.Currency, order.PaymentStatus)
	}
	fmt.Println()

	// Get list of clients
	fmt.Println("=== Clients ===")
	clients, err := client.Clients.List(ctx, &insales.ListParams{
		Page:    1,
		PerPage: 5,
	})
	if err != nil {
		log.Fatalf("Failed to get clients: %v", err)
	}
	fmt.Printf("Found %d clients:\n", len(clients))
	for _, c := range clients {
		fmt.Printf("  - [%d] %s - %s - Orders: %d\n",
			c.ID, c.Name, c.Email, c.OrdersCount)
	}
	fmt.Println()

	// Check API call limits
	limits := client.GetCallLimits()
	if limits.Max > 0 {
		fmt.Printf("=== API Rate Limits ===\n")
		fmt.Printf("API Calls: %d/%d (remaining: %d)\n",
			limits.Current, limits.Max, limits.Remaining)
	}
}
