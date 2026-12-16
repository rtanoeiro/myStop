-- name: ListRoutes :many
-- Sorting by length first puts route 11 before route 109.
SELECT id, route_type_id, name, route_number
FROM routes
ORDER BY route_type_id, length(route_number), route_number, name, id;
