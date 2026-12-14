package handlers

import (
	"context"
	"furniture-search-api/internal/helpers"
	"furniture-search-api/internal/models"
	"net/http"
)

type PriceDropService interface {
	GetAbsolutePriceDrops(ctx context.Context) ([]models.PriceDrop, error)
	GetRelativePriceDrops(ctx context.Context) ([]models.PriceDrop, error)
}

type PriceDropHandler struct {
	service PriceDropService
}

func NewPriceDropHandler(service PriceDropService) *PriceDropHandler {
	return &PriceDropHandler{service: service}
}

func (h *PriceDropHandler) GetAbsolutePriceDrops(w http.ResponseWriter, r *http.Request) {
	priceDrops, err := h.service.GetAbsolutePriceDrops(r.Context())
	if err != nil {
		helpers.LogError("Failed to retrieve absolute price drops", r.Context(), err, nil)
		helpers.WriteJSONErrorResponse(w, http.StatusInternalServerError, "Internal Server Error")
		return
	}

	if err := helpers.WriteJSONResponse(w, http.StatusOK, priceDrops); err != nil {
		helpers.LogError("Failed to encode absolute price drops", r.Context(), err, nil)
	}
}

func (h *PriceDropHandler) GetRelativePriceDrops(w http.ResponseWriter, r *http.Request) {
	priceDrops, err := h.service.GetRelativePriceDrops(r.Context())
	if err != nil {
		helpers.LogError("Failed to retrieve relative price drops", r.Context(), err, nil)
		helpers.WriteJSONErrorResponse(w, http.StatusInternalServerError, "Internal Server Error")
		return
	}

	if err := helpers.WriteJSONResponse(w, http.StatusOK, priceDrops); err != nil {
		helpers.LogError("Failed to encode relative price drops", r.Context(), err, nil)
	}
}
