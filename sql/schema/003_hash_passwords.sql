-- +goose Up
ALTER table users
ADD COLUMN hashed_password TEXT not null DEFAULT 'unset';


-- +goose Down
ALTER table users
DROP COLUMN hashed_password;