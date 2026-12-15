-- +goose Up
CREATE TABLE route_types (
    id   INTEGER PRIMARY KEY,
    name TEXT    NOT NULL
);

-- +goose Down
DROP TABLE route_types;
