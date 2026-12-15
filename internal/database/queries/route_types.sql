-- name: AddRoute :exec
INSERT INTO route_types (id, name)
VALUES (sqlc.arg(id), sqlc.arg(name));