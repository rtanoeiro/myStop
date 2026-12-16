-- name: AddRoute :exec
INSERT INTO route_types (id, name)
VALUES (sqlc.arg(id), sqlc.arg(name));

-- name: ListRouteTypes :many
SELECT id, name
FROM route_types
ORDER BY id;
