# Getting Started with InSales Go SDK

This guide will help you get started with the InSales Go SDK for interacting with the InSales API.

## Table of Contents

- [Installation](#installation)
- [Configuration](#configuration)
- [Basic Usage](#basic-usage)
- [Authentication](#authentication)
- [Making Your First Request](#making-your-first-request)
- [Error Handling](#error-handling)
- [Best Practices](#best-practices)

## Installation

To install the InSales Go SDK, use `go get`:

```bash
go get github.com/dedomorozoff/insales-go
```

Then import it in your Go code:

```go
import "github.com/dedomorozoff/insales-go/insales"
```

## Configuration

Before you can use the SDK, you need to configure it with your InSales credentials. You'll need:

- **App ID**: Your application's ID
- **App Secret**: Your application's secret key
- **Shop URL**: Your InSales shop URL (e.g., `your-shop.myinsales.ru`)
- **Access Token**: The OAuth access token for your shop

### Environment Variables

It's recommended to store sensitive credentials in environment variables:

```bash
export INSALES_APP_ID="your_app_id"
export INSALES_APP_SECRET="your_app_secret"
export INSALES_SHOP_URL="your-shop.myinsales.ru"
export INSALES_ACCESS_TOKEN="your_access_token"
```

### Creating a Client

```go
package main

import (
    "context"
    "log"
    "os"

    "github.com/dedomorozoff/insales-go/insales"
)

func main() {
    client, err := insales.NewClient(&insales.Config{
        AppID:       os.Getenv("INSALES_APP_ID"),
        AppSecret:   os.Getenv("INSALES_APP_SECRET"),
        ShopURL:     os.Getenv("INSALES_SHOP_URL"),
        AccessToken: os.Getenv("INSALES_ACCESS_TOKEN"),
    })
    if err != nil {
        log.Fatalf("Failed to create client: %v", err)
    }

    // Use the client...
}
```

### Configuration Options

The `Config` struct supports the following options:

```go
config := &insales.Config{
    AppID:       "required",           // Your app ID
    AppSecret:   "required",           // Your app secret
    ShopURL:     "required",           // Shop URL
    AccessToken: "required",           // OAuth access token
    Timeout:     30 * time.Second,     // HTTP timeout (default: 30s)
    BaseURL:     "",                   // Custom base URL (optional)
    HTTPClient:  nil,                  // Custom HTTP client (optional)
    Debug:       false,                // Enable debug logging (default: false)
}
```

## Basic Usage

### Context

All API methods require a `context.Context` as the first parameter. This allows for proper timeout and cancellation handling:

```go
ctx := context.Background()

// With timeout
ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()
```

### Getting Account Information

```go
account, err := client.Account.Get(ctx)
if err != nil {
    log.Fatalf("Error: %v", err)
}

fmt.Printf("Shop: %s\n", account.Title)
fmt.Printf("Domain: %s\n", account.Domain)
fmt.Printf("Email: %s\n", account.Email)
```

### Listing Resources

Most resources support listing with pagination and filters:

```go
// Simple list
products, err := client.Products.List(ctx, nil)

// With pagination
products, err := client.Products.List(ctx, &insales.ListParams{
    Page:    1,
    PerPage: 50,
})

// With filters
products, err := client.Products.List(ctx, &insales.ListParams{
    Filters: map[string]string{
        "title":     "iPhone",
        "available": "true",
    },
})
```

## Authentication

The SDK uses HTTP Basic Authentication with your App ID and Access Token. Authentication is handled automatically by the client.

### How It Works

```
Authorization: Basic base64(app_id:access_token)
```

You don't need to worry about this - just provide the credentials when creating the client.

## Making Your First Request

Here's a complete example that creates a product:

```go
package main

import (
    "context"
    "fmt"
    "log"
    "os"

    "github.com/dedomorozoff/insales-go/insales"
)

func main() {
    // Create client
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

    // Create a new product
    product, err := client.Products.Create(ctx, &insales.ProductCreateRequest{
        Title:       "My First Product",
        Description: "This is my first product created with Go SDK",
        Price:       999.99,
        SKU:         "PROD-001",
        Available:   true,
    })
    if err != nil {
        log.Fatalf("Failed to create product: %v", err)
    }

    fmt.Printf("Product created successfully!\n")
    fmt.Printf("ID: %d\n", product.ID)
    fmt.Printf("Title: %s\n", product.Title)
    fmt.Printf("Price: %.2f\n", product.Price)
}
```

## Error Handling

The SDK provides structured error types for better error handling:

### APIError

API errors are returned as `*insales.APIError`:

```go
product, err := client.Products.Get(ctx, 999999)
if err != nil {
    // Check if it's an API error
    var apiErr *insales.APIError
    if errors.As(err, &apiErr) {
        fmt.Printf("API Error: HTTP %d\n", apiErr.StatusCode)
        fmt.Printf("Message: %s\n", apiErr.Message)

        // Handle specific status codes
        switch apiErr.StatusCode {
        case 404:
            fmt.Println("Product not found")
        case 422:
            fmt.Println("Validation error:")
            fmt.Printf("Details: %v\n", apiErr.Errors)
        case 429:
            fmt.Println("Rate limit exceeded")
        default:
            fmt.Printf("API error: %v\n", err)
        }
    } else {
        // Network or other error
        fmt.Printf("Request failed: %v\n", err)
    }
}
```

### Common Error Scenarios

```go
// Network timeout
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

product, err := client.Products.Get(ctx, productID)
if err != nil {
    if ctx.Err() == context.DeadlineExceeded {
        fmt.Println("Request timed out")
    }
}

// Validation errors
product, err := client.Products.Create(ctx, &insales.ProductCreateRequest{
    Title: "", // Empty title will cause validation error
    Price: -10, // Negative price will cause validation error
})
if err != nil {
    var apiErr *insales.APIError
    if errors.As(err, &apiErr) && apiErr.StatusCode == 422 {
        fmt.Println("Validation failed:")
        fmt.Printf("%v\n", apiErr.Errors)
    }
}
```

## Best Practices

### 1. Use Context with Timeouts

Always use context with appropriate timeouts:

```go
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()

products, err := client.Products.List(ctx, nil)
```

### 2. Handle Rate Limits

Check API rate limits after making requests:

```go
products, err := client.Products.List(ctx, nil)
if err != nil {
    log.Fatal(err)
}

limits := client.GetCallLimits()
if limits.Remaining < 10 {
    log.Printf("Warning: Only %d API calls remaining\n", limits.Remaining)
    // Consider implementing rate limiting or backoff
}
```

### 3. Use Environment Variables for Credentials

Never hardcode credentials in your code:

```go
// Good ✓
client, err := insales.NewClient(&insales.Config{
    AppID:       os.Getenv("INSALES_APP_ID"),
    AppSecret:   os.Getenv("INSALES_APP_SECRET"),
    ShopURL:     os.Getenv("INSALES_SHOP_URL"),
    AccessToken: os.Getenv("INSALES_ACCESS_TOKEN"),
})

// Bad ✗
client, err := insales.NewClient(&insales.Config{
    AppID:       "hardcoded_app_id",
    AppSecret:   "hardcoded_secret",
    ShopURL:     "myshop.myinsales.ru",
    AccessToken: "hardcoded_token",
})
```

### 4. Enable Debug Mode During Development

Use debug mode to see API requests and responses:

```go
client, err := insales.NewClient(&insales.Config{
    AppID:       os.Getenv("INSALES_APP_ID"),
    AppSecret:   os.Getenv("INSALES_APP_SECRET"),
    ShopURL:     os.Getenv("INSALES_SHOP_URL"),
    AccessToken: os.Getenv("INSALES_ACCESS_TOKEN"),
    Debug:       true, // Enable only in development
})
```

### 5. Reuse the Client

Create one client instance and reuse it:

```go
// Good ✓
client, err := insales.NewClient(config)
// Reuse client for multiple requests

// Bad ✗
// Creating new client for each request
for _, item := range items {
    client, _ := insales.NewClient(config)
    client.Products.Create(ctx, item)
}
```

### 6. Use Pagination for Large Lists

When fetching large lists, use pagination:

```go
page := 1
perPage := 50

for {
    products, err := client.Products.List(ctx, &insales.ListParams{
        Page:    page,
        PerPage: perPage,
    })
    if err != nil {
        log.Fatal(err)
    }

    if len(products) == 0 {
        break // No more products
    }

    // Process products
    for _, product := range products {
        fmt.Printf("Product: %s\n", product.Title)
    }

    page++
}
```

### 7. Handle Partial Updates

Use pointers for optional fields in update requests:

```go
newTitle := "Updated Title"
newPrice := 1999.99

product, err := client.Products.Update(ctx, productID, &insales.ProductUpdateRequest{
    Title: &newTitle, // Only update title and price
    Price: &newPrice, // Other fields remain unchanged
})
```

## Next Steps

Now that you're familiar with the basics, explore:

- [API Reference](api-reference.md) - Complete API documentation
- [Examples](../examples/) - More detailed examples
- [Webhooks Guide](webhooks.md) - Setting up and handling webhooks
- [Best Practices](best-practices.md) - Advanced usage patterns

## Getting Help

If you encounter issues:

1. Check the [API documentation](https://www.insales.ru/pages/api)
2. Look at the [examples](../examples/) directory
3. Create an issue on [GitHub](https://github.com/dedomorozoff/insales-go/issues)

## Quick Reference

```go
// Client creation
client, err := insales.NewClient(&insales.Config{...})

// Account
account, err := client.Account.Get(ctx)

// Products
products, err := client.Products.List(ctx, params)
product, err := client.Products.Get(ctx, id)
product, err := client.Products.Create(ctx, request)
product, err := client.Products.Update(ctx, id, request)
err := client.Products.Delete(ctx, id)

// Orders
orders, err := client.Orders.List(ctx, params)
order, err := client.Orders.Get(ctx, id)
order, err := client.Orders.Create(ctx, request)
order, err := client.Orders.Cancel(ctx, id)
order, err := client.Orders.Fulfill(ctx, id)

// Clients
clients, err := client.Clients.List(ctx, params)
client, err := client.Clients.Get(ctx, id)
client, err := client.Clients.Create(ctx, request)

// Webhooks
webhooks, err := client.Webhooks.List(ctx, params)
webhook, err := client.Webhooks.Create(ctx, request)
isValid := client.Webhooks.VerifyWebhook(data, signature)

// Rate limits
limits := client.GetCallLimits()
```
