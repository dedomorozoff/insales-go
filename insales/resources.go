package insales

import (
	"context"
	"fmt"
	"time"
)

// CollectionsResource handles operations related to collections
type CollectionsResource struct {
	client *Client
}

// Collection represents an InSales collection
type Collection struct {
	ID               int       `json:"id"`
	Title            string    `json:"title"`
	Description      string    `json:"description"`
	ParentID         int       `json:"parent_id"`
	Position         int       `json:"position"`
	IsHidden         bool      `json:"is_hidden"`
	IsSmartCollection bool     `json:"is_smart"`
	PermaLink        string    `json:"permalink"`
	SeoTitle         string    `json:"seo_title"`
	SeoDescription   string    `json:"seo_description"`
	SeoKeywords      string    `json:"seo_keywords"`
	ProductsCount    int       `json:"products_count"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
	ImageURL         string    `json:"image_url"`
}

// CollectionCreateRequest represents a request to create a collection
type CollectionCreateRequest struct {
	Title            string `json:"title"`
	Description      string `json:"description,omitempty"`
	ParentID         int    `json:"parent_id,omitempty"`
	Position         int    `json:"position,omitempty"`
	IsHidden         bool   `json:"is_hidden,omitempty"`
	IsSmartCollection bool  `json:"is_smart,omitempty"`
	PermaLink        string `json:"permalink,omitempty"`
	SeoTitle         string `json:"seo_title,omitempty"`
	SeoDescription   string `json:"seo_description,omitempty"`
	SeoKeywords      string `json:"seo_keywords,omitempty"`
}

// CollectionUpdateRequest represents a request to update a collection
type CollectionUpdateRequest struct {
	Title            *string `json:"title,omitempty"`
	Description      *string `json:"description,omitempty"`
	ParentID         *int    `json:"parent_id,omitempty"`
	Position         *int    `json:"position,omitempty"`
	IsHidden         *bool   `json:"is_hidden,omitempty"`
	IsSmartCollection *bool  `json:"is_smart,omitempty"`
	PermaLink        *string `json:"permalink,omitempty"`
	SeoTitle         *string `json:"seo_title,omitempty"`
	SeoDescription   *string `json:"seo_description,omitempty"`
	SeoKeywords      *string `json:"seo_keywords,omitempty"`
}

// List retrieves a list of collections
func (r *CollectionsResource) List(ctx context.Context, params *ListParams) ([]Collection, error) {
	var collections []Collection
	queryParams := params.ToQueryParams()
	err := r.client.get(ctx, "collections.json", queryParams, &collections)
	if err != nil {
		return nil, err
	}
	return collections, nil
}

// Get retrieves a single collection by ID
func (r *CollectionsResource) Get(ctx context.Context, id int) (*Collection, error) {
	var collection Collection
	endpoint := fmt.Sprintf("collections/%d.json", id)
	err := r.client.get(ctx, endpoint, nil, &collection)
	if err != nil {
		return nil, err
	}
	return &collection, nil
}

// Create creates a new collection
func (r *CollectionsResource) Create(ctx context.Context, req *CollectionCreateRequest) (*Collection, error) {
	var collection Collection
	err := r.client.post(ctx, "collections.json", map[string]interface{}{"collection": req}, &collection)
	if err != nil {
		return nil, err
	}
	return &collection, nil
}

// Update updates an existing collection
func (r *CollectionsResource) Update(ctx context.Context, id int, req *CollectionUpdateRequest) (*Collection, error) {
	var collection Collection
	endpoint := fmt.Sprintf("collections/%d.json", id)
	err := r.client.put(ctx, endpoint, map[string]interface{}{"collection": req}, &collection)
	if err != nil {
		return nil, err
	}
	return &collection, nil
}

// Delete deletes a collection
func (r *CollectionsResource) Delete(ctx context.Context, id int) error {
	endpoint := fmt.Sprintf("collections/%d.json", id)
	return r.client.delete(ctx, endpoint)
}

// CouponsResource handles operations related to coupons
type CouponsResource struct {
	client *Client
}

// Coupon represents an InSales coupon
type Coupon struct {
	ID              int       `json:"id"`
	Code            string    `json:"code"`
	Discount        float64   `json:"discount"`
	TypeID          int       `json:"type_id"`
	ActsOnce        bool      `json:"acts_once"`
	IsPercentage    bool      `json:"is_percentage"`
	MinPrice        float64   `json:"min_price"`
	DeadlineAt      time.Time `json:"deadline_at"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
	Description     string    `json:"description"`
	ForFirstOrder   bool      `json:"for_first_order"`
	TimesUsed       int       `json:"times_used"`
	TimesUsedLimit  int       `json:"times_used_limit"`
}

