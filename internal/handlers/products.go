package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	customerrors "furniture-search-api/internal/errors"
	"furniture-search-api/internal/helpers"
	"furniture-search-api/internal/models"
	"io"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"
)

type ProductService interface {
	GetFromUrl(ctx context.Context, url string) (models.Product, error)
	SearchByTitle(ctx context.Context, searchQuery string) ([]models.Product, error)
	GetPriceHistory(ctx context.Context, url string) ([]models.PriceHistoryEntry, error)
	GetSimilarProducts(ctx context.Context, url string, titleSimilarityThreshold float64, cosineSimilarityThreshold float64) ([]models.SimilarProduct, error)
	MarkMatchingProduct(ctx context.Context, url1 string, url2 string, isMatching bool) error
	CorrectPageLabel(ctx context.Context, correction models.PageLabelCorrectionRequest) error
	GetRandomProduct(ctx context.Context, domain *string) (models.Product, error)
	GetProductMetadata(ctx context.Context, url string) (models.ProductMetadata, error)
	GetDatabaseMetadata(ctx context.Context) (models.DatabaseMetadata, error)
	GetSourceCrawledPageUrl(ctx context.Context, url string) (string, error)
	GetSourceMinimizedPageUrl(ctx context.Context, url string) (string, error)
	SearchByTitleWithGrouping(ctx context.Context, searchQuery string, titleSimilarityThreshold float64, cosineSimilarityThreshold float64) ([]models.ProductGroup, error)
	GetProductUrls(ctx context.Context, domain *string) ([]models.ProductUrlAndTitle, error)
}

type ProductHandler struct {
	service ProductService
}

func NewProductHandler(service ProductService) *ProductHandler {
	return &ProductHandler{service: service}
}

func (h *ProductHandler) GetProduct(w http.ResponseWriter, r *http.Request) {
	url := helpers.NormalizeEncodedURL(r.URL.Query().Get("url"))
	if url == "" {
		helpers.LogInfo("Missing url query parameter", r.Context(), nil)
		helpers.WriteJSONErrorResponse(w, http.StatusBadRequest, "Missing url query parameter")
		return
	}

	product, err := h.service.GetFromUrl(r.Context(), url)
	if err != nil {

		var notFoundErr *customerrors.ProductNotFoundError
		if errors.As(err, &notFoundErr) {
			helpers.LogInfo(fmt.Sprintf("Product with url \"%s\" not found", url), r.Context(), nil)
			helpers.WriteJSONErrorResponse(w, http.StatusNotFound, fmt.Sprintf("Product with url \"%s\" not found", url))
			return
		}

		helpers.LogError("Failed to retrieve product", r.Context(), err, map[string]interface{}{"url": url})
		helpers.WriteJSONErrorResponse(w, http.StatusInternalServerError, "Internal Server Error")
		return
	}

	if err := helpers.WriteJSONResponse(w, http.StatusOK, product); err != nil {
		helpers.LogError("Failed to encode product", r.Context(), err, nil)
		return
	}
}

func (h *ProductHandler) SearchByTitle(w http.ResponseWriter, r *http.Request) {
	searchQuery := r.URL.Query().Get("query")
	if searchQuery == "" {
		helpers.LogInfo("Missing search query parameter", r.Context(), nil)
	}

	products, err := h.service.SearchByTitle(r.Context(), searchQuery)
	if err != nil {
		helpers.LogError("Failed to retrieve search results", r.Context(), err, map[string]interface{}{"query": searchQuery})
		helpers.WriteJSONErrorResponse(w, http.StatusInternalServerError, "Internal Server Error")
		return
	}

	if err := helpers.WriteJSONResponse(w, http.StatusOK, products); err != nil {
		helpers.LogError("Failed to encode products", r.Context(), err, nil)
		return
	}
}

