package repository

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/Rikitick/hotel-booking-api/internal/model"
)

func saveBookingRooms(ctx context.Context, tx pgx.Tx, b *model.Booking) error {
	ids := make([]int64, 0, len(b.Rooms))
	reprice := make([]int64, 0, len(b.Rooms))
	for _, room := range b.Rooms {
		ids = append(ids, room.RoomID)
		if room.Price == "" {
			reprice = append(reprice, room.RoomID)
		}
	}
	if len(ids) == 0 {
		return ErrBookingInput
	}

	const lock = `SELECT r.id FROM rooms r JOIN room_types t ON t.id=r.room_type_id
		WHERE r.id=ANY($1::bigint[]) AND t.hotel_id=$2
		ORDER BY r.id FOR NO KEY UPDATE OF r FOR SHARE OF t`
	tag, err := tx.Exec(ctx, lock, ids, b.HotelID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != int64(len(ids)) {
		return ErrBookingInput
	}

	const overlaps = `SELECT EXISTS (
		SELECT 1 FROM booking_rooms br JOIN bookings other ON other.id=br.booking_id
		WHERE br.room_id=ANY($1::bigint[]) AND other.id<>$2
		  AND other.status<>'cancelled'
		  AND other.check_in < $4::text::date AND other.check_out > $3::text::date
	)`
	var busy bool
	if err := tx.QueryRow(ctx, overlaps, ids, b.ID, b.CheckIn, b.CheckOut).Scan(&busy); err != nil {
		return err
	}
	if busy {
		return ErrBookingInput
	}

	const remove = `DELETE FROM booking_rooms WHERE booking_id=$1 AND NOT (room_id=ANY($2::bigint[]))`
	if _, err := tx.Exec(ctx, remove, b.ID, ids); err != nil {
		return err
	}
	if len(reprice) > 0 {
		const quote = `INSERT INTO booking_rooms(booking_id,room_id,price)
			SELECT $1::bigint,r.id,sum(p.price)
			FROM rooms r JOIN room_prices p ON p.room_type_id=r.room_type_id
			WHERE r.id=ANY($2::bigint[]) AND p.date >= $3::text::date AND p.date < $4::text::date
			GROUP BY r.id HAVING count(*)=($4::text::date - $3::text::date)
			ON CONFLICT (booking_id,room_id) DO UPDATE SET price=EXCLUDED.price`
		tag, err := tx.Exec(ctx, quote, b.ID, reprice, b.CheckIn, b.CheckOut)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != int64(len(reprice)) {
			return ErrBookingInput
		}
	}
	const total = `UPDATE bookings SET total_price=(
		SELECT sum(price) FROM booking_rooms WHERE booking_id=$1
	) WHERE id=$1`
	_, err = tx.Exec(ctx, total, b.ID)
	return err
}
