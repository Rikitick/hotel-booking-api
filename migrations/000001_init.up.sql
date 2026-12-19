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