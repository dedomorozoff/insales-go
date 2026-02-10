# InSales Go SDK

Современная Go библиотека для работы с API InSales.

[![Go Reference](https://pkg.go.dev/badge/github.com/dedomorozoff/insales-go.svg)](https://pkg.go.dev/github.com/dedomorozoff/insales-go)
[![Go Report Card](https://goreportcard.com/badge/github.com/dedomorozoff/insales-go)](https://goreportcard.com/report/github.com/dedomorozoff/insales-go)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

## Установка

```bash
go get github.com/dedomorozoff/insales-go
```

## Быстрый старт

### Базовое использование

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/dedomorozoff/insales-go/insales"
)

func main() {
    client := insales.NewClient(&insales.Config{
        AppID:       "your_app_id",
        AppSecret:   "your_app_secret",
        ShopURL:     "your-shop.myinsales.ru",
        AccessToken: "your_access_token",
    })

    ctx := context.Background()

    // Получить информацию об аккаунте
    account, err := client.Account.Get(ctx)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Account: %+v\n", account)

    // Получить список товаров
    products, err := client.Products.List(ctx, nil)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Products: %+v\n", products)

    // Создать новый товар
    product, err := client.Products.Create(ctx, &insales.ProductCreateRequest{
        Title: "Новый товар",
        Price: 1000.0,
    })
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Created product: %+v\n", product)
}
```

### Пагинация и фильтры

```go
// Получить товары с пагинацией
params := &insales.ListParams{
    Page:    1,
    PerPage: 50,
}
products, err := client.Products.List(ctx, params)

// Получить товары с фильтром
params := &insales.ListParams{
    Filters: map[string]string{
        "title": "iPhone",
        "published": "true",
    },
}
products, err := client.Products.List(ctx, params)
```

### Работа с контекстом и таймаутами

```go
// Использование контекста с таймаутом
ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()

account, err := client.Account.Get(ctx)
if err != nil {
    if ctx.Err() == context.DeadlineExceeded {
        log.Println("Request timed out")
    } else {
        log.Println("Request failed:", err)
    }
}
```

### Обработка лимитов API

```go
products, err := client.Products.List(ctx, nil)
if err != nil {
    log.Fatal(err)
}

// Проверить лимиты вызовов API
limits := client.GetCallLimits()
fmt.Printf("API Calls: %d/%d (remaining: %d)\n",
    limits.Current, limits.Max, limits.Remaining)
```

## Доступные ресурсы

### Account
Информация об аккаунте магазина.

```go
// Получить информацию об аккаунте
account, err := client.Account.Get(ctx)

// Обновить настройки аккаунта
account, err := client.Account.Update(ctx, &insales.AccountUpdateRequest{
    Title: "Новое название магазина",
})
```

### Products
Управление товарами.

```go
// Получить список товаров
products, err := client.Products.List(ctx, params)

// Получить товар по ID
product, err := client.Products.Get(ctx, productID)

// Создать товар
product, err := client.Products.Create(ctx, &insales.ProductCreateRequest{
    Title: "Новый товар",
    Price: 1000.0,
})

// Обновить товар
product, err := client.Products.Update(ctx, productID, &insales.ProductUpdateRequest{
    Title: "Обновленное название",
})

// Удалить товар
err := client.Products.Delete(ctx, productID)

// Работа с вариантами товара
variants, err := client.Products.GetVariants(ctx, productID)
variant, err := client.Products.CreateVariant(ctx, productID, &insales.VariantCreateRequest{
    Price: 1500.0,
    SKU:   "VARIANT-001",
})

// Работа с изображениями товара
images, err := client.Products.GetImages(ctx, productID)
image, err := client.Products.UploadImage(ctx, productID, &insales.ImageUploadRequest{
    URL: "https://example.com/image.jpg",
})
```

### Orders
Управление заказами.

```go
// Получить список заказов
orders, err := client.Orders.List(ctx, params)

// Получить заказ по ID
order, err := client.Orders.Get(ctx, orderID)

// Создать заказ
order, err := client.Orders.Create(ctx, &insales.OrderCreateRequest{
    Client: &insales.ClientInfo{
        Name:  "Иван Иванов",
        Email: "ivan@example.com",
    },
    OrderLines: []insales.OrderLine{
        {
            VariantID: 123,
            Quantity:  1,
        },
    },
})

// Обновить заказ
order, err := client.Orders.Update(ctx, orderID, &insales.OrderUpdateRequest{
    Comment: "Новый комментарий",
})

// Отменить заказ
order, err := client.Orders.Cancel(ctx, orderID)

// Выполнить заказ
order, err := client.Orders.Fulfill(ctx, orderID)

// Работа с позициями заказа
lines, err := client.Orders.GetOrderLines(ctx, orderID)
line, err := client.Orders.AddOrderLine(ctx, orderID, &insales.OrderLineRequest{
    VariantID: 456,
    Quantity:  2,
})

// Работа с платежами
payments, err := client.Orders.GetPayments(ctx, orderID)
```

### Clients
Управление клиентами.

```go
// Получить список клиентов
clients, err := client.Clients.List(ctx, params)

// Получить клиента по ID
client, err := client.Clients.Get(ctx, clientID)

// Создать клиента
client, err := client.Clients.Create(ctx, &insales.ClientCreateRequest{
    Name:  "Иван Иванов",
    Email: "ivan@example.com",
})

// Получить заказы клиента
orders, err := client.Clients.GetOrders(ctx, clientID)

// Работа с группами клиентов
groups, err := client.Clients.GetGroups(ctx)
group, err := client.Clients.CreateGroup(ctx, &insales.ClientGroupRequest{
    Title: "VIP клиенты",
})
```

### Collections
Управление коллекциями товаров.

```go
// Получить список коллекций
collections, err := client.Collections.List(ctx, params)

// Получить коллекцию по ID
collection, err := client.Collections.Get(ctx, collectionID)

// Создать коллекцию
collection, err := client.Collections.Create(ctx, &insales.CollectionCreateRequest{
    Title: "Новая коллекция",
})
```

### Webhooks
Управление веб-хуками.

```go
// Получить список веб-хуков
webhooks, err := client.Webhooks.List(ctx, params)

// Создать веб-хук
webhook, err := client.Webhooks.Create(ctx, &insales.WebhookCreateRequest{
    Address: "https://example.com/webhook",
    Topic:   "orders/create",
})

// Удалить веб-хук
err := client.Webhooks.Delete(ctx, webhookID)

// Получить доступные темы веб-хуков
topics := client.Webhooks.GetTopics()

// Проверить подпись веб-хука
isValid := client.Webhooks.VerifySignature(rawBody, signature, secret)
```

### Coupons
Управление купонами и скидками.

```go
// Получить список купонов
coupons, err := client.Coupons.List(ctx, params)

// Получить купон по ID
coupon, err := client.Coupons.Get(ctx, couponID)

// Создать купон
coupon, err := client.Coupons.Create(ctx, &insales.CouponCreateRequest{
    Code:     "SALE2024",
    Discount: 10.0,
    Type:     "percent",
})
```

### Files
Управление файлами.

```go
// Получить список файлов
files, err := client.Files.List(ctx, params)

// Загрузить файл
file, err := client.Files.Upload(ctx, &insales.FileUploadRequest{
    URL: "https://example.com/file.pdf",
})

// Удалить файл
err := client.Files.Delete(ctx, fileID)
```

### Charges
Управление платежами за приложение.

```go
// Получить список платежей
charges, err := client.Charges.List(ctx, params)

// Создать платеж
charge, err := client.Charges.Create(ctx, &insales.ChargeCreateRequest{
    Name:  "Подписка на месяц",
    Price: 500.0,
})
```

## Обработка ошибок

Библиотека предоставляет структурированные ошибки для различных сценариев:

```go
product, err := client.Products.Get(ctx, 999999)
if err != nil {
    var apiErr *insales.APIError
    if errors.As(err, &apiErr) {
        fmt.Printf("API Error: %d - %s\n", apiErr.StatusCode, apiErr.Message)
        fmt.Printf("Errors: %v\n", apiErr.Errors)
    } else {
        fmt.Printf("Other error: %v\n", err)
    }
}
```

## Настройка клиента

### Кастомный HTTP клиент

```go
httpClient := &http.Client{
    Timeout: 60 * time.Second,
    Transport: &http.Transport{
        MaxIdleConns:       10,
        IdleConnTimeout:    30 * time.Second,
    },
}

client := insales.NewClient(&insales.Config{
    AppID:       "your_app_id",
    AppSecret:   "your_app_secret",
    ShopURL:     "your-shop.myinsales.ru",
    AccessToken: "your_access_token",
    HTTPClient:  httpClient,
})
```

### Логирование запросов

```go
client := insales.NewClient(&insales.Config{
    AppID:       "your_app_id",
    AppSecret:   "your_app_secret",
    ShopURL:     "your-shop.myinsales.ru",
    AccessToken: "your_access_token",
    Debug:       true, // Включить отладочный вывод
})
```

## Тестирование

```bash
# Запустить все тесты
go test ./...

# Запустить тесты с покрытием
go test -cover ./...

# Запустить тесты с подробным выводом
go test -v ./...
```

## Примеры

Дополнительные примеры использования доступны в папке `examples/`:

- `basic/` - Базовые операции с API
- `products/` - Работа с товарами
- `orders/` - Работа с заказами
- `webhooks/` - Настройка и обработка веб-хуков

## Требования

- Go 1.21 или выше

## Лицензия

MIT License

## Документация API

Официальная документация InSales API: [https://www.insales.ru/pages/api](https://www.insales.ru/pages/api)

## Вклад в проект

Мы приветствуем вклад в развитие проекта! Пожалуйста, создавайте issue и pull request.

## Поддержка

Если у вас возникли вопросы или проблемы, пожалуйста, создайте issue в GitHub репозитории.
