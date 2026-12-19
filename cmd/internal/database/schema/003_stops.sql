-- +goose Up
-- PTV identifies a stop by its transport type and its ID together.
CREATE TABLE stops (
    id              INTEGER NOT NULL,
    stop_lat        REAL NOT NULL,
    stop_long       REAL NOT NULL,
    route_type_id   INTEGER NOT NULL REFERENCES route_types (id),
    name            TEXT    NOT NULL,
    suburb          TEXT    NOT NULL,
    PRIMARY KEY (route_type_id, id)
);

-- One row for each stop that a route serves.
CREATE TABLE route_stops (
    route_id      INTEGER NOT NULL REFERENCES routes (id) ON DELETE CASCADE,
    route_type_id INTEGER NOT NULL,
    stop_id       INTEGER NOT NULL,
    stop_sequence INTEGER NOT NULL, -- position of the stop along this route
    PRIMARY KEY (route_id, stop_id),
    FOREIGN KEY (route_type_id, stop_id) REFERENCES stops (route_type_id, id)
);

-- +goose Down
DROP TABLE route_stops;
DROP TABLE stops;
