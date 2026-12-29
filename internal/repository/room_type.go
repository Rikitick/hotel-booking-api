package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Rikitick/hotel-booking-api/internal/model"
)

type RoomTypeRepository struct {
	pool *pgxpool.Pool
}

func NewRoomTypeRepository(pool *pgxpool.Pool) *RoomTypeRepository {
	return &RoomTypeRepository{pool: pool}
}

func scanRoomType(row pgx.Row) (*model.RoomType, error) {
	var rt model.RoomType

	err := row.Scan(
		&rt.ID,
		&rt.HotelID,
		&rt.Name,
		&rt.Description,
		&rt.Capacity,
		&rt.Version,
	)
	if err != nil {
		return nil, err
	}

	return &rt, nil
}

func (r *RoomTypeRepository) Create(
	ctx context.Context,
	req model.CreateRoomTypeRequest,
) (*model.RoomType, error) {
	const query = `
		INSERT INTO room_types (
			hotel_id, name, description, capacity
		)
		VALUES ($1, $2, $3, $4)
		RETURNING id, hotel_id, name, description, capacity, version
	`

	return scanRoomType(r.pool.QueryRow(
		ctx, query,
		req.HotelID,
		req.Name,
		req.Description,
		req.Capacity,
	))
}

func (r *RoomTypeRepository) GetByID(
	ctx context.Context,
	id int64,
) (*model.RoomType, error) {
	const query = `
		SELECT id, hotel_id, name, description, capacity, version
		FROM room_types
		WHERE id = $1
	`

	return scanRoomType(r.pool.QueryRow(ctx, query, id))
}

func (r *RoomTypeRepository) GetAll(
	ctx context.Context,
) ([]model.RoomType, error) {
	const query = `
		SELECT id, hotel_id, name, description, capacity, version
		FROM room_types
		ORDER BY id
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]model.RoomType, 0)

	for rows.Next() {
		rt, err := scanRoomType(rows)
		if err != nil {
			return nil, err
		}

		result = append(result, *rt)
	}

	return result, rows.Err()
}

func (r *RoomTypeRepository) Update(
	ctx context.Context,
	id, version int64,
	req model.UpdateRoomTypeRequest,
) (*model.RoomType, error) {
	const query = `
		UPDATE room_types
		SET version = version + 1,
			hotel_id = COALESCE($1, hotel_id),
			name = COALESCE($2, name),
			description = CASE
				WHEN $3 THEN $4
				ELSE description
			END,
			capacity = COALESCE($5, capacity)
		WHERE id = $6 AND version = $7
		RETURNING id, hotel_id, name, description, capacity, version
	`

	var updated *model.RoomType
	err := pgx.BeginTxFunc(ctx, r.pool, pgx.TxOptions{IsoLevel: pgx.ReadCommitted}, func(tx pgx.Tx) error {
		if req.HotelID != nil {
			var current int64
			const lock = "SELECT hotel_id FROM room_types WHERE id=$1 AND version=$2 FOR UPDATE"
			if err := tx.QueryRow(ctx, lock, id, version).Scan(&current); err != nil {
				return err
			}
			if current != *req.HotelID {
				var linked bool
				const check = "SELECT EXISTS(SELECT 1 FROM rooms WHERE room_type_id=$1)"
				if err := tx.QueryRow(ctx, check, id).Scan(&linked); err != nil {
					return err
				}
				if linked {
					return ErrBookingInput
				}
			}
		}
		var err error
		updated, err = scanRoomType(tx.QueryRow(ctx, query, req.HotelID, req.Name, req.DescriptionSet, req.Description, req.Capacity, id, version))
		return err
	})
	return updated, err
}

func (r *RoomTypeRepository) Delete(
	ctx context.Context,
	id, version int64,
) error {
	const query = `DELETE FROM room_types WHERE id = $1 AND version = $2`

	result, err := r.pool.Exec(ctx, query, id, version)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}
