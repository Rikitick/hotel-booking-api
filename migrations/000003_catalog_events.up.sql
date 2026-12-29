BEGIN;
ALTER TABLE hotels ADD COLUMN version bigint NOT NULL DEFAULT 1;
ALTER TABLE room_types ADD COLUMN version bigint NOT NULL DEFAULT 1;
ALTER TABLE rooms ADD COLUMN version bigint NOT NULL DEFAULT 1;
ALTER TABLE room_prices ADD COLUMN version bigint NOT NULL DEFAULT 1;

CREATE TABLE booking_outbox (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    booking_id bigint NOT NULL,
    payload jsonb NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    published_at timestamptz
);
CREATE INDEX booking_outbox_pending ON booking_outbox(id) WHERE published_at IS NULL;
COMMIT;