func (h *ProductHandler) GetProductUrls(w http.ResponseWriter, r *http.Request) {
	var domain *string
	if domainParam := r.URL.Query().Get("domain"); domainParam != "" {
		domain = &domainParam
	}

	products, err := h.service.GetProductUrls(r.Context(), domain)
	if err != nil {
		helpers.LogError("Failed to retrieve product URLs", r.Context(), err, map[string]interface{}{"domain": domain})
		helpers.WriteJSONErrorResponse(w, http.StatusInternalServerError, "Internal Server Error")
		return
	}

	if err := helpers.WriteJSONResponse(w, http.StatusOK, products); err != nil {
		helpers.LogError("Failed to encode product URLs", r.Context(), err, nil)
	}
}

func (h *ProductHandler) GetPriceHistory(w http.ResponseWriter, r *http.Request) {
	url := helpers.NormalizeEncodedURL(r.URL.Query().Get("url"))
	if url == "" {
		helpers.LogInfo("Missing url query parameter", r.Context(), nil)
	}

	priceHistory, err := h.service.GetPriceHistory(r.Context(), url)
	if err != nil {
		helpers.LogError("Failed to retrieve price history", r.Context(), err, map[string]interface{}{"url": url})
	}

	if err := helpers.WriteJSONResponse(w, http.StatusOK, priceHistory); err != nil {
		helpers.LogError("Failed to encode products", r.Context(), err, nil)
	}
}

func (h *ProductHandler) GetSimilarProducts(w http.ResponseWriter, r *http.Request) {
	url := helpers.NormalizeEncodedURL(r.URL.Query().Get("url"))
	if url == "" {
		helpers.LogInfo("Missing url query parameter", r.Context(), nil)
		helpers.WriteJSONErrorResponse(w, http.StatusBadRequest, "Missing url query parameter")
		return
	}

	titleSimilarityThreshold := r.URL.Query().Get("title_similarity_threshold")
	if titleSimilarityThreshold == "" {
		titleSimilarityThreshold = "0.3"
	}

	cosineSimilarityThreshold := r.URL.Query().Get("cosine_similarity_threshold")
	if cosineSimilarityThreshold == "" {
		cosineSimilarityThreshold = "0.3"
	}

	titleSimilarityThresholdFloat, err := strconv.ParseFloat(titleSimilarityThreshold, 64)
	if err != nil {
		helpers.LogInfo("Invalid title similarity threshold", r.Context(), nil)
		helpers.WriteJSONErrorResponse(w, http.StatusBadRequest, "Invalid title similarity threshold")
		return
	}

	cosineSimilarityThresholdFloat, err := strconv.ParseFloat(cosineSimilarityThreshold, 64)
	if err != nil {
		helpers.LogInfo("Invalid cosine similarity threshold", r.Context(), nil)
		helpers.WriteJSONErrorResponse(w, http.StatusBadRequest, "Invalid cosine similarity threshold")
		return
	}

	similarProducts, err := h.service.GetSimilarProducts(r.Context(), url, titleSimilarityThresholdFloat, cosineSimilarityThresholdFloat)
	if err != nil {
		helpers.LogError("Failed to retrieve similar products", r.Context(), err, map[string]interface{}{"url": url})
		helpers.WriteJSONErrorResponse(w, http.StatusInternalServerError, "Internal Server Error")
		return
	}

	if err := helpers.WriteJSONResponse(w, http.StatusOK, similarProducts); err != nil {
		helpers.LogError("Failed to encode products", r.Context(), err, nil)
		return
	}
}

func (h *ProductHandler) MarkMatchingProduct(w http.ResponseWriter, r *http.Request) {
	var req models.MarkMatchingProductRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		helpers.LogInfo("Invalid JSON payload", r.Context(), nil)
		helpers.WriteJSONErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	err = h.service.MarkMatchingProduct(r.Context(), req.Url1, req.Url2, req.IsMatching)
	if err != nil {
		helpers.LogError("Failed to mark matching product", r.Context(), err, map[string]interface{}{"url1": req.Url1, "url2": req.Url2})
		helpers.WriteJSONErrorResponse(w, http.StatusInternalServerError, "Internal Server Error")
		return
	}

	if err := helpers.WriteJSONResponse(w, http.StatusOK, nil); err != nil {
		helpers.LogError("Failed to mark matching product", r.Context(), err, nil)
		return
	}
}

