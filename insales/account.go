package insales

import (
	"context"
	"time"
)

// AccountResource handles operations related to account
type AccountResource struct {
	client *Client
}

// Account represents an InSales account
type Account struct {
	ID                    int       `json:"id"`
	Title                 string    `json:"title"`
	Domain                string    `json:"domain"`
	Email                 string    `json:"email"`
	Phone                 string    `json:"phone"`
	Description           string    `json:"description"`
	Currency              string    `json:"currency"`
	Locale                string    `json:"locale"`
	TimeZone              string    `json:"time_zone"`
	Status                string    `json:"status"`
	Plan                  string    `json:"plan"`
	CreatedAt             time.Time `json:"created_at"`
	UpdatedAt             time.Time `json:"updated_at"`
	Owner                 string    `json:"owner"`
	OwnerEmail            string    `json:"owner_email"`
	Country               string    `json:"country"`
	City                  string    `json:"city"`
	Address               string    `json:"address"`
	Zip                   string    `json:"zip"`
	NotificationEmail     string    `json:"notification_email"`
	GoogleAnalyticsID     string    `json:"google_analytics_id"`
	YandexMetrikaID       string    `json:"yandex_metrika_id"`
	FaviconURL            string    `json:"favicon_url"`
	LogoURL               string    `json:"logo_url"`
	MoneyFormat           string    `json:"money_format"`
	MoneyWithCurrencyFormat string  `json:"money_with_currency_format"`
	WeightUnit            string    `json:"weight_unit"`
	OrdersCount           int       `json:"orders_count"`
	ProductsCount         int       `json:"products_count"`
	ClientsCount          int       `json:"clients_count"`
}

// AccountUpdateRequest represents a request to update account settings
type AccountUpdateRequest struct {
	Title                 *string `json:"title,omitempty"`
	Email                 *string `json:"email,omitempty"`
	Phone                 *string `json:"phone,omitempty"`
	Description           *string `json:"description,omitempty"`
	NotificationEmail     *string `json:"notification_email,omitempty"`
	GoogleAnalyticsID     *string `json:"google_analytics_id,omitempty"`
	YandexMetrikaID       *string `json:"yandex_metrika_id,omitempty"`
	Country               *string `json:"country,omitempty"`
	City                  *string `json:"city,omitempty"`
	Address               *string `json:"address,omitempty"`
	Zip                   *string `json:"zip,omitempty"`
}

// Get retrieves the account information
func (r *AccountResource) Get(ctx context.Context) (*Account, error) {
	var account Account
	err := r.client.get(ctx, "account.json", nil, &account)
	if err != nil {
		return nil, err
	}
	return &account, nil
}

// Update updates the account settings
func (r *AccountResource) Update(ctx context.Context, req *AccountUpdateRequest) (*Account, error) {
	var account Account
	err := r.client.put(ctx, "account.json", req, &account)
	if err != nil {
		return nil, err
	}
	return &account, nil
}
