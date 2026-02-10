package insales

import (
	"context"
	"fmt"
	"time"
)

// ClientsResource handles operations related to clients
type ClientsResource struct {
	client *Client
}

// Client represents an InSales client
type ClientModel struct {
	ID                int                    `json:"id"`
	Name              string                 `json:"name"`
	Email             string                 `json:"email"`
	Phone             string                 `json:"phone"`
	Surname           string                 `json:"surname"`
	MiddleName        string                 `json:"middlename"`
	Bonus             float64                `json:"bonus"`
	BonusesForNextPurchase float64           `json:"bonuses_for_next_purchase"`
	Type              string                 `json:"type"`
	RegisteredAt      time.Time              `json:"registered_at"`
	Subscribe         bool                   `json:"subscribe"`
	ClientGroupID     int                    `json:"client_group_id"`
	ClientGroupTitle  string                 `json:"client_group_title"`
	Discount          float64                `json:"discount"`
	ProgressiveDiscount float64              `json:"progressive_discount"`
	CurrentBonusLevel int                    `json:"current_bonus_level"`
	OrdersCount       int                    `json:"orders_count"`
	TotalSpent        float64                `json:"total_spent"`
	AverageOrderValue float64                `json:"average_order_value"`
	CreatedAt         time.Time              `json:"created_at"`
	UpdatedAt         time.Time              `json:"updated_at"`
	Fields            map[string]interface{} `json:"fields,omitempty"`
	ContactName       string                 `json:"contact_name"`
	Correspondent     string                 `json:"correspondent"`
	CompanyName       string                 `json:"company_name"`
	Kpp               string                 `json:"kpp"`
	Inn               string                 `json:"inn"`
	Okpo              string                 `json:"okpo"`
	Okdp              string                 `json:"okdp"`
	Ogrn              string                 `json:"ogrn"`
	BankName          string                 `json:"bank_name"`
	BankAccount       string                 `json:"bank_account"`
	CorrAccount       string                 `json:"corr_account"`
	Bik               string                 `json:"bik"`
	PassportSeries    string                 `json:"passport_series"`
	PassportNumber    string                 `json:"passport_number"`
	PassportDate      string                 `json:"passport_date"`
	PassportWho       string                 `json:"passport_who"`
	Birthday          string                 `json:"birthday"`
	Comment           string                 `json:"comment"`
	Expenditure       float64                `json:"expenditure"`
}

