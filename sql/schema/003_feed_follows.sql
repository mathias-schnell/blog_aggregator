-- +goose Up
CREATE TABLE feed_follows (
    user_id UUID NOT NULL,
    feed_id BIGINT NOT NULL,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    PRIMARY KEY (user_id, feed_id),
    FOREIGN KEY (user_id) 
        REFERENCES users(id) 
        ON DELETE CASCADE,
    FOREIGN KEY (feed_id) 
        REFERENCES feeds(id) 
        ON DELETE CASCADE
);

-- +goose Down
DROP TABLE feed_follows;