package insales

import (
	"context"
	"fmt"
	"time"
)

// ProductsResource handles operations related to products
type ProductsResource struct {
	client *Client
}

// Product represents an InSales product
type Product struct {
	ID                  int                `json:"id"`
	Title               string             `json:"title"`
	Description         string             `json:"description"`
	ShortDescription    string             `json:"short_description"`
	Price               float64            `json:"price"`
	OldPrice            float64            `json:"old_price"`
	SKU                 string             `json:"sku"`
	Barcode             string             `json:"barcode"`
	Weight              float64            `json:"weight"`
	Width               float64            `json:"width"`
	Height              float64            `json:"height"`
	Length              float64            `json:"length"`
	IsHidden            bool               `json:"is_hidden"`
	Available           bool               `json:"available"`
	Archived            bool               `json:"archived"`
	CategoryID          int                `json:"category_id"`
	VendorCode          string             `json:"vendor_code"`
	SortWeight          int                `json:"sort_weight"`
	CreatedAt           time.Time          `json:"created_at"`
	UpdatedAt           time.Time          `json:"updated_at"`
	HTML                string             `json:"html"`
	PermalinkURL        string             `json:"permalink_url"`
	Canonical           string             `json:"canonical"`
	Unit                string             `json:"unit"`
	SalePrice           float64            `json:"sale_price"`
	Variants            []Variant          `json:"variants,omitempty"`
	Images              []ProductImage     `json:"images,omitempty"`
	OptionNames         []OptionName       `json:"option_names,omitempty"`
	Properties          []ProductProperty  `json:"properties,omitempty"`
	Characteristics     []Characteristic   `json:"characteristics,omitempty"`
}

