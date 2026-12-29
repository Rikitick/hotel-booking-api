package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Rikitick/hotel-booking-api/internal/model"
)

type HotelRepository struct {
	pool *pgxpool.Pool
}

func NewHotelRepository(pool *pgxpool.Pool) *HotelRepository {
	return &HotelRepository{
		pool: pool,
	}
}

func scanHotel(row pgx.Row) (*model.Hotel, error) {
	var hotel model.Hotel

	err := row.Scan(
		&hotel.ID,
		&hotel.Name,
		&hotel.City,
		&hotel.Address,
		&hotel.Description,
		&hotel.Rating,
		&hotel.Version,
	)
	if err != nil {
		return nil, err
	}

	return &hotel, nil
}

func (r *HotelRepository) Create(
	ctx context.Context,
	req model.CreateHotelRequest,
) (*model.Hotel, error) {
	const query = `
        INSERT INTO hotels (
            name,
            city,
            address,
            description,
            rating
        )
        VALUES ($1, $2, $3, $4, $5)
        RETURNING id, name, city, address, description, rating, version
    `

	row := r.pool.QueryRow(
		ctx,
		query,
		req.Name,
		req.City,
		req.Address,
		req.Description,
		req.Rating,
	)

	return scanHotel(row)
}

func (r *HotelRepository) GetByID(
	ctx context.Context,
	id int64,
) (*model.Hotel, error) {
	const query = `
        SELECT id, name, city, address, description, rating, version
        FROM hotels
        WHERE id = $1
    `

	row := r.pool.QueryRow(ctx, query, id)

	return scanHotel(row)
}

func (r *HotelRepository) GetAll(
	ctx context.Context,
) ([]model.Hotel, error) {
	const query = `
        SELECT id, name, city, address, description, rating, version
        FROM hotels
        ORDER BY id
    `

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	hotels := make([]model.Hotel, 0)

	for rows.Next() {
		hotel, err := scanHotel(rows)
		if err != nil {
			return nil, err
		}

		hotels = append(hotels, *hotel)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return hotels, nil
}

func (r *HotelRepository) Update(
	ctx context.Context,
	id, version int64,
	req model.UpdateHotelRequest,
) (*model.Hotel, error) {
	const query = `
        UPDATE hotels
        SET version = version + 1,
            name = COALESCE($1, name),
            city = COALESCE($2, city),
            address = COALESCE($3, address),
            description = CASE
                WHEN $4 THEN $5
                ELSE description
            END,
            rating = COALESCE($6, rating)
        WHERE id = $7 AND version = $8
        RETURNING id, name, city, address, description, rating, version
    `

	row := r.pool.QueryRow(
		ctx,
		query,
		req.Name,
		req.City,
		req.Address,
		req.DescriptionSet,
		req.Description,
		req.Rating,
		id, version,
	)

	return scanHotel(row)
}

func (r *HotelRepository) Delete(
	ctx context.Context,
	id, version int64,
) error {
	const query = `
        DELETE FROM hotels
        WHERE id = $1 AND version = $2
    `

	result, err := r.pool.Exec(ctx, query, id, version)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}
