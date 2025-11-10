-- name: CreateUser :exec
INSERT INTO "users" ("id","username", "password") VALUES (UUID(), $1, $2);

-- name: GetUserByUsername :one
SELECT * FROM "users" WHERE "username" = $1 LIMIT 1;

-- name: GetUserByUID :one
SELECT * FROM "users" WHERE "id" = $1 LIMIT 1;

-- name: GetUserByUsernameAndPassword :one
SELECT * FROM "users" WHERE "username" = $1 AND "password" = $2 LIMIT 1;

-- name: UpdateUser :exec
UPDATE "users" SET "username" = $2, "password" = $3 WHERE "id" = $1;

-- name: DeleteUser :exec
DELETE FROM "users" WHERE "id" = $1;