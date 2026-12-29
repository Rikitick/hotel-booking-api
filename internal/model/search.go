package model

type SearchFilter struct {
	Name, City           string
	MinRating, MaxRating string
	MaxPrice             string
}

type SearchHotel struct {
	Hotel
	CheapestPrice *string `json:"cheapest_price"`
}
