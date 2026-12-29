BEGIN;
DROP TRIGGER invalidate_prices ON room_prices;
DROP TRIGGER invalidate_rooms ON rooms;
DROP TRIGGER invalidate_types ON room_types;
DROP TRIGGER invalidate_hotels ON hotels;
DROP FUNCTION bump_hotel_search_revision();
DROP TABLE hotel_search_revision;
DROP INDEX room_prices_by_cost, hotels_rating_idx, hotels_city_trgm, hotels_name_trgm;
COMMIT;
