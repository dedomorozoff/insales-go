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
		Debug:       true,
	})
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}

	ctx := context.Background()

	// Create a new product
	fmt.Println("=== Creating New Product ===")
	newProduct, err := client.Products.Create(ctx, &insales.ProductCreateRequest{
		Title:            "Go SDK Test Product",
		Description:      "This is a test product created via InSales Go SDK",
		ShortDescription: "Test product",
		Price:            1999.99,
		SKU:              "GO-SDK-001",
		Available:        true,
		Weight:           0.5,
	})
	if err != nil {
		log.Fatalf("Failed to create product: %v", err)
	}
	fmt.Printf("Created product: ID=%d, Title=%s, Price=%.2f\n\n",
		newProduct.ID, newProduct.Title, newProduct.Price)

	productID := newProduct.ID

	// Get product by ID
	fmt.Println("=== Getting Product by ID ===")
	product, err := client.Products.Get(ctx, productID)
	if err != nil {
		log.Fatalf("Failed to get product: %v", err)
	}
	fmt.Printf("Product: %s\n", product.Title)
	fmt.Printf("  Price: %.2f\n", product.Price)
	fmt.Printf("  SKU: %s\n", product.SKU)
	fmt.Printf("  Available: %v\n", product.Available)
	fmt.Printf("  Created: %s\n\n", product.CreatedAt.Format("2006-01-02 15:04:05"))

	// Update product
	fmt.Println("=== Updating Product ===")
	newTitle := "Updated Go SDK Test Product"
	newPrice := 2499.99
	updatedProduct, err := client.Products.Update(ctx, productID, &insales.ProductUpdateRequest{
		Title: &newTitle,
		Price: &newPrice,
	})
	if err != nil {
		log.Fatalf("Failed to update product: %v", err)
	}
	fmt.Printf("Updated product: %s - %.2f\n\n", updatedProduct.Title, updatedProduct.Price)

	// Create variants
	fmt.Println("=== Creating Product Variants ===")
	variantSizes := []string{"S", "M", "L", "XL"}
	for _, size := range variantSizes {
		variant, err := client.Products.CreateVariant(ctx, productID, &insales.VariantCreateRequest{
			Title:    fmt.Sprintf("Size %s", size),
			Price:    updatedProduct.Price,
			SKU:      fmt.Sprintf("%s-%s", updatedProduct.SKU, size),
			Quantity: 10,
			Option1:  size,
		})
		if err != nil {
			log.Printf("Failed to create variant %s: %v", size, err)
			continue
		}
		fmt.Printf("  Created variant: %s (ID: %d, SKU: %s)\n",
			variant.Title, variant.ID, variant.SKU)
	}
	fmt.Println()

	// Get all variants
	fmt.Println("=== Getting Product Variants ===")
	variants, err := client.Products.GetVariants(ctx, productID)
	if err != nil {
		log.Fatalf("Failed to get variants: %v", err)
	}
	fmt.Printf("Found %d variants:\n", len(variants))
	for _, variant := range variants {
		fmt.Printf("  - [%d] %s - SKU: %s, Quantity: %d, Price: %.2f\n",
			variant.ID, variant.Title, variant.SKU, variant.Quantity, variant.Price)
	}
	fmt.Println()

	// Update first variant
	if len(variants) > 0 {
		fmt.Println("=== Updating First Variant ===")
		firstVariant := variants[0]
		newQuantity := 25
		updatedVariant, err := client.Products.UpdateVariant(ctx, productID, firstVariant.ID,
			&insales.VariantUpdateRequest{
				Quantity: &newQuantity,
			})
		if err != nil {
			log.Printf("Failed to update variant: %v", err)
		} else {
			fmt.Printf("Updated variant %s: quantity %d -> %d\n\n",
				updatedVariant.Title, firstVariant.Quantity, updatedVariant.Quantity)
		}
	}

	// Upload product image
	fmt.Println("=== Uploading Product Image ===")
	image, err := client.Products.UploadImage(ctx, productID, &insales.ImageUploadRequest{
		URL:      "https://via.placeholder.com/800x600.png?text=Go+SDK+Product",
		Title:    "Product Main Image",
		Position: 1,
	})
	if err != nil {
		log.Printf("Failed to upload image: %v", err)
	} else {
		fmt.Printf("Uploaded image: ID=%d\n", image.ID)
		fmt.Printf("  Original URL: %s\n", image.OriginalURL)
		fmt.Printf("  Large URL: %s\n", image.LargeURL)
		fmt.Printf("  Medium URL: %s\n\n", image.MediumURL)
	}

	// Get all product images
	fmt.Println("=== Getting Product Images ===")
	images, err := client.Products.GetImages(ctx, productID)
	if err != nil {
		log.Fatalf("Failed to get images: %v", err)
	}
	fmt.Printf("Found %d images:\n", len(images))
	for _, img := range images {
		fmt.Printf("  - [%d] %s (Position: %d)\n", img.ID, img.Title, img.Position)
	}
	fmt.Println()

	// List all products with pagination
	fmt.Println("=== Listing All Products ===")
	allProducts, err := client.Products.List(ctx, &insales.ListParams{
		Page:    1,
		PerPage: 10,
	})
	if err != nil {
		log.Fatalf("Failed to list products: %v", err)
	}
	fmt.Printf("Found %d products (page 1):\n", len(allProducts))
	for _, p := range allProducts {
		fmt.Printf("  - [%d] %s - %.2f\n", p.ID, p.Title, p.Price)
	}
	fmt.Println()

	// Search products by title
	fmt.Println("=== Searching Products ===")
	searchResults, err := client.Products.List(ctx, &insales.ListParams{
		Filters: map[string]string{
			"title": "Go SDK",
		},
	})
	if err != nil {
		log.Fatalf("Failed to search products: %v", err)
	}
	fmt.Printf("Found %d products matching 'Go SDK':\n", len(searchResults))
	for _, p := range searchResults {
		fmt.Printf("  - [%d] %s\n", p.ID, p.Title)
	}
	fmt.Println()

	// Cleanup: Delete the test product
	fmt.Println("=== Cleaning Up ===")
	fmt.Printf("Do you want to delete the test product (ID: %d)? [y/N]: ", productID)
	var response string
	fmt.Scanln(&response)
	if response == "y" || response == "Y" {
		err = client.Products.Delete(ctx, productID)
		if err != nil {
			log.Fatalf("Failed to delete product: %v", err)
		}
		fmt.Printf("Product %d deleted successfully\n", productID)
	} else {
		fmt.Println("Product not deleted. You can delete it manually later.")
	}

	// Check API rate limits
	limits := client.GetCallLimits()
	if limits.Max > 0 {
		fmt.Printf("\n=== API Rate Limits ===\n")
		fmt.Printf("API Calls: %d/%d (remaining: %d)\n",
			limits.Current, limits.Max, limits.Remaining)
	}
}
