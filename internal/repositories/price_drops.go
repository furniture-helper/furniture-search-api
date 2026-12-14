package repositories

import (
	"context"
	"encoding/json"
	"fmt"
	"furniture-search-api/internal/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PriceDropRepository struct {
	pool *pgxpool.Pool
}

func NewPriceDropRepository(pool *pgxpool.Pool) *PriceDropRepository {
	return &PriceDropRepository{pool: pool}
}

func (r *PriceDropRepository) GetAbsolutePriceDrops(ctx context.Context) ([]models.PriceDrop, error) {
	const query = `
		SELECT drops.url,
		       drops.previous_price,
		       drops.current_price,
		       inferred.product_title,
		       inferred.product_image_url
		FROM analytics.top_product_price_drops_absolute AS drops
		INNER JOIN LATERAL (
			SELECT product_title, product_image_url
			FROM public.page_inferred_labels
			WHERE url = drops.url
			  AND last_inferred_at = drops.last_inferred_at
			LIMIT 1
		) AS inferred ON TRUE
		ORDER BY drops.price_drop_amount DESC, drops.url
	`

	return r.queryPriceDrops(ctx, query)
}

func (r *PriceDropRepository) GetRelativePriceDrops(ctx context.Context) ([]models.PriceDrop, error) {
	const query = `
		SELECT drops.url,
		       drops.previous_price,
		       drops.current_price,
		       inferred.product_title,
		       inferred.product_image_url
		FROM analytics.top_product_price_drops_relative AS drops
		INNER JOIN LATERAL (
			SELECT product_title, product_image_url
			FROM public.page_inferred_labels
			WHERE url = drops.url
			  AND last_inferred_at = drops.last_inferred_at
			LIMIT 1
		) AS inferred ON TRUE
		ORDER BY drops.price_drop_percent DESC, drops.url
	`

	return r.queryPriceDrops(ctx, query)
}

func (r *PriceDropRepository) queryPriceDrops(ctx context.Context, query string) ([]models.PriceDrop, error) {
	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return []models.PriceDrop{}, fmt.Errorf("failed to query price drops: %w", err)
	}
	defer rows.Close()

	priceDrops := make([]models.PriceDrop, 0)
	for rows.Next() {
		var priceDrop models.PriceDrop
		var oldPrice, newPrice string
		if err := rows.Scan(
			&priceDrop.Url,
			&oldPrice,
			&newPrice,
			&priceDrop.Title,
			&priceDrop.ImageUrl,
		); err != nil {
			return []models.PriceDrop{}, fmt.Errorf("failed to scan price drop: %w", err)
		}
		priceDrop.OldPrice = json.Number(oldPrice)
		priceDrop.NewPrice = json.Number(newPrice)
		priceDrops = append(priceDrops, priceDrop)
	}

	if err := rows.Err(); err != nil {
		return []models.PriceDrop{}, fmt.Errorf("failed to iterate price drops: %w", err)
	}

	return priceDrops, nil
}
