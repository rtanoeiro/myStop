-- name: ListStops :many
SELECT route_type_id, id, name, suburb
FROM stops
ORDER BY route_type_id, name, id;