// ClientGroup represents a client group
type ClientGroup struct {
	ID                int       `json:"id"`
	Title             string    `json:"title"`
	Discount          float64   `json:"discount"`
	DiscountDescription string  `json:"discount_description"`
	IsDefault         bool      `json:"is_default"`
	ClientsCount      int       `json:"clients_count"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// ClientCreateRequest represents a request to create a client
type ClientCreateRequest struct {
	Name              string                 `json:"name"`
	Email             string                 `json:"email"`
	Phone             string                 `json:"phone,omitempty"`
	Surname           string                 `json:"surname,omitempty"`
	MiddleName        string                 `json:"middlename,omitempty"`
	Subscribe         bool                   `json:"subscribe,omitempty"`
	ClientGroupID     int                    `json:"client_group_id,omitempty"`
	Password          string                 `json:"password,omitempty"`
	Comment           string                 `json:"comment,omitempty"`
	Fields            map[string]interface{} `json:"fields,omitempty"`
	ContactName       string                 `json:"contact_name,omitempty"`
	CompanyName       string                 `json:"company_name,omitempty"`
	Inn               string                 `json:"inn,omitempty"`
	Kpp               string                 `json:"kpp,omitempty"`
	BankName          string                 `json:"bank_name,omitempty"`
	BankAccount       string                 `json:"bank_account,omitempty"`
	Bik               string                 `json:"bik,omitempty"`
	Birthday          string                 `json:"birthday,omitempty"`
}

// ClientUpdateRequest represents a request to update a client
type ClientUpdateRequest struct {
	Name              *string                 `json:"name,omitempty"`
	Email             *string                 `json:"email,omitempty"`
	Phone             *string                 `json:"phone,omitempty"`
	Surname           *string                 `json:"surname,omitempty"`
	MiddleName        *string                 `json:"middlename,omitempty"`
	Subscribe         *bool                   `json:"subscribe,omitempty"`
	ClientGroupID     *int                    `json:"client_group_id,omitempty"`
	Password          *string                 `json:"password,omitempty"`
	Comment           *string                 `json:"comment,omitempty"`
	Fields            map[string]interface{}  `json:"fields,omitempty"`
	ContactName       *string                 `json:"contact_name,omitempty"`
	CompanyName       *string                 `json:"company_name,omitempty"`
	Inn               *string                 `json:"inn,omitempty"`
	Kpp               *string                 `json:"kpp,omitempty"`
	BankName          *string                 `json:"bank_name,omitempty"`
	BankAccount       *string                 `json:"bank_account,omitempty"`
	Bik               *string                 `json:"bik,omitempty"`
	Birthday          *string                 `json:"birthday,omitempty"`
	Bonus             *float64                `json:"bonus,omitempty"`
	Discount          *float64                `json:"discount,omitempty"`
}

// ClientGroupRequest represents a request to create or update a client group
type ClientGroupRequest struct {
	Title               string  `json:"title"`
	Discount            float64 `json:"discount,omitempty"`
	DiscountDescription string  `json:"discount_description,omitempty"`
	IsDefault           bool    `json:"is_default,omitempty"`
}

// List retrieves a list of clients
func (r *ClientsResource) List(ctx context.Context, params *ListParams) ([]ClientModel, error) {
	var clients []ClientModel
	queryParams := params.ToQueryParams()
	err := r.client.get(ctx, "clients.json", queryParams, &clients)
	if err != nil {
		return nil, err
	}
	return clients, nil
}

// Get retrieves a single client by ID
func (r *ClientsResource) Get(ctx context.Context, id int) (*ClientModel, error) {
	var client ClientModel
	endpoint := fmt.Sprintf("clients/%d.json", id)
	err := r.client.get(ctx, endpoint, nil, &client)
	if err != nil {
		return nil, err
	}
	return &client, nil
}

// Create creates a new client
func (r *ClientsResource) Create(ctx context.Context, req *ClientCreateRequest) (*ClientModel, error) {
	var client ClientModel
	err := r.client.post(ctx, "clients.json", map[string]interface{}{"client": req}, &client)
	if err != nil {
		return nil, err
	}
	return &client, nil
}

// Update updates an existing client
func (r *ClientsResource) Update(ctx context.Context, id int, req *ClientUpdateRequest) (*ClientModel, error) {
	var client ClientModel
	endpoint := fmt.Sprintf("clients/%d.json", id)
	err := r.client.put(ctx, endpoint, map[string]interface{}{"client": req}, &client)
	if err != nil {
		return nil, err
	}
	return &client, nil
}

// Delete deletes a client
func (r *ClientsResource) Delete(ctx context.Context, id int) error {
	endpoint := fmt.Sprintf("clients/%d.json", id)
	return r.client.delete(ctx, endpoint)
}

// GetOrders retrieves all orders for a specific client
func (r *ClientsResource) GetOrders(ctx context.Context, clientID int) ([]Order, error) {
	var orders []Order
	endpoint := fmt.Sprintf("clients/%d/orders.json", clientID)
	err := r.client.get(ctx, endpoint, nil, &orders)
	if err != nil {
		return nil, err
	}
	return orders, nil
}

// GetGroups retrieves a list of all client groups
func (r *ClientsResource) GetGroups(ctx context.Context) ([]ClientGroup, error) {
	var groups []ClientGroup
	err := r.client.get(ctx, "client_groups.json", nil, &groups)
	if err != nil {
		return nil, err
	}
	return groups, nil
}

// GetGroup retrieves a single client group by ID
func (r *ClientsResource) GetGroup(ctx context.Context, id int) (*ClientGroup, error) {
	var group ClientGroup
	endpoint := fmt.Sprintf("client_groups/%d.json", id)
	err := r.client.get(ctx, endpoint, nil, &group)
	if err != nil {
		return nil, err
	}
	return &group, nil
}

// CreateGroup creates a new client group
func (r *ClientsResource) CreateGroup(ctx context.Context, req *ClientGroupRequest) (*ClientGroup, error) {
	var group ClientGroup
	err := r.client.post(ctx, "client_groups.json", map[string]interface{}{"client_group": req}, &group)
	if err != nil {
		return nil, err
	}
	return &group, nil
}

// UpdateGroup updates an existing client group
func (r *ClientsResource) UpdateGroup(ctx context.Context, id int, req *ClientGroupRequest) (*ClientGroup, error) {
	var group ClientGroup
	endpoint := fmt.Sprintf("client_groups/%d.json", id)
	err := r.client.put(ctx, endpoint, map[string]interface{}{"client_group": req}, &group)
	if err != nil {
		return nil, err
	}
	return &group, nil
}

// DeleteGroup deletes a client group
func (r *ClientsResource) DeleteGroup(ctx context.Context, id int) error {
	endpoint := fmt.Sprintf("client_groups/%d.json", id)
	return r.client.delete(ctx, endpoint)
}
