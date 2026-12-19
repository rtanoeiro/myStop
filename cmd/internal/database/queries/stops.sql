-- name: ListStops :many
SELECT id, stop_lat, stop_long, route_type_id, name, suburb
FROM stops
ORDER BY route_type_id, name, id;