func (h *ProductHandler) CorrectPageLabel(w http.ResponseWriter, r *http.Request) {
	var correction models.PageLabelCorrectionRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&correction); err != nil {
		helpers.LogInfo("Invalid JSON payload", r.Context(), nil)
		helpers.WriteJSONErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	var trailingData any
	if err := decoder.Decode(&trailingData); err == nil {
		helpers.LogInfo("Unexpected trailing JSON data", r.Context(), nil)
		helpers.WriteJSONErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	} else if !errors.Is(err, io.EOF) {
		helpers.LogInfo("Invalid trailing JSON data", r.Context(), nil)
		helpers.WriteJSONErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if strings.TrimSpace(correction.Url) == "" {
		helpers.WriteJSONErrorResponse(w, http.StatusBadRequest, "Missing url")
		return
	}
	if correction.Type != "product" && correction.Type != "not_product" {
		helpers.WriteJSONErrorResponse(w, http.StatusBadRequest, "Invalid type")
		return
	}
	if correction.Type == "product" && correction.ProductTitle != nil && utf8.RuneCountInString(*correction.ProductTitle) > 255 {
		helpers.WriteJSONErrorResponse(w, http.StatusBadRequest, "product_title exceeds 255 characters")
		return
	}

	if err := h.service.CorrectPageLabel(r.Context(), correction); err != nil {
		helpers.LogError("Failed to save page label correction", r.Context(), err, map[string]interface{}{"url": correction.Url})
		helpers.WriteJSONErrorResponse(w, http.StatusInternalServerError, "Internal Server Error")
		return
	}

	if err := helpers.WriteJSONResponse(w, http.StatusOK, nil); err != nil {
		helpers.LogError("Failed to encode page label correction response", r.Context(), err, nil)
	}
}

func (h *ProductHandler) GetRandomProduct(w http.ResponseWriter, r *http.Request) {
	var domainParam *string
	domain := helpers.NormalizeEncodedURL(r.URL.Query().Get("domain"))
	if domain == "" {
		domainParam = nil
	} else {
		domainParam = &domain
	}

	product, err := h.service.GetRandomProduct(r.Context(), domainParam)
	if err != nil {
		helpers.LogError("Failed to retrieve random product", r.Context(), err, nil)
		helpers.WriteJSONErrorResponse(w, http.StatusInternalServerError, "Internal Server Error")
		return
	}

	if err := helpers.WriteJSONResponse(w, http.StatusOK, product); err != nil {
		helpers.LogError("Failed to encode product", r.Context(), err, nil)
		return
	}
}

func (h *ProductHandler) GetProductMetadata(w http.ResponseWriter, r *http.Request) {
	productMetadata, err := h.service.GetProductMetadata(r.Context(), r.URL.Query().Get("url"))
	if err != nil {
		helpers.LogError("Failed to retrieve product metadata", r.Context(), err, nil)
		helpers.WriteJSONErrorResponse(w, http.StatusInternalServerError, "Internal Server Error")
		return
	}

	if err := helpers.WriteJSONResponse(w, http.StatusOK, productMetadata); err != nil {
		helpers.LogError("Failed to encode product metadata", r.Context(), err, nil)
		return
	}
}

func (h *ProductHandler) GetDatabaseMetadata(w http.ResponseWriter, r *http.Request) {
	metadata, err := h.service.GetDatabaseMetadata(r.Context())
	if err != nil {
		helpers.LogError("Failed to retrieve database metadata", r.Context(), err, nil)
		helpers.WriteJSONErrorResponse(w, http.StatusInternalServerError, "Internal Server Error")
		return
	}

	if err := helpers.WriteJSONResponse(w, http.StatusOK, metadata); err != nil {
		helpers.LogError("Failed to encode database metadata", r.Context(), err, nil)
		return
	}
}

func (h *ProductHandler) GetSourceCrawledPageUrl(w http.ResponseWriter, r *http.Request) {
	url := r.URL.Query().Get("url")
	if url == "" {
		helpers.LogInfo("Missing url query parameter", r.Context(), nil)
		helpers.WriteJSONErrorResponse(w, http.StatusBadRequest, "Missing url query parameter")
		return
	}

	sourceUrl, err := h.service.GetSourceCrawledPageUrl(r.Context(), url)
	if err != nil {
		helpers.LogError("Failed to retrieve source crawled page url", r.Context(), err, map[string]interface{}{"url": url})
		helpers.WriteJSONErrorResponse(w, http.StatusInternalServerError, "Internal Server Error")
		return
	}

	sourcePage := models.SourcePage{Url: sourceUrl}

	if err := helpers.WriteJSONResponse(w, http.StatusOK, sourcePage); err != nil {
		helpers.LogError("Failed to encode source crawled page url", r.Context(), err, nil)
		return
	}
}

func (h *ProductHandler) GetSourceMinimizedPageUrl(w http.ResponseWriter, r *http.Request) {
	url := r.URL.Query().Get("url")
	if url == "" {
		helpers.LogInfo("Missing url query parameter", r.Context(), nil)
		helpers.WriteJSONErrorResponse(w, http.StatusBadRequest, "Missing url query parameter")
		return
	}

	minimizedUrl, err := h.service.GetSourceMinimizedPageUrl(r.Context(), url)
	if err != nil {
		helpers.LogError("Failed to retrieve source minimized page url", r.Context(), err, map[string]interface{}{"url": url})
		helpers.WriteJSONErrorResponse(w, http.StatusInternalServerError, "Internal Server Error")
		return
	}

	sourcePage := models.SourcePage{Url: minimizedUrl}

	if err := helpers.WriteJSONResponse(w, http.StatusOK, sourcePage); err != nil {
		helpers.LogError("Failed to encode source minimized page url", r.Context(), err, nil)
		return
	}
}

func (h *ProductHandler) SearchByTitleWithGrouping(w http.ResponseWriter, r *http.Request) {
	searchQuery := r.URL.Query().Get("query")
	if searchQuery == "" {
		helpers.LogInfo("Missing search query parameter", r.Context(), nil)
	}

	titleSimilarityThreshold := r.URL.Query().Get("title_similarity_threshold")
	if titleSimilarityThreshold == "" {
		titleSimilarityThreshold = "0.3"
	}

	cosineSimilarityThreshold := r.URL.Query().Get("cosine_similarity_threshold")
	if cosineSimilarityThreshold == "" {
		cosineSimilarityThreshold = "0.7"
	}

	titleSimilarityThresholdFloat, err := strconv.ParseFloat(titleSimilarityThreshold, 64)
	if err != nil {
		helpers.LogInfo("Invalid title similarity threshold", r.Context(), nil)
		helpers.WriteJSONErrorResponse(w, http.StatusBadRequest, "Invalid title similarity threshold")
		return
	}

	cosineSimilarityThresholdFloat, err := strconv.ParseFloat(cosineSimilarityThreshold, 64)
	if err != nil {
		helpers.LogInfo("Invalid cosine similarity threshold", r.Context(), nil)
		helpers.WriteJSONErrorResponse(w, http.StatusBadRequest, "Invalid cosine similarity threshold")
		return
	}

	productGroups, err := h.service.SearchByTitleWithGrouping(r.Context(), searchQuery, titleSimilarityThresholdFloat, cosineSimilarityThresholdFloat)
	if err != nil {
		helpers.LogError("Failed to retrieve product groups", r.Context(), err, map[string]interface{}{"query": searchQuery})
		helpers.WriteJSONErrorResponse(w, http.StatusInternalServerError, "Internal Server Error")
		return
	}

	if err := helpers.WriteJSONResponse(w, http.StatusOK, productGroups); err != nil {
		helpers.LogError("Failed to encode product groups", r.Context(), err, nil)
		return
	}
}
