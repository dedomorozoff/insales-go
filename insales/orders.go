package insales

import (
	"context"
	"fmt"
	"time"
)

// OrdersResource handles operations related to orders
type OrdersResource struct {
	client *Client
}

// Order represents an InSales order
type Order struct {
	ID                    int              `json:"id"`
	Number                string           `json:"number"`
	CreatedAt             time.Time        `json:"created_at"`
	UpdatedAt             time.Time        `json:"updated_at"`
	AcceptedAt            time.Time        `json:"accepted_at"`
	CompletedAt           time.Time        `json:"completed_at"`
	CancelledAt           time.Time        `json:"cancelled_at"`
	PaidAt                time.Time        `json:"paid_at"`
	FullfilmentStatus     string           `json:"fulfillment_status"`
	PaymentStatus         string           `json:"payment_status"`
	FinancialStatus       string           `json:"financial_status"`
	TotalPrice            float64          `json:"total_price"`
	ItemsPrice            float64          `json:"items_price"`
	DeliveryPrice         float64          `json:"delivery_price"`
	DiscountPrice         float64          `json:"discount_price"`
	Currency              string           `json:"currency"`
	Comment               string           `json:"comment"`
	ClientComment         string           `json:"client_comment"`
	ClientID              int              `json:"client_id"`
	Client                *OrderClient     `json:"client,omitempty"`
	OrderLines            []OrderLine      `json:"order_lines,omitempty"`
	Payments              []Payment        `json:"payments,omitempty"`
	DeliveryVariantID     int              `json:"delivery_variant_id"`
	DeliveryTitle         string           `json:"delivery_title"`
	DeliveryDescription   string           `json:"delivery_description"`
	PaymentGatewayID      int              `json:"payment_gateway_id"`
	PaymentTitle          string           `json:"payment_title"`
	PaymentDescription    string           `json:"payment_description"`
	ShippingAddress       *Address         `json:"shipping_address,omitempty"`
	BillingAddress        *Address         `json:"billing_address,omitempty"`
	CustomStatus          *CustomStatus    `json:"custom_status,omitempty"`
	Source                string           `json:"source"`
	Cookies               string           `json:"cookies"`
	Referer               string           `json:"referer"`
	UserAgent             string           `json:"user_agent"`
	IP                    string           `json:"ip"`
	AccountID             int              `json:"account_id"`
	CouponCode            string           `json:"coupon_code"`
	CouponDiscount        float64          `json:"coupon_discount"`
	FirstName             string           `json:"first_name"`
	MiddleName            string           `json:"middle_name"`
	LastName              string           `json:"last_name"`
	Email                 string           `json:"email"`
	Phone                 string           `json:"phone"`
	Key                   string           `json:"key"`
	DeliveryInfo          *DeliveryInfo    `json:"delivery_info,omitempty"`
	Weight                float64          `json:"weight"`
	Dimensions            *Dimensions      `json:"dimensions,omitempty"`
	Margin                float64          `json:"margin"`
	MarginalProfit        float64          `json:"marginal_profit"`
	PurchasePrice         float64          `json:"purchase_price"`
	ItemsPriceWithoutDiscount float64     `json:"items_price_without_discount"`
}

// OrderClient represents a client in an order
type OrderClient struct {
	ID                int       `json:"id"`
	Name              string    `json:"name"`
	Email             string    `json:"email"`
	Phone             string    `json:"phone"`
	RegisteredAt      time.Time `json:"registered_at"`
	ClientGroupID     int       `json:"client_group_id"`
	ClientGroupTitle  string    `json:"client_group_title"`
	Bonus             float64   `json:"bonus"`
	Type              string    `json:"type"`
}

