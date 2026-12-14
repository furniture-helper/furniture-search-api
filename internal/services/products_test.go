package services

import (
	"context"
	"errors"
	customerrors "furniture-search-api/internal/errors"
	"furniture-search-api/internal/models"
	"testing"
)

type getByURLStore struct {
	ProductStore
	getByURL func(context.Context, string) (models.Product, error)
}

type correctionStore struct {
	ProductStore
	correctPageLabel func(context.Context, models.PageLabelCorrection) error
}

func (s *getByURLStore) GetByURL(ctx context.Context, url string) (models.Product, error) {
	return s.getByURL(ctx, url)
}

func (s *correctionStore) CorrectPageLabel(ctx context.Context, correction models.PageLabelCorrection) error {
	return s.correctPageLabel(ctx, correction)
}

func TestCorrectPageLabelClearsProductFieldsForNotProduct(t *testing.T) {
	title := "Chair"
	image := "https://example.com/chair.jpg"
	price := 120.5
	inStock := true
	store := &correctionStore{
		correctPageLabel: func(_ context.Context, correction models.PageLabelCorrection) error {
			if correction.ProductTitle != nil || correction.ProductImage != nil || correction.ProductPrice != nil || correction.InStock != nil {
				t.Errorf("product fields should be nil for not_product: %+v", correction)
			}
			return nil
		},
	}

	err := NewProductService(store, nil).CorrectPageLabel(context.Background(), models.PageLabelCorrection{
		Url:          "https://example.com/item",
		Content:      "page text",
		Type:         "not_product",
		ProductTitle: &title,
		ProductImage: &image,
		ProductPrice: &price,
		InStock:      &inStock,
	})
	if err != nil {
		t.Fatalf("CorrectPageLabel() error = %v", err)
	}
}

func TestGetFromUrlAddsHTTPSchemeWhenMissing(t *testing.T) {
	tests := []struct {
		name        string
		inputURL    string
		expectedURL string
	}{
		{
			name:        "adds scheme to domain",
			inputURL:    "example.com/product",
			expectedURL: "https://example.com/product",
		},
		{
			name:        "preserves HTTP scheme",
			inputURL:    "http://example.com/product",
			expectedURL: "http://example.com/product",
		},
		{
			name:        "preserves HTTPS scheme",
			inputURL:    "https://example.com/product",
			expectedURL: "https://example.com/product",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var queriedURLs []string
			store := &getByURLStore{
				getByURL: func(_ context.Context, url string) (models.Product, error) {
					queriedURLs = append(queriedURLs, url)
					return models.Product{Url: url}, nil
				},
			}

			product, err := NewProductService(store, nil).GetFromUrl(context.Background(), tt.inputURL)
			if err != nil {
				t.Fatalf("GetFromUrl() error = %v", err)
			}
			if product.Url != tt.expectedURL {
				t.Errorf("product URL = %q, want %q", product.Url, tt.expectedURL)
			}
			if len(queriedURLs) != 1 || queriedURLs[0] != tt.expectedURL {
				t.Errorf("queried URLs = %v, want [%q]", queriedURLs, tt.expectedURL)
			}
		})
	}
}

func TestGetFromUrlRetriesWithWWWVariantOnNotFound(t *testing.T) {
	tests := []struct {
		name        string
		inputURL    string
		firstURL    string
		fallbackURL string
	}{
		{
			name:        "adds www",
			inputURL:    "example.com/product",
			firstURL:    "https://example.com/product",
			fallbackURL: "https://www.example.com/product",
		},
		{
			name:        "strips www",
			inputURL:    "https://www.example.com/product",
			firstURL:    "https://www.example.com/product",
			fallbackURL: "https://example.com/product",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var queriedURLs []string
			store := &getByURLStore{
				getByURL: func(_ context.Context, url string) (models.Product, error) {
					queriedURLs = append(queriedURLs, url)
					if len(queriedURLs) == 1 {
						return models.Product{}, customerrors.NewProductNotFoundError(url)
					}
					return models.Product{Url: url}, nil
				},
			}

			product, err := NewProductService(store, nil).GetFromUrl(context.Background(), tt.inputURL)
			if err != nil {
				t.Fatalf("GetFromUrl() error = %v", err)
			}
			if product.Url != tt.fallbackURL {
				t.Errorf("product URL = %q, want %q", product.Url, tt.fallbackURL)
			}
			if len(queriedURLs) != 2 || queriedURLs[0] != tt.firstURL || queriedURLs[1] != tt.fallbackURL {
				t.Errorf("queried URLs = %v, want [%q %q]", queriedURLs, tt.firstURL, tt.fallbackURL)
			}
		})
	}
}

func TestGetFromUrlDoesNotRetryOnOtherErrors(t *testing.T) {
	wantErr := errors.New("database unavailable")
	queryCount := 0
	store := &getByURLStore{
		getByURL: func(_ context.Context, _ string) (models.Product, error) {
			queryCount++
			return models.Product{}, wantErr
		},
	}

	_, err := NewProductService(store, nil).GetFromUrl(context.Background(), "example.com/product")
	if !errors.Is(err, wantErr) {
		t.Fatalf("GetFromUrl() error = %v, want %v", err, wantErr)
	}
	if queryCount != 1 {
		t.Errorf("repository query count = %d, want 1", queryCount)
	}
}
