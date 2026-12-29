package model

type RoomType struct {
	Version     int64   `json:"version"`
	ID          int64   `json:"id"`
	HotelID     int64   `json:"hotel_id"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Capacity    int32   `json:"capacity"`
}

type CreateRoomTypeRequest struct {
	HotelID     int64   `json:"hotel_id"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Capacity    int32   `json:"capacity"`
}

type UpdateRoomTypeRequest struct {
	HotelID        *int64  `json:"hotel_id"`
	Name           *string `json:"name"`
	Description    *string `json:"description"`
	DescriptionSet bool    `json:"-"`
	Capacity       *int32  `json:"capacity"`
}