// OrderLine represents an order line item
type OrderLine struct {
	ID                int       `json:"id"`
	OrderID           int       `json:"order_id"`
	SalePrice         float64   `json:"sale_price"`
	FullSalePrice     float64   `json:"full_sale_price"`
	FullTotalPrice    float64   `json:"full_total_price"`
	TotalPrice        float64   `json:"total_price"`
	DiscountPrice     float64   `json:"discount_price"`
	Quantity          int       `json:"quantity"`
	Weight            float64   `json:"weight"`
	ProductID         int       `json:"product_id"`
	ProductTitle      string    `json:"product_title"`
	VariantID         int       `json:"variant_id"`
	VariantTitle      string    `json:"variant_title"`
	SKU               string    `json:"sku"`
	Barcode           string    `json:"barcode"`
	BundleID          int       `json:"bundle_id"`
	Dimensions        *Dimensions `json:"dimensions,omitempty"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
	Editable          bool      `json:"editable"`
	ReservedQuantity  int       `json:"reserved_quantity"`
	StockQuantity     int       `json:"stock_quantity"`
	PurchasePrice     float64   `json:"purchase_price"`
	Margin            float64   `json:"margin"`
	MarginalProfit    float64   `json:"marginal_profit"`
}

// Payment represents an order payment
type Payment struct {
	ID                int       `json:"id"`
	OrderID           int       `json:"order_id"`
	PaymentGatewayID  int       `json:"payment_gateway_id"`
	Status            string    `json:"status"`
	Amount            float64   `json:"amount"`
	TransactionID     string    `json:"transaction_id"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
	PaymentType       string    `json:"payment_type"`
	PaymentDescription string   `json:"payment_description"`
}

// Address represents a shipping or billing address
type Address struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	Surname      string `json:"surname"`
	MiddleName   string `json:"middlename"`
	Phone        string `json:"phone"`
	Address      string `json:"address"`
	City         string `json:"city"`
	State        string `json:"state"`
	Country      string `json:"country"`
	Zip          string `json:"zip"`
	Fields       map[string]interface{} `json:"fields,omitempty"`
}

