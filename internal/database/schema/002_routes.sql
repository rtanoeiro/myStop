-- +goose Up
CREATE TABLE routes (
    id            INTEGER PRIMARY KEY,
    route_type_id INTEGER NOT NULL REFERENCES route_types (id),
    name          TEXT    NOT NULL,
    route_number  TEXT    NOT NULL
);

-- +goose Down
DROP TABLE routes;
