package services

import (
	"context"
	"fmt"
	"furniture-search-api/internal/models"
)

type PriceDropStore interface {
	GetAbsolutePriceDrops(ctx context.Context) ([]models.PriceDrop, error)
	GetRelativePriceDrops(ctx context.Context) ([]models.PriceDrop, error)
}

type PriceDropService struct {
	repository PriceDropStore
}

func NewPriceDropService(repository PriceDropStore) *PriceDropService {
	return &PriceDropService{repository: repository}
}

func (s *PriceDropService) GetAbsolutePriceDrops(ctx context.Context) ([]models.PriceDrop, error) {
	priceDrops, err := s.repository.GetAbsolutePriceDrops(ctx)
	if err != nil {
		return []models.PriceDrop{}, fmt.Errorf("failed to retrieve absolute price drops: %w", err)
	}

	return priceDrops, nil
}

func (s *PriceDropService) GetRelativePriceDrops(ctx context.Context) ([]models.PriceDrop, error) {
	priceDrops, err := s.repository.GetRelativePriceDrops(ctx)
	if err != nil {
		return []models.PriceDrop{}, fmt.Errorf("failed to retrieve relative price drops: %w", err)
	}

	return priceDrops, nil
}