// CouponCreateRequest represents a request to create a coupon
type CouponCreateRequest struct {
	Code            string    `json:"code"`
	Discount        float64   `json:"discount"`
	TypeID          int       `json:"type_id,omitempty"`
	ActsOnce        bool      `json:"acts_once,omitempty"`
	IsPercentage    bool      `json:"is_percentage,omitempty"`
	MinPrice        float64   `json:"min_price,omitempty"`
	DeadlineAt      time.Time `json:"deadline_at,omitempty"`
	Description     string    `json:"description,omitempty"`
	ForFirstOrder   bool      `json:"for_first_order,omitempty"`
	TimesUsedLimit  int       `json:"times_used_limit,omitempty"`
}

// CouponUpdateRequest represents a request to update a coupon
type CouponUpdateRequest struct {
	Code            *string    `json:"code,omitempty"`
	Discount        *float64   `json:"discount,omitempty"`
	TypeID          *int       `json:"type_id,omitempty"`
	ActsOnce        *bool      `json:"acts_once,omitempty"`
	IsPercentage    *bool      `json:"is_percentage,omitempty"`
	MinPrice        *float64   `json:"min_price,omitempty"`
	DeadlineAt      *time.Time `json:"deadline_at,omitempty"`
	Description     *string    `json:"description,omitempty"`
	ForFirstOrder   *bool      `json:"for_first_order,omitempty"`
	TimesUsedLimit  *int       `json:"times_used_limit,omitempty"`
}

// List retrieves a list of coupons
func (r *CouponsResource) List(ctx context.Context, params *ListParams) ([]Coupon, error) {
	var coupons []Coupon
	queryParams := params.ToQueryParams()
	err := r.client.get(ctx, "coupons.json", queryParams, &coupons)
	if err != nil {
		return nil, err
	}
	return coupons, nil
}

// Get retrieves a single coupon by ID
func (r *CouponsResource) Get(ctx context.Context, id int) (*Coupon, error) {
	var coupon Coupon
	endpoint := fmt.Sprintf("coupons/%d.json", id)
	err := r.client.get(ctx, endpoint, nil, &coupon)
	if err != nil {
		return nil, err
	}
	return &coupon, nil
}

// Create creates a new coupon
func (r *CouponsResource) Create(ctx context.Context, req *CouponCreateRequest) (*Coupon, error) {
	var coupon Coupon
	err := r.client.post(ctx, "coupons.json", map[string]interface{}{"coupon": req}, &coupon)
	if err != nil {
		return nil, err
	}
	return &coupon, nil
}

// Update updates an existing coupon
func (r *CouponsResource) Update(ctx context.Context, id int, req *CouponUpdateRequest) (*Coupon, error) {
	var coupon Coupon
	endpoint := fmt.Sprintf("coupons/%d.json", id)
	err := r.client.put(ctx, endpoint, map[string]interface{}{"coupon": req}, &coupon)
	if err != nil {
		return nil, err
	}
	return &coupon, nil
}

// Delete deletes a coupon
func (r *CouponsResource) Delete(ctx context.Context, id int) error {
	endpoint := fmt.Sprintf("coupons/%d.json", id)
	return r.client.delete(ctx, endpoint)
}

// FilesResource handles operations related to files
type FilesResource struct {
	client *Client
}

