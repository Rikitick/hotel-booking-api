package model

type RoomPrice struct {
	Version    int64  `json:"version"`
	ID         int64  `json:"id"`
	RoomTypeID int64  `json:"room_type_id"`
	Date       string `json:"date"`
	Price      string `json:"price"`
}

type CreateRoomPriceRequest struct {
	RoomTypeID int64  `json:"room_type_id"`
	Date       string `json:"date"`
	Price      string `json:"price"`
}

type UpdateRoomPriceRequest struct {
	RoomTypeID *int64  `json:"room_type_id"`
	Date       *string `json:"date"`
	Price      *string `json:"price"`
}
