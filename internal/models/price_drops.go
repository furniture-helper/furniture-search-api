package models

import "encoding/json"

type PriceDrop struct {
	Url      string      `json:"url"`
	OldPrice json.Number `json:"old_price"`
	NewPrice json.Number `json:"new_price"`
	Title    *string     `json:"title"`
	ImageUrl *string     `json:"image_url"`
}
