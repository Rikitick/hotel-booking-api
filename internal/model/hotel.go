package model

type Hotel struct {
	Version     int64   `json:"version"`
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	City        string  `json:"city"`
	Address     string  `json:"address"`
	Description *string `json:"description"`
	Rating      float64 `json:"rating"`
}

type CreateHotelRequest struct {
	Name        string  `json:"name"`
	City        string  `json:"city"`
	Address     string  `json:"address"`
	Description *string `json:"description"`
	Rating      float64 `json:"rating"`
}

type UpdateHotelRequest struct {
	Name           *string  `json:"name"`
	City           *string  `json:"city"`
	Address        *string  `json:"address"`
	Description    *string  `json:"description"`
	DescriptionSet bool     `json:"-"`
	Rating         *float64 `json:"rating"`
}
