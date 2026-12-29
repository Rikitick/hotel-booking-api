BEGIN;
DROP TABLE booking_outbox;
ALTER TABLE room_prices DROP COLUMN version;
ALTER TABLE rooms DROP COLUMN version;
ALTER TABLE room_types DROP COLUMN version;
ALTER TABLE hotels DROP COLUMN version;
COMMIT;
