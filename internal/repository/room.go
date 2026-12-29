package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Rikitick/hotel-booking-api/internal/model"
)

type RoomRepository struct {
	pool *pgxpool.Pool
}

func NewRoomRepository(pool *pgxpool.Pool) *RoomRepository {
	return &RoomRepository{pool: pool}
}

func scanRoom(row pgx.Row) (*model.Room, error) {
	var rt model.Room

	err := row.Scan(
		&rt.ID,
		&rt.RoomTypeID,
		&rt.Number,
		&rt.Version,
	)
	if err != nil {
		return nil, err
	}

	return &rt, nil
}

func (r *RoomRepository) Create(
	ctx context.Context,
	req model.CreateRoomRequest,
) (*model.Room, error) {
	const query = `
		INSERT INTO rooms (
			room_type_id, number
		)
		VALUES ($1, $2)
		RETURNING id, room_type_id, number, version
	`

	return scanRoom(r.pool.QueryRow(
		ctx, query,
		req.RoomTypeID,
		req.Number,
	))
}

func (r *RoomRepository) GetByID(
	ctx context.Context,
	id int64,
) (*model.Room, error) {
	const query = `
		SELECT id, room_type_id, number, version
		FROM rooms
		WHERE id = $1
	`

	return scanRoom(r.pool.QueryRow(ctx, query, id))
}

func (r *RoomRepository) GetAll(
	ctx context.Context,
) ([]model.Room, error) {
	const query = `
		SELECT id, room_type_id, number, version
		FROM rooms
		ORDER BY id
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]model.Room, 0)

	for rows.Next() {
		rt, err := scanRoom(rows)
		if err != nil {
			return nil, err
		}

		result = append(result, *rt)
	}

	return result, rows.Err()
}

func (r *RoomRepository) Update(
	ctx context.Context,
	id, version int64,
	req model.UpdateRoomRequest,
) (*model.Room, error) {
	const query = `
		UPDATE rooms
		SET version = version + 1,
			room_type_id = COALESCE($1, room_type_id),
			number = COALESCE($2, number)
		WHERE id = $3 AND version = $4
		RETURNING id, room_type_id, number, version
	`

	var updated *model.Room
	err := pgx.BeginTxFunc(ctx, r.pool, pgx.TxOptions{IsoLevel: pgx.ReadCommitted}, func(tx pgx.Tx) error {
		if req.RoomTypeID != nil {
			var current int64
			const lock = "SELECT room_type_id FROM rooms WHERE id=$1 AND version=$2 FOR UPDATE"
			if err := tx.QueryRow(ctx, lock, id, version).Scan(&current); err != nil {
				return err
			}
			if current != *req.RoomTypeID {
				var linked bool
				const check = "SELECT EXISTS(SELECT 1 FROM booking_rooms WHERE room_id=$1)"
				if err := tx.QueryRow(ctx, check, id).Scan(&linked); err != nil {
					return err
				}
				if linked {
					return ErrBookingInput
				}
			}
		}
		var err error
		updated, err = scanRoom(tx.QueryRow(ctx, query, req.RoomTypeID, req.Number, id, version))
		return err
	})
	return updated, err
}

func (r *RoomRepository) Delete(
	ctx context.Context,
	id, version int64,
) error {
	const query = `DELETE FROM rooms WHERE id = $1 AND version = $2`

	result, err := r.pool.Exec(ctx, query, id, version)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}