// Variant represents a product variant
type Variant struct {
	ID              int       `json:"id"`
	ProductID       int       `json:"product_id"`
	Title           string    `json:"title"`
	Price           float64   `json:"price"`
	OldPrice        float64   `json:"old_price"`
	SKU             string    `json:"sku"`
	Barcode         string    `json:"barcode"`
	Quantity        int       `json:"quantity"`
	Weight          float64   `json:"weight"`
	Width           float64   `json:"width"`
	Height          float64   `json:"height"`
	Length          float64   `json:"length"`
	Available       bool      `json:"available"`
	ImageID         int       `json:"image_id"`
	CostPrice       float64   `json:"cost_price"`
	Option1         string    `json:"option1,omitempty"`
	Option2         string    `json:"option2,omitempty"`
	Option3         string    `json:"option3,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// ProductImage represents a product image
type ProductImage struct {
	ID         int       `json:"id"`
	ProductID  int       `json:"product_id"`
	OriginalURL string   `json:"original_url"`
	LargeURL   string    `json:"large_url"`
	MediumURL  string    `json:"medium_url"`
	SmallURL   string    `json:"small_url"`
	ThumbURL   string    `json:"thumb_url"`
	Position   int       `json:"position"`
	Title      string    `json:"title"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// OptionName represents a product option name
type OptionName struct {
	ID         int       `json:"id"`
	ProductID  int       `json:"product_id"`
	Position   int       `json:"position"`
	Title      string    `json:"title"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// ProductProperty represents a product property
type ProductProperty struct {
	ID         int       `json:"id"`
	ProductID  int       `json:"product_id"`
	PropertyID int       `json:"property_id"`
	Value      string    `json:"value"`
	Position   int       `json:"position"`
	Title      string    `json:"title"`
	PermaLink  string    `json:"permalink"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// Characteristic represents a product characteristic
type Characteristic struct {
	ID               int       `json:"id"`
	ProductID        int       `json:"product_id"`
	PropertyID       int       `json:"property_id"`
	Title            string    `json:"title"`
	PermaLink        string    `json:"permalink"`
	Position         int       `json:"position"`
	PropertyTitle    string    `json:"property_title"`
	PropertyPermaLink string   `json:"property_permalink"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// ProductCreateRequest represents a request to create a product
type ProductCreateRequest struct {
	Title            string             `json:"title"`
	Description      string             `json:"description,omitempty"`
	ShortDescription string             `json:"short_description,omitempty"`
	Price            float64            `json:"price"`
	OldPrice         float64            `json:"old_price,omitempty"`
	SKU              string             `json:"sku,omitempty"`
	Barcode          string             `json:"barcode,omitempty"`
	Weight           float64            `json:"weight,omitempty"`
	Width            float64            `json:"width,omitempty"`
	Height           float64            `json:"height,omitempty"`
	Length           float64            `json:"length,omitempty"`
	IsHidden         bool               `json:"is_hidden,omitempty"`
	Available        bool               `json:"available,omitempty"`
	CategoryID       int                `json:"category_id,omitempty"`
	VendorCode       string             `json:"vendor_code,omitempty"`
	Unit             string             `json:"unit,omitempty"`
}

// ProductUpdateRequest represents a request to update a product
type ProductUpdateRequest struct {
	Title            *string  `json:"title,omitempty"`
	Description      *string  `json:"description,omitempty"`
	ShortDescription *string  `json:"short_description,omitempty"`
	Price            *float64 `json:"price,omitempty"`
	OldPrice         *float64 `json:"old_price,omitempty"`
	SKU              *string  `json:"sku,omitempty"`
	Barcode          *string  `json:"barcode,omitempty"`
	Weight           *float64 `json:"weight,omitempty"`
	Width            *float64 `json:"width,omitempty"`
	Height           *float64 `json:"height,omitempty"`
	Length           *float64 `json:"length,omitempty"`
	IsHidden         *bool    `json:"is_hidden,omitempty"`
	Available        *bool    `json:"available,omitempty"`
	Archived         *bool    `json:"archived,omitempty"`
	CategoryID       *int     `json:"category_id,omitempty"`
	VendorCode       *string  `json:"vendor_code,omitempty"`
	Unit             *string  `json:"unit,omitempty"`
}

// VariantCreateRequest represents a request to create a variant
type VariantCreateRequest struct {
	Title     string  `json:"title,omitempty"`
	Price     float64 `json:"price"`
	OldPrice  float64 `json:"old_price,omitempty"`
	SKU       string  `json:"sku,omitempty"`
	Barcode   string  `json:"barcode,omitempty"`
	Quantity  int     `json:"quantity,omitempty"`
	Weight    float64 `json:"weight,omitempty"`
	Width     float64 `json:"width,omitempty"`
	Height    float64 `json:"height,omitempty"`
	Length    float64 `json:"length,omitempty"`
	Available bool    `json:"available,omitempty"`
	ImageID   int     `json:"image_id,omitempty"`
	CostPrice float64 `json:"cost_price,omitempty"`
	Option1   string  `json:"option1,omitempty"`
	Option2   string  `json:"option2,omitempty"`
	Option3   string  `json:"option3,omitempty"`
}

// VariantUpdateRequest represents a request to update a variant
type VariantUpdateRequest struct {
	Title     *string  `json:"title,omitempty"`
	Price     *float64 `json:"price,omitempty"`
	OldPrice  *float64 `json:"old_price,omitempty"`
	SKU       *string  `json:"sku,omitempty"`
	Barcode   *string  `json:"barcode,omitempty"`
	Quantity  *int     `json:"quantity,omitempty"`
	Weight    *float64 `json:"weight,omitempty"`
	Width     *float64 `json:"width,omitempty"`
	Height    *float64 `json:"height,omitempty"`
	Length    *float64 `json:"length,omitempty"`
	Available *bool    `json:"available,omitempty"`
	ImageID   *int     `json:"image_id,omitempty"`
	CostPrice *float64 `json:"cost_price,omitempty"`
	Option1   *string  `json:"option1,omitempty"`
	Option2   *string  `json:"option2,omitempty"`
	Option3   *string  `json:"option3,omitempty"`
}

// ImageUploadRequest represents a request to upload an image
type ImageUploadRequest struct {
	URL      string `json:"url,omitempty"`
	Filename string `json:"filename,omitempty"`
	Position int    `json:"position,omitempty"`
	Title    string `json:"title,omitempty"`
	Src      string `json:"src,omitempty"`
}

// List retrieves a list of products
func (r *ProductsResource) List(ctx context.Context, params *ListParams) ([]Product, error) {
	var products []Product
	queryParams := params.ToQueryParams()
	err := r.client.get(ctx, "products.json", queryParams, &products)
	if err != nil {
		return nil, err
	}
	return products, nil
}

// Get retrieves a single product by ID
func (r *ProductsResource) Get(ctx context.Context, id int) (*Product, error) {
	var product Product
	endpoint := fmt.Sprintf("products/%d.json", id)
	err := r.client.get(ctx, endpoint, nil, &product)
	if err != nil {
		return nil, err
	}
	return &product, nil
}

// Create creates a new product
func (r *ProductsResource) Create(ctx context.Context, req *ProductCreateRequest) (*Product, error) {
	var product Product
	err := r.client.post(ctx, "products.json", map[string]interface{}{"product": req}, &product)
	if err != nil {
		return nil, err
	}
	return &product, nil
}

// Update updates an existing product
func (r *ProductsResource) Update(ctx context.Context, id int, req *ProductUpdateRequest) (*Product, error) {
	var product Product
	endpoint := fmt.Sprintf("products/%d.json", id)
	err := r.client.put(ctx, endpoint, map[string]interface{}{"product": req}, &product)
	if err != nil {
		return nil, err
	}
	return &product, nil
}

// Delete deletes a product
func (r *ProductsResource) Delete(ctx context.Context, id int) error {
	endpoint := fmt.Sprintf("products/%d.json", id)
	return r.client.delete(ctx, endpoint)
}

// GetVariants retrieves all variants for a product
func (r *ProductsResource) GetVariants(ctx context.Context, productID int) ([]Variant, error) {
	var variants []Variant
	endpoint := fmt.Sprintf("products/%d/variants.json", productID)
	err := r.client.get(ctx, endpoint, nil, &variants)
	if err != nil {
		return nil, err
	}
	return variants, nil
}

// CreateVariant creates a new variant for a product
func (r *ProductsResource) CreateVariant(ctx context.Context, productID int, req *VariantCreateRequest) (*Variant, error) {
	var variant Variant
	endpoint := fmt.Sprintf("products/%d/variants.json", productID)
	err := r.client.post(ctx, endpoint, map[string]interface{}{"variant": req}, &variant)
	if err != nil {
		return nil, err
	}
	return &variant, nil
}

// UpdateVariant updates an existing variant
func (r *ProductsResource) UpdateVariant(ctx context.Context, productID, variantID int, req *VariantUpdateRequest) (*Variant, error) {
	var variant Variant
	endpoint := fmt.Sprintf("products/%d/variants/%d.json", productID, variantID)
	err := r.client.put(ctx, endpoint, map[string]interface{}{"variant": req}, &variant)
	if err != nil {
		return nil, err
	}
	return &variant, nil
}

// DeleteVariant deletes a variant
func (r *ProductsResource) DeleteVariant(ctx context.Context, productID, variantID int) error {
	endpoint := fmt.Sprintf("products/%d/variants/%d.json", productID, variantID)
	return r.client.delete(ctx, endpoint)
}

// GetImages retrieves all images for a product
func (r *ProductsResource) GetImages(ctx context.Context, productID int) ([]ProductImage, error) {
	var images []ProductImage
	endpoint := fmt.Sprintf("products/%d/images.json", productID)
	err := r.client.get(ctx, endpoint, nil, &images)
	if err != nil {
		return nil, err
	}
	return images, nil
}

// UploadImage uploads an image for a product
func (r *ProductsResource) UploadImage(ctx context.Context, productID int, req *ImageUploadRequest) (*ProductImage, error) {
	var image ProductImage
	endpoint := fmt.Sprintf("products/%d/images.json", productID)
	err := r.client.post(ctx, endpoint, map[string]interface{}{"image": req}, &image)
	if err != nil {
		return nil, err
	}
	return &image, nil
}

// DeleteImage deletes an image
func (r *ProductsResource) DeleteImage(ctx context.Context, productID, imageID int) error {
	endpoint := fmt.Sprintf("products/%d/images/%d.json", productID, imageID)
	return r.client.delete(ctx, endpoint)
}
