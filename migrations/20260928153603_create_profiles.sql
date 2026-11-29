-- +goose Up
CREATE TABLE profiles
(
    user_id uuid PRIMARY KEY,
    created_at timestamptz NOT NULL
);

-- +goose Down
DROP TABLE profiles;