// File represents an InSales file
type File struct {
	ID          int       `json:"id"`
	Description string    `json:"description"`
	FileName    string    `json:"file_name"`
	FileSize    int64     `json:"file_size"`
	FileURL     string    `json:"file_url"`
	TypeName    string    `json:"type_name"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// FileUploadRequest represents a request to upload a file
type FileUploadRequest struct {
	Description string `json:"description,omitempty"`
	URL         string `json:"url,omitempty"`
	Filename    string `json:"filename,omitempty"`
	Attachment  string `json:"attachment,omitempty"`
}

// FileUpdateRequest represents a request to update a file
type FileUpdateRequest struct {
	Description *string `json:"description,omitempty"`
}

// List retrieves a list of files
func (r *FilesResource) List(ctx context.Context, params *ListParams) ([]File, error) {
	var files []File
	queryParams := params.ToQueryParams()
	err := r.client.get(ctx, "files.json", queryParams, &files)
	if err != nil {
		return nil, err
	}
	return files, nil
}

// Get retrieves a single file by ID
func (r *FilesResource) Get(ctx context.Context, id int) (*File, error) {
	var file File
	endpoint := fmt.Sprintf("files/%d.json", id)
	err := r.client.get(ctx, endpoint, nil, &file)
	if err != nil {
		return nil, err
	}
	return &file, nil
}

// Upload uploads a new file
func (r *FilesResource) Upload(ctx context.Context, req *FileUploadRequest) (*File, error) {
	var file File
	err := r.client.post(ctx, "files.json", map[string]interface{}{"file": req}, &file)
	if err != nil {
		return nil, err
	}
	return &file, nil
}

// Update updates an existing file
func (r *FilesResource) Update(ctx context.Context, id int, req *FileUpdateRequest) (*File, error) {
	var file File
	endpoint := fmt.Sprintf("files/%d.json", id)
	err := r.client.put(ctx, endpoint, map[string]interface{}{"file": req}, &file)
	if err != nil {
		return nil, err
	}
	return &file, nil
}

// Delete deletes a file
func (r *FilesResource) Delete(ctx context.Context, id int) error {
	endpoint := fmt.Sprintf("files/%d.json", id)
	return r.client.delete(ctx, endpoint)
}

// ChargesResource handles operations related to application charges
type ChargesResource struct {
	client *Client
}

// Charge represents an InSales application charge
type Charge struct {
	ID             int       `json:"id"`
	Name           string    `json:"name"`
	Price          float64   `json:"price"`
	Status         string    `json:"status"`
	Test           bool      `json:"test"`
	ActivatedOn    time.Time `json:"activated_on"`
	BillingOn      time.Time `json:"billing_on"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
	TrialDays      int       `json:"trial_days"`
	TrialEndsOn    time.Time `json:"trial_ends_on"`
	CancelledOn    time.Time `json:"cancelled_on"`
	ReturnURL      string    `json:"return_url"`
	ConfirmationURL string   `json:"confirmation_url"`
}

// ChargeCreateRequest represents a request to create a charge
type ChargeCreateRequest struct {
	Name      string  `json:"name"`
	Price     float64 `json:"price"`
	Test      bool    `json:"test,omitempty"`
	TrialDays int     `json:"trial_days,omitempty"`
	ReturnURL string  `json:"return_url,omitempty"`
}

// ChargeUpdateRequest represents a request to update a charge
type ChargeUpdateRequest struct {
	Name      *string  `json:"name,omitempty"`
	Price     *float64 `json:"price,omitempty"`
	TrialDays *int     `json:"trial_days,omitempty"`
}

// List retrieves a list of charges
func (r *ChargesResource) List(ctx context.Context, params *ListParams) ([]Charge, error) {
	var charges []Charge
	queryParams := params.ToQueryParams()
	err := r.client.get(ctx, "recurring_application_charges.json", queryParams, &charges)
	if err != nil {
		return nil, err
	}
	return charges, nil
}

// Get retrieves a single charge by ID
func (r *ChargesResource) Get(ctx context.Context, id int) (*Charge, error) {
	var charge Charge
	endpoint := fmt.Sprintf("recurring_application_charges/%d.json", id)
	err := r.client.get(ctx, endpoint, nil, &charge)
	if err != nil {
		return nil, err
	}
	return &charge, nil
}

// Create creates a new charge
func (r *ChargesResource) Create(ctx context.Context, req *ChargeCreateRequest) (*Charge, error) {
	var charge Charge
	err := r.client.post(ctx, "recurring_application_charges.json", map[string]interface{}{"recurring_application_charge": req}, &charge)
	if err != nil {
		return nil, err
	}
	return &charge, nil
}

// Activate activates a charge
func (r *ChargesResource) Activate(ctx context.Context, id int) (*Charge, error) {
	var charge Charge
	endpoint := fmt.Sprintf("recurring_application_charges/%d/activate.json", id)
	err := r.client.post(ctx, endpoint, nil, &charge)
	if err != nil {
		return nil, err
	}
	return &charge, nil
}

// Cancel cancels a charge
func (r *ChargesResource) Cancel(ctx context.Context, id int) error {
	endpoint := fmt.Sprintf("recurring_application_charges/%d.json", id)
	return r.client.delete(ctx, endpoint)
}