// CustomStatus represents a custom order status
type CustomStatus struct {
	ID         int       `json:"id"`
	Title      string    `json:"title"`
	Color      string    `json:"color"`
	SystemName string    `json:"system_name"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// DeliveryInfo represents delivery information
type DeliveryInfo struct {
	TrackingNumber string    `json:"tracking_number"`
	CourierName    string    `json:"courier_name"`
	DeliveryDate   time.Time `json:"delivery_date"`
	Description    string    `json:"description"`
}

// Dimensions represents product or package dimensions
type Dimensions struct {
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
	Depth  float64 `json:"depth"`
}

// ClientInfo represents client information for order creation
type ClientInfo struct {
	ID         int    `json:"id,omitempty"`
	Name       string `json:"name"`
	Email      string `json:"email"`
	Phone      string `json:"phone,omitempty"`
	Surname    string `json:"surname,omitempty"`
	MiddleName string `json:"middlename,omitempty"`
}

// OrderCreateRequest represents a request to create an order
type OrderCreateRequest struct {
	Client                *ClientInfo        `json:"client"`
	OrderLines            []OrderLineRequest `json:"order_lines"`
	Comment               string             `json:"comment,omitempty"`
	DeliveryVariantID     int                `json:"delivery_variant_id,omitempty"`
	PaymentGatewayID      int                `json:"payment_gateway_id,omitempty"`
	ShippingAddress       *Address           `json:"shipping_address,omitempty"`
	BillingAddress        *Address           `json:"billing_address,omitempty"`
	CouponCode            string             `json:"coupon_code,omitempty"`
	CustomStatusID        int                `json:"custom_status_id,omitempty"`
}

// OrderUpdateRequest represents a request to update an order
type OrderUpdateRequest struct {
	Comment               *string  `json:"comment,omitempty"`
	ClientComment         *string  `json:"client_comment,omitempty"`
	DeliveryVariantID     *int     `json:"delivery_variant_id,omitempty"`
	PaymentGatewayID      *int     `json:"payment_gateway_id,omitempty"`
	CustomStatusID        *int     `json:"custom_status_id,omitempty"`
	CouponCode            *string  `json:"coupon_code,omitempty"`
	ShippingAddress       *Address `json:"shipping_address,omitempty"`
	BillingAddress        *Address `json:"billing_address,omitempty"`
}

// OrderLineRequest represents an order line in a create/update request
type OrderLineRequest struct {
	VariantID int     `json:"variant_id"`
	Quantity  int     `json:"quantity"`
	SalePrice float64 `json:"sale_price,omitempty"`
}

// PaymentCreateRequest represents a request to create a payment
type PaymentCreateRequest struct {
	PaymentGatewayID int     `json:"payment_gateway_id"`
	Amount           float64 `json:"amount"`
	TransactionID    string  `json:"transaction_id,omitempty"`
	Status           string  `json:"status,omitempty"`
}

// List retrieves a list of orders
func (r *OrdersResource) List(ctx context.Context, params *ListParams) ([]Order, error) {
	var orders []Order
	queryParams := params.ToQueryParams()
	err := r.client.get(ctx, "orders.json", queryParams, &orders)
	if err != nil {
		return nil, err
	}
	return orders, nil
}

// Get retrieves a single order by ID
func (r *OrdersResource) Get(ctx context.Context, id int) (*Order, error) {
	var order Order
	endpoint := fmt.Sprintf("orders/%d.json", id)
	err := r.client.get(ctx, endpoint, nil, &order)
	if err != nil {
		return nil, err
	}
	return &order, nil
}

// Create creates a new order
func (r *OrdersResource) Create(ctx context.Context, req *OrderCreateRequest) (*Order, error) {
	var order Order
	err := r.client.post(ctx, "orders.json", map[string]interface{}{"order": req}, &order)
	if err != nil {
		return nil, err
	}
	return &order, nil
}

// Update updates an existing order
func (r *OrdersResource) Update(ctx context.Context, id int, req *OrderUpdateRequest) (*Order, error) {
	var order Order
	endpoint := fmt.Sprintf("orders/%d.json", id)
	err := r.client.put(ctx, endpoint, map[string]interface{}{"order": req}, &order)
	if err != nil {
		return nil, err
	}
	return &order, nil
}

// Delete deletes an order
func (r *OrdersResource) Delete(ctx context.Context, id int) error {
	endpoint := fmt.Sprintf("orders/%d.json", id)
	return r.client.delete(ctx, endpoint)
}

// Cancel cancels an order
func (r *OrdersResource) Cancel(ctx context.Context, id int) (*Order, error) {
	var order Order
	endpoint := fmt.Sprintf("orders/%d/cancel.json", id)
	err := r.client.put(ctx, endpoint, nil, &order)
	if err != nil {
		return nil, err
	}
	return &order, nil
}

// Fulfill marks an order as fulfilled
func (r *OrdersResource) Fulfill(ctx context.Context, id int) (*Order, error) {
	var order Order
	endpoint := fmt.Sprintf("orders/%d/fulfill.json", id)
	err := r.client.put(ctx, endpoint, nil, &order)
	if err != nil {
		return nil, err
	}
	return &order, nil
}

// GetOrderLines retrieves all order lines for an order
func (r *OrdersResource) GetOrderLines(ctx context.Context, orderID int) ([]OrderLine, error) {
	var lines []OrderLine
	endpoint := fmt.Sprintf("orders/%d/order_lines.json", orderID)
	err := r.client.get(ctx, endpoint, nil, &lines)
	if err != nil {
		return nil, err
	}
	return lines, nil
}

// AddOrderLine adds a new line item to an order
func (r *OrdersResource) AddOrderLine(ctx context.Context, orderID int, req *OrderLineRequest) (*OrderLine, error) {
	var line OrderLine
	endpoint := fmt.Sprintf("orders/%d/order_lines.json", orderID)
	err := r.client.post(ctx, endpoint, map[string]interface{}{"order_line": req}, &line)
	if err != nil {
		return nil, err
	}
	return &line, nil
}

// UpdateOrderLine updates an order line
func (r *OrdersResource) UpdateOrderLine(ctx context.Context, orderID, lineID int, req *OrderLineRequest) (*OrderLine, error) {
	var line OrderLine
	endpoint := fmt.Sprintf("orders/%d/order_lines/%d.json", orderID, lineID)
	err := r.client.put(ctx, endpoint, map[string]interface{}{"order_line": req}, &line)
	if err != nil {
		return nil, err
	}
	return &line, nil
}

// DeleteOrderLine removes an order line
func (r *OrdersResource) DeleteOrderLine(ctx context.Context, orderID, lineID int) error {
	endpoint := fmt.Sprintf("orders/%d/order_lines/%d.json", orderID, lineID)
	return r.client.delete(ctx, endpoint)
}

// GetPayments retrieves all payments for an order
func (r *OrdersResource) GetPayments(ctx context.Context, orderID int) ([]Payment, error) {
	var payments []Payment
	endpoint := fmt.Sprintf("orders/%d/payments.json", orderID)
	err := r.client.get(ctx, endpoint, nil, &payments)
	if err != nil {
		return nil, err
	}
	return payments, nil
}

// CreatePayment creates a new payment for an order
func (r *OrdersResource) CreatePayment(ctx context.Context, orderID int, req *PaymentCreateRequest) (*Payment, error) {
	var payment Payment
	endpoint := fmt.Sprintf("orders/%d/payments.json", orderID)
	err := r.client.post(ctx, endpoint, map[string]interface{}{"payment": req}, &payment)
	if err != nil {
		return nil, err
	}
	return &payment, nil
}
