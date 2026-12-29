BEGIN;
CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE INDEX hotels_name_trgm ON hotels USING gin (lower(name) gin_trgm_ops);
CREATE INDEX hotels_city_trgm ON hotels USING gin (lower(city) gin_trgm_ops);
CREATE INDEX hotels_rating_idx ON hotels(rating);
CREATE INDEX room_prices_by_cost ON room_prices(room_type_id, price);

CREATE TABLE hotel_search_revision (
    singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
    revision uuid NOT NULL DEFAULT gen_random_uuid()
);
INSERT INTO hotel_search_revision DEFAULT VALUES;

CREATE FUNCTION bump_hotel_search_revision() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    UPDATE hotel_search_revision SET revision = gen_random_uuid();
    RETURN NULL;
END;
$$;

CREATE TRIGGER invalidate_hotels AFTER INSERT OR UPDATE OR DELETE OR TRUNCATE ON hotels
FOR EACH STATEMENT EXECUTE FUNCTION bump_hotel_search_revision();
CREATE TRIGGER invalidate_types AFTER INSERT OR UPDATE OR DELETE OR TRUNCATE ON room_types
FOR EACH STATEMENT EXECUTE FUNCTION bump_hotel_search_revision();
CREATE TRIGGER invalidate_rooms AFTER INSERT OR UPDATE OR DELETE OR TRUNCATE ON rooms
FOR EACH STATEMENT EXECUTE FUNCTION bump_hotel_search_revision();
CREATE TRIGGER invalidate_prices AFTER INSERT OR UPDATE OR DELETE OR TRUNCATE ON room_prices
FOR EACH STATEMENT EXECUTE FUNCTION bump_hotel_search_revision();
COMMIT;
