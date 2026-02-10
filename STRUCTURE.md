# Project Structure

This document provides an overview of the InSales Go SDK project structure.

## Directory Layout

```
insales-go/
├── README.md                 # Main documentation and quick start guide
├── LICENSE                   # MIT License
├── CHANGELOG.md             # Version history and changes
├── STRUCTURE.md             # This file - project structure overview
├── .gitignore               # Git ignore patterns
├── go.mod                   # Go module definition
├── go.sum                   # Go module checksums
│
├── insales/                 # Main SDK package
│   ├── client.go            # HTTP client implementation
│   ├── client_test.go       # Client tests
│   ├── account.go           # Account resource
│   ├── products.go          # Products resource
│   ├── orders.go            # Orders resource
│   ├── clients.go           # Clients resource
│   ├── webhooks.go          # Webhooks resource
│   └── resources.go         # Collections, Coupons, Files, Charges resources
│
├── examples/                # Usage examples
│   ├── basic/              # Basic usage example
│   │   └── main.go
│   ├── products/           # Product management example
│   │   └── main.go
│   └── webhooks/           # Webhook handling example
│       └── main.go
│
└── docs/                    # Documentation
    └── getting-started.md   # Getting started guide
```

## Package Structure

### insales/

The main package containing all SDK functionality.

#### client.go
- `Client` - Main API client
- `Config` - Configuration struct
- `CallLimits` - Rate limit tracking
- `APIError` - Structured error type
- HTTP methods: `get()`, `post()`, `put()`, `delete()`
- Rate limit tracking and error handling

#### account.go
- `AccountResource` - Account operations
- `Account` - Account model
- Methods: `Get()`, `Update()`

#### products.go
- `ProductsResource` - Product operations
- `Product` - Product model
- `Variant` - Product variant model
- `ProductImage` - Product image model
- Methods: CRUD operations for products, variants, and images

#### orders.go
- `OrdersResource` - Order operations
- `Order` - Order model
- `OrderLine` - Order line item model
- `Payment` - Payment model
- Methods: CRUD operations, cancel, fulfill, manage order lines

#### clients.go
- `ClientsResource` - Client operations
- `ClientModel` - Client model
- `ClientGroup` - Client group model
- Methods: CRUD operations for clients and client groups

#### webhooks.go
- `WebhooksResource` - Webhook operations
- `Webhook` - Webhook model
- `WebhookTopic` - Available webhook topics
- Methods: CRUD operations, signature verification

#### resources.go
Contains multiple smaller resources:
- `CollectionsResource` - Collections/categories
- `CouponsResource` - Discount coupons
- `FilesResource` - File management
- `ChargesResource` - Application billing

## Key Features

### 1. Type-Safe API
All API requests and responses use strongly-typed Go structs.

### 2. Context Support
All methods accept `context.Context` for timeout and cancellation.

### 3. Error Handling
Structured `APIError` type with HTTP status codes and error details.

### 4. Rate Limiting
Automatic tracking of API rate limits via response headers.

### 5. Authentication
HTTP Basic Auth using App ID and Access Token.

### 6. Extensibility
Easy to add new resources following existing patterns.

## Usage Patterns

### Creating a Client
```go
client, err := insales.NewClient(&insales.Config{
    AppID:       "app_id",
    AppSecret:   "app_secret",
    ShopURL:     "shop.myinsales.ru",
    AccessToken: "access_token",
})
```

### Making Requests
```go
// List resources
products, err := client.Products.List(ctx, &insales.ListParams{
    Page:    1,
    PerPage: 50,
})

// Get single resource
product, err := client.Products.Get(ctx, productID)

// Create resource
product, err := client.Products.Create(ctx, &insales.ProductCreateRequest{
    Title: "New Product",
    Price: 1000.0,
})

// Update resource
product, err := client.Products.Update(ctx, productID, &insales.ProductUpdateRequest{
    Title: &newTitle,
})

// Delete resource
err := client.Products.Delete(ctx, productID)
```

### Error Handling
```go
product, err := client.Products.Get(ctx, productID)
if err != nil {
    var apiErr *insales.APIError
    if errors.As(err, &apiErr) {
        // Handle API error
        fmt.Printf("Status: %d, Message: %s\n", apiErr.StatusCode, apiErr.Message)
    } else {
        // Handle other errors
        fmt.Printf("Error: %v\n", err)
    }
}
```

## Testing

### Running Tests
```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run tests verbosely
go test -v ./...
```

### Test Coverage
- Client configuration and initialization
- HTTP request/response handling
- Error handling and API errors
- Rate limit tracking
- Context cancellation
- Query parameter building

## Examples

### Basic Example
Demonstrates:
- Client initialization
- Account information retrieval
- Listing products, orders, and clients
- Rate limit checking

### Products Example
Demonstrates:
- Creating products
- Updating products
- Managing variants
- Uploading images
- Pagination and filtering

### Webhooks Example
Demonstrates:
- Creating webhooks
- Setting up webhook server
- Signature verification
- Processing different webhook topics

## Development

### Adding a New Resource

1. Create a new file `resource_name.go` in `insales/` package
2. Define the resource struct:
   ```go
   type ResourceNameResource struct {
       client *Client
   }
   ```
3. Define the model structs (request/response types)
4. Implement CRUD methods
5. Add the resource to the `Client` struct in `client.go`
6. Initialize in `NewClient()` function
7. Write tests
8. Add examples
9. Update documentation

### Code Style
- Follow standard Go conventions
- Use `gofmt` for formatting
- Add comments for exported types and functions
- Use meaningful variable names
- Handle errors explicitly

## Dependencies

### Direct Dependencies
- `github.com/stretchr/testify` - Testing utilities

### Standard Library
- `net/http` - HTTP client
- `context` - Context support
- `encoding/json` - JSON serialization
- `crypto/hmac` - Webhook signature verification

## License

MIT License - see LICENSE file for details

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Run tests and ensure they pass
6. Submit a pull request

## Resources

- [InSales API Documentation](https://www.insales.ru/pages/api)
- [Go Documentation](https://pkg.go.dev/github.com/dedomorozoff/insales-go)
- [Examples](./examples/)
- [Getting Started Guide](./docs/getting-started.md)
