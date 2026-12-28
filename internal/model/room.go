package model

type Room struct {
	ID         int64  `json:"id"`
	RoomTypeID int64  `json:"room_type_id"`
	Number     string `json:"number"`
}

type CreateRoomRequest struct {
	RoomTypeID int64  `json:"room_type_id"`
	Number     string `json:"number"`
}

type UpdateRoomRequest struct {
	RoomTypeID *int64  `json:"room_type_id"`
	Number     *string `json:"number"`
}
