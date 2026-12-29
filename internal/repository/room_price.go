package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Rikitick/hotel-booking-api/internal/model"
)

type RoomPriceRepository struct {
	pool *pgxpool.Pool
}

func NewRoomPriceRepository(pool *pgxpool.Pool) *RoomPriceRepository {
	return &RoomPriceRepository{pool: pool}
}

func scanRoomPrice(row pgx.Row) (*model.RoomPrice, error) {
	var rt model.RoomPrice

	err := row.Scan(
		&rt.ID,
		&rt.RoomTypeID,
		&rt.Date,
		&rt.Price,
		&rt.Version,
	)
	if err != nil {
		return nil, err
	}

	return &rt, nil
}

func (r *RoomPriceRepository) Create(
	ctx context.Context,
	req model.CreateRoomPriceRequest,
) (*model.RoomPrice, error) {
	const query = `
		INSERT INTO room_prices (
			room_type_id, date, price
		)
		VALUES ($1, $2::text::date, $3::text::numeric)
		RETURNING id, room_type_id, to_char(date, 'YYYY-MM-DD'), price::text, version
	`

	return scanRoomPrice(r.pool.QueryRow(
		ctx, query,
		req.RoomTypeID,
		req.Date,
		req.Price,
	))
}

func (r *RoomPriceRepository) GetByID(
	ctx context.Context,
	id int64,
) (*model.RoomPrice, error) {
	const query = `
		SELECT id, room_type_id, to_char(date, 'YYYY-MM-DD'), price::text, version
		FROM room_prices
		WHERE id = $1
	`

	return scanRoomPrice(r.pool.QueryRow(ctx, query, id))
}

func (r *RoomPriceRepository) GetAll(
	ctx context.Context,
) ([]model.RoomPrice, error) {
	const query = `
		SELECT id, room_type_id, to_char(date, 'YYYY-MM-DD'), price::text, version
		FROM room_prices
		ORDER BY id
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]model.RoomPrice, 0)

	for rows.Next() {
		rt, err := scanRoomPrice(rows)
		if err != nil {
			return nil, err
		}

		result = append(result, *rt)
	}

	return result, rows.Err()
}

func (r *RoomPriceRepository) Update(
	ctx context.Context,
	id, version int64,
	req model.UpdateRoomPriceRequest,
) (*model.RoomPrice, error) {
	const query = `
		UPDATE room_prices
		SET version = version + 1,
			room_type_id = COALESCE($1, room_type_id),
			date = COALESCE($2::text::date, date),
			price = COALESCE($3::text::numeric, price)
		WHERE id = $4 AND version = $5
		RETURNING id, room_type_id, to_char(date, 'YYYY-MM-DD'), price::text, version
	`

	return scanRoomPrice(r.pool.QueryRow(
		ctx, query,
		req.RoomTypeID,
		req.Date,
		req.Price,
		id, version,
	))
}

func (r *RoomPriceRepository) Delete(
	ctx context.Context,
	id, version int64,
) error {
	const query = `DELETE FROM room_prices WHERE id = $1 AND version = $2`

	result, err := r.pool.Exec(ctx, query, id, version)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}
