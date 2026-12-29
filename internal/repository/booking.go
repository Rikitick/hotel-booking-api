package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Rikitick/hotel-booking-api/internal/model"
)

var ErrBookingInput = errors.New("invalid booking or unavailable room")

type BookingRepository struct {
	pool *pgxpool.Pool
}

func NewBookingRepository(pool *pgxpool.Pool) *BookingRepository {
	return &BookingRepository{pool: pool}
}

const bookingSelect = `
	SELECT b.id, b.user_id, b.hotel_id, to_char(b.check_in,'YYYY-MM-DD'),
	       to_char(b.check_out,'YYYY-MM-DD'), b.status, b.total_price::text, b.created_at,
	       COALESCE((SELECT jsonb_agg(jsonb_build_object(
	           'booking_id', br.booking_id, 'room_id', br.room_id, 'price', br.price::text
	       ) ORDER BY br.room_id) FROM booking_rooms br WHERE br.booking_id=b.id), '[]'::jsonb)
	FROM bookings b`

func scanBooking(row pgx.Row) (*model.Booking, error) {
	var b model.Booking
	err := row.Scan(&b.ID, &b.UserID, &b.HotelID, &b.CheckIn, &b.CheckOut,
		&b.Status, &b.TotalPrice, &b.CreatedAt, &b.Rooms)
	if err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *BookingRepository) Get(ctx context.Context, id int64) (*model.Booking, error) {
	return scanBooking(r.pool.QueryRow(ctx, bookingSelect+" WHERE b.id=$1", id))
}

func (r *BookingRepository) List(ctx context.Context, userID int64) ([]model.Booking, error) {
	query := bookingSelect
	var args []any
	if userID != 0 {
		query += " WHERE b.user_id=$1"
		args = append(args, userID)
	}
	rows, err := r.pool.Query(ctx, query+" ORDER BY b.id", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]model.Booking, 0)
	for rows.Next() {
		b, err := scanBooking(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *b)
	}
	return out, rows.Err()
}

func (r *BookingRepository) Delete(ctx context.Context, id int64) error {
	return pgx.BeginTxFunc(ctx, r.pool, pgx.TxOptions{}, func(tx pgx.Tx) error {
		var locked int64
		if err := tx.QueryRow(ctx, "SELECT id FROM bookings WHERE id=$1 FOR UPDATE", id).Scan(&locked); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "DELETE FROM booking_rooms WHERE booking_id=$1", id); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, "DELETE FROM bookings WHERE id=$1", id)
		return err
	})
}

func (r *BookingRepository) Edit(ctx context.Context, id int64, edit func(*model.Booking) error) (*model.Booking, error) {
	var result *model.Booking
	err := pgx.BeginTxFunc(ctx, r.pool, pgx.TxOptions{IsoLevel: pgx.ReadCommitted}, func(tx pgx.Tx) error {
		b := &model.Booking{}
		if id != 0 {
			var locked int64
			if err := tx.QueryRow(ctx, "SELECT id FROM bookings WHERE id=$1 FOR UPDATE", id).Scan(&locked); err != nil {
				return err
			}
			var err error
			b, err = scanBooking(tx.QueryRow(ctx, bookingSelect+" WHERE b.id=$1", id))
			if err != nil {
				return err
			}
		}
		previous := b.Status
		if err := edit(b); err != nil {
			return err
		}
		if id == 0 {
			const insert = `INSERT INTO bookings(user_id,hotel_id,check_in,check_out,status,total_price)
				VALUES($1,$2,$3::text::date,$4::text::date,$5,0) RETURNING id`
			if err := tx.QueryRow(ctx, insert, b.UserID, b.HotelID, b.CheckIn, b.CheckOut, b.Status).Scan(&b.ID); err != nil {
				return err
			}
		} else {
			const update = `UPDATE bookings SET check_in=$2::text::date,
				check_out=$3::text::date,status=$4 WHERE id=$1`
			if _, err := tx.Exec(ctx, update, id, b.CheckIn, b.CheckOut, b.Status); err != nil {
				return err
			}
		}
		if b.Status != "cancelled" {
			if err := saveBookingRooms(ctx, tx, b); err != nil {
				return err
			}
		}
		if previous != b.Status && (b.Status == "confirmed" || b.Status == "cancelled") {
			const enqueue = `INSERT INTO booking_outbox(booking_id, payload)
				SELECT b.id, jsonb_build_object(
					'booking_id', b.id, 'email', u.email, 'first_name', u.first_name,
					'hotel', h.name, 'status', b.status, 'check_in', b.check_in,
					'check_out', b.check_out, 'total_price', b.total_price::text)
				FROM bookings b JOIN users u ON u.id=b.user_id
				JOIN hotels h ON h.id=b.hotel_id WHERE b.id=$1`
			if _, err := tx.Exec(ctx, enqueue, b.ID); err != nil {
				return err
			}
		}
		var err error
		result, err = scanBooking(tx.QueryRow(ctx, bookingSelect+" WHERE b.id=$1", b.ID))
		return err
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
