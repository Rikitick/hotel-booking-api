package repository

import (
	"context"
	"encoding/json"
)

func (r *HotelRepository) Card(ctx context.Context, id int64) (json.RawMessage, error) {
	const sql = `SELECT jsonb_build_object(
		'id', h.id, 'name', h.name, 'city', h.city, 'address', h.address,
		'description', h.description, 'rating', h.rating,
		'room_types', COALESCE((
			SELECT jsonb_agg(jsonb_build_object('id', t.id, 'name', t.name,
				'description', t.description, 'capacity', t.capacity) ORDER BY t.id)
			FROM room_types t WHERE t.hotel_id=h.id
		), '[]'::jsonb))
		FROM hotels h WHERE h.id=$1`
	var data json.RawMessage
	err := r.pool.QueryRow(ctx, sql, id).Scan(&data)
	return data, err
}

func (r *HotelRepository) Availability(ctx context.Context, id, typeID int64, start, end string) (json.RawMessage, error) {
	const sql = `WITH period AS (
		SELECT $3::text::date AS arrival, $4::text::date AS departure
	)
	SELECT COALESCE((
		SELECT jsonb_agg(jsonb_build_object(
			'room_type_id', t.id, 'name', t.name, 'capacity', t.capacity,
			'available_count', free.n, 'room_ids', free.ids,
			'nightly_prices', prices.nights, 'stay_price', prices.total,
			'bookable', free.n > 0 AND prices.total IS NOT NULL
		) ORDER BY t.id)
		FROM room_types t CROSS JOIN period d
		CROSS JOIN LATERAL (
			SELECT count(*) AS n, COALESCE(jsonb_agg(r.id ORDER BY r.id), '[]'::jsonb) AS ids
			FROM rooms r
			WHERE r.room_type_id=t.id AND NOT EXISTS (
				SELECT 1 FROM booking_rooms br JOIN bookings b ON b.id=br.booking_id
				WHERE br.room_id=r.id AND b.status <> 'cancelled'
				  AND b.check_in < d.departure AND b.check_out > d.arrival
			)
		) free
		CROSS JOIN LATERAL (
			SELECT COALESCE(jsonb_agg(jsonb_build_object('date', p.date, 'price', p.price::text)
				ORDER BY p.date), '[]'::jsonb) AS nights,
				CASE WHEN count(*)=d.departure-d.arrival THEN sum(p.price)::text END AS total
			FROM room_prices p WHERE p.room_type_id=t.id AND p.date>=d.arrival AND p.date<d.departure
		) prices
		WHERE t.hotel_id=h.id AND ($2::bigint=0 OR t.id=$2)
	), '[]'::jsonb) FROM hotels h WHERE h.id=$1`
	var data json.RawMessage
	err := r.pool.QueryRow(ctx, sql, id, typeID, start, end).Scan(&data)
	return data, err
}
