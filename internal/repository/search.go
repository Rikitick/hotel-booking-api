package repository

import (
	"context"

	"github.com/Rikitick/hotel-booking-api/internal/model"
)

func (r *HotelRepository) SearchRevision(ctx context.Context) (string, error) {
	var revision string
	err := r.pool.QueryRow(ctx, "SELECT revision::text FROM hotel_search_revision WHERE singleton").Scan(&revision)
	return revision, err
}

func (r *HotelRepository) Search(ctx context.Context, f model.SearchFilter) ([]model.SearchHotel, error) {
	const query = `
		SELECT h.id, h.name, h.city, h.address, h.description, h.rating, h.version, p.cheapest::text
		FROM hotels h
		CROSS JOIN LATERAL (
			SELECT min(rp.price) AS cheapest
			FROM room_types t JOIN room_prices rp ON rp.room_type_id = t.id
			WHERE t.hotel_id = h.id
			  AND EXISTS (SELECT 1 FROM rooms r WHERE r.room_type_id = t.id)
		) p
		WHERE ($1::text = '' OR lower(h.name) % lower($1) OR lower(h.name) %> lower($1))
		  AND ($2::text = '' OR lower(h.city) % lower($2) OR lower(h.city) %> lower($2))
		  AND h.rating BETWEEN $3::text::numeric AND $4::text::numeric
		  AND ($5::text = '' OR p.cheapest <= nullif($5,'')::numeric)
		ORDER BY p.cheapest NULLS LAST, h.id`
	rows, err := r.pool.Query(ctx, query, f.Name, f.City, f.MinRating, f.MaxRating, f.MaxPrice)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]model.SearchHotel, 0)
	for rows.Next() {
		var h model.SearchHotel
		if err := rows.Scan(&h.ID, &h.Name, &h.City, &h.Address, &h.Description, &h.Rating, &h.Version, &h.CheapestPrice); err != nil {
			return nil, err
		}
		result = append(result, h)
	}
	return result, rows.Err()
}
