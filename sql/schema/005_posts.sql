-- +goose Up
CREATE TABLE posts (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    title text NOT NULL,
    url TEXT NOT NULL,
    description TEXT NOT NULL,
    published_at TIMESTAMP,
    feed_id BIGSERIAL NOT NULL 
        REFERENCES feeds(id) 
        ON DELETE CASCADE,
    UNIQUE (url)
);

-- +goose Down
DROP TABLE posts;