# Comparison: InSales PHP SDK vs Go SDK

This document compares the PHP and Go implementations of the InSales SDK, highlighting similarities, differences, and design decisions.

## Overview

| Feature | PHP SDK | Go SDK |
|---------|---------|--------|
| Language Version | PHP 8.0+ | Go 1.21+ |
| HTTP Client | Guzzle 7.0+ | net/http (stdlib) |
| Framework Support | Laravel | Standalone |
| Package Manager | Composer | Go modules |
| Testing Framework | PHPUnit | testing + testify |
| Type Safety | Limited (PHP) | Strong (Go) |
| Concurrency | No native support | Built-in goroutines |

## Architecture Comparison

### Client Initialization

**PHP:**
```php
$client = new Client([
    'app_id' => 'your_app_id',
    'app_secret' => 'your_app_secret',
    'shop_url' => 'your-shop.myinsales.ru',
    'access_token' => 'your_access_token'
]);
```

**Go:**
```go
client, err := insales.NewClient(&insales.Config{
    AppID:       "your_app_id",
    AppSecret:   "your_app_secret",
    ShopURL:     "your-shop.myinsales.ru",
    AccessToken: "your_access_token",
})
```

**Key Differences:**
- Go requires explicit error handling
- Go uses struct pointers for configuration
- PHP uses associative arrays

### Resource Access

**PHP:**
```php
$products = $client->products()->list();
$product = $client->products()->find(123);
```

**Go:**
```go
products, err := client.Products.List(ctx, nil)
product, err := client.Products.Get(ctx, 123)
```

**Key Differences:**
- Go requires context for all API calls
- Go returns errors explicitly
- Go uses capital letters for exported fields/methods
- PHP uses method chaining with parentheses

## Resource Implementation

### Abstract Resource Pattern

**PHP:**
```php
abstract class AbstractResource
{
    protected Client $client;
    protected string $resourceName;

    public function list(array $params = []): array
    {
        return $this->get($this->resourceName . '.json', $params);
    }
}
```

**Go:**
```go
// Each resource embeds the client directly
type ProductsResource struct {
    client *Client
}

func (r *ProductsResource) List(ctx context.Context, params *ListParams) ([]Product, error) {
    var products []Product
    queryParams := params.ToQueryParams()
    err := r.client.get(ctx, "products.json", queryParams, &products)
    return products, err
}
```

**Key Differences:**
- PHP uses inheritance (AbstractResource)
- Go uses composition and interfaces
- Go has explicit type definitions for responses
- PHP returns generic arrays

## Error Handling

### PHP
```php
try {
    $product = $client->products()->find(999);
} catch (InSalesException $e) {
    echo "Error: " . $e->getMessage();
}
```

### Go
```go
product, err := client.Products.Get(ctx, 999)
if err != nil {
    var apiErr *insales.APIError
    if errors.As(err, &apiErr) {
        fmt.Printf("API Error: %d - %s\n", apiErr.StatusCode, apiErr.Message)
    }
}
```

**Key Differences:**
- PHP uses exceptions (try/catch)
- Go uses explicit error returns
- Go provides structured error types
- Go allows error type assertions

## Type Safety

### Request Types

**PHP:**
```php
// Loose typing - any fields allowed
$product = $client->products()->create([
    'title' => 'New Product',
    'price' => 1000,
    'invalid_field' => 'will be sent' // No validation
]);
```

**Go:**
```go
// Strong typing - compile-time validation
product, err := client.Products.Create(ctx, &insales.ProductCreateRequest{
    Title: "New Product",
    Price: 1000.0,
    // InvalidField: "won't compile"
})
```

**Advantages of Go approach:**
- Compile-time validation
- IDE autocomplete
- Self-documenting code
- Prevents typos

## Response Handling

### PHP
```php
// Returns associative array
$product = $client->products()->find(123);
echo $product['title']; // Array access
echo $product['price'];
```

### Go
```go
// Returns typed struct
product, err := client.Products.Get(ctx, 123)
fmt.Println(product.Title) // Struct field access
fmt.Println(product.Price)
```

**Advantages of Go approach:**
- Type safety
- No typos in field names
- Better IDE support
- Clear documentation

## Pagination

### PHP
```php
$products = $client->products()->list([
    'page' => 1,
    'per_page' => 50
]);
```

### Go
```go
products, err := client.Products.List(ctx, &insales.ListParams{
    Page:    1,
    PerPage: 50,
})
```

**Similarities:**
- Both support page and per_page parameters
- Both support filters

## Webhook Verification

