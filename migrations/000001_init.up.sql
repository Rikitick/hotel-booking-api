BEGIN;

-- 1. Hotels
CREATE TABLE hotels (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name VARCHAR(200) NOT NULL,
    city VARCHAR(100) NOT NULL,
    address TEXT NOT NULL,
    description TEXT,
    rating NUMERIC(3, 2) NOT NULL DEFAULT 0,

    CONSTRAINT hotels_rating_check
        CHECK (rating BETWEEN 0 AND 5)
);

-- 2. Users
CREATE TABLE users (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    first_name VARCHAR(100) NOT NULL,
    last_name VARCHAR(100) NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    role VARCHAR(20) NOT NULL DEFAULT 'user',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT users_role_check
        CHECK (role IN ('user', 'admin'))
);

-- 3. Room types
CREATE TABLE room_types (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    hotel_id BIGINT NOT NULL REFERENCES hotels(id),
    name VARCHAR(100) NOT NULL,
    description TEXT,
    capacity INTEGER NOT NULL,

    CONSTRAINT room_types_capacity_check
        CHECK (capacity > 0),

    CONSTRAINT room_types_name_unique
        UNIQUE (hotel_id, name)
);

-- 4. Rooms
CREATE TABLE rooms (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    room_type_id BIGINT NOT NULL REFERENCES room_types(id),
    number VARCHAR(20) NOT NULL,

    CONSTRAINT rooms_number_unique
        UNIQUE (room_type_id, number)
);

-- 5. Room prices
CREATE TABLE room_prices (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    room_type_id BIGINT NOT NULL REFERENCES room_types(id),
    date DATE NOT NULL,
    price NUMERIC(10, 2) NOT NULL,

    CONSTRAINT room_prices_price_check
        CHECK (price >= 0),

    CONSTRAINT room_prices_date_unique
        UNIQUE (room_type_id, date)
);

-- 6. Bookings
CREATE TABLE bookings (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id),
    hotel_id BIGINT NOT NULL REFERENCES hotels(id),
    check_in DATE NOT NULL,
    check_out DATE NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    total_price NUMERIC(12, 2) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT bookings_dates_check
        CHECK (check_out > check_in),

    CONSTRAINT bookings_status_check
        CHECK (status IN (
            'pending',
            'confirmed',
            'cancelled',
            'completed'
        )),

    CONSTRAINT bookings_total_price_check
        CHECK (total_price >= 0)
);

-- 7. Booking rooms
CREATE TABLE booking_rooms (
    booking_id BIGINT NOT NULL REFERENCES bookings(id),
    room_id BIGINT NOT NULL REFERENCES rooms(id),
    price NUMERIC(12, 2) NOT NULL,

    PRIMARY KEY (booking_id, room_id),

    CONSTRAINT booking_rooms_price_check
        CHECK (price >= 0)
);

-- Indexes
CREATE INDEX idx_hotels_city
    ON hotels(city);

CREATE INDEX idx_bookings_user_id
    ON bookings(user_id);

CREATE INDEX idx_bookings_hotel_id
    ON bookings(hotel_id);

CREATE INDEX idx_booking_rooms_room_id
    ON booking_rooms(room_id);

COMMIT;