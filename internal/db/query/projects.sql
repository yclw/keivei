-- name: CreateProject :exec
INSERT INTO "projects" ("id", "owner_id", "name", "description") VALUES (UUID(), $1, $2, $3);

-- name: GetProjectByID :one
SELECT * FROM "projects" WHERE "id" = $1 LIMIT 1;

-- name: GetProjectsByOwnerID :many
SELECT * FROM "projects" WHERE "owner_id" = $1;

-- name: UpdateProject :exec
UPDATE "projects" SET "name" = $3, "description" = $4 WHERE "id" = $1 AND "owner_id" = $2;

-- name: DeleteProject :exec
DELETE FROM "projects" WHERE "id" = $1 AND "owner_id" = $2;