### PHP
```php
$isValid = $client->webhooks()->verify(
    $data,
    $signature,
    $secret
);
```

### Go
```go
isValid := client.Webhooks.VerifySignature(
    data,
    signature,
    secret,
)
```

**Similarities:**
- Both use HMAC-SHA256
- Same verification logic
- Base64 encoding

## Laravel Integration

### PHP
The PHP SDK includes Laravel-specific features:

```php
// Service Provider
'providers' => [
    InSales\Laravel\InSalesServiceProvider::class,
],

// Facade
use InSales\Laravel\Facades\InSales;

$products = InSales::products()->list();
```

### Go
No framework-specific integrations. The SDK is framework-agnostic and can be used with any Go framework:

```go
// Works with any framework
// Gin, Echo, Fiber, Chi, etc.
func handler(c *gin.Context) {
    products, err := client.Products.List(c.Request.Context(), nil)
    // ...
}
```

## Concurrency

### PHP
```php
// Sequential execution only
foreach ($productIDs as $id) {
    $product = $client->products()->find($id);
    // Process product
}
```

### Go
```go
// Concurrent execution with goroutines
var wg sync.WaitGroup
for _, id := range productIDs {
    wg.Add(1)
    go func(productID int) {
        defer wg.Done()
        product, err := client.Products.Get(ctx, productID)
        // Process product
    }(id)
}
wg.Wait()
```

**Go Advantages:**
- Native concurrency support
- Better performance for bulk operations
- Efficient resource utilization

## Context and Timeouts

### PHP
```php
// Timeout set globally in config
$client = new Client([
    'timeout' => 30,
    // other config
]);
```

### Go
```go
// Per-request timeout control
ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()

product, err := client.Products.Get(ctx, 123)
```

**Go Advantages:**
- Fine-grained timeout control
- Cancellation support
- Deadline propagation

## Testing

### PHP
```php
// PHPUnit + Mockery
public function testCreateProduct()
{
    $mock = Mockery::mock(Client::class);
    $mock->shouldReceive('products->create')
        ->once()
        ->andReturn(['id' => 123]);
}
```

### Go
```go
// testing + testify + httptest
func TestCreateProduct(t *testing.T) {
    server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(http.StatusCreated)
        json.NewEncoder(w).Encode(map[string]interface{}{"id": 123})
    }))
    defer server.Close()

    client, _ := insales.NewClient(&insales.Config{
        BaseURL: server.URL,
        // ...
    })

    product, err := client.Products.Create(ctx, &insales.ProductCreateRequest{...})
    assert.NoError(t, err)
    assert.Equal(t, 123, product.ID)
}
```

## Performance

| Metric | PHP | Go |
|--------|-----|-----|
| Startup Time | Slow (interpreter) | Fast (compiled) |
| Memory Usage | Higher | Lower |
| Concurrency | Limited | Excellent |
| Type Safety | Runtime | Compile-time |
| Execution Speed | Slower | Faster |

## Code Size

| Component | PHP (lines) | Go (lines) |
|-----------|------------|-----------|
| Client | ~150 | ~333 |
| Products Resource | ~35 | ~328 |
| Orders Resource | ~40 | ~346 |
| Tests | Limited | ~464 |
| Examples | Minimal | ~515 |

**Note:** Go code is more verbose due to:
- Explicit error handling
- Full type definitions
- Comprehensive documentation
- More detailed examples

## Migration Guide

### For PHP Developers

1. **Error Handling**: Replace try/catch with error checking
   ```go
   if err != nil {
       // handle error
   }
   ```

2. **Context**: Add context to all API calls
   ```go
   ctx := context.Background()
   ```

3. **Type Definitions**: Use structs instead of arrays
   ```go
   &insales.ProductCreateRequest{...}
   ```

4. **Capitalization**: Exported items are capitalized
   ```go
   client.Products.List() // not client.products().list()
   ```

## Recommendations

### Use PHP SDK when:
- You have an existing PHP/Laravel application
- You need quick prototyping
- Your team is familiar with PHP
- You use Laravel ecosystem features

### Use Go SDK when:
- You need better performance
- You want strong type safety
- You need concurrency
- You prefer compiled languages
- You want better tooling support

## Conclusion

Both SDKs provide complete coverage of the InSales API with similar functionality. The choice depends on:

- **Team expertise**: Use the language your team knows
- **Existing codebase**: Match your application's language
- **Performance requirements**: Go is faster for high-load scenarios
- **Type safety**: Go provides better compile-time guarantees
- **Framework integration**: PHP has Laravel support

Both SDKs are production-ready and actively maintained.
