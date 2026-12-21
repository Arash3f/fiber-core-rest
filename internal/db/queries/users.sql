-- name: FindUserByID :one
SELECT
    "id",
    "username",
    "name",
    "active",
    "role"::text AS "role",
    "passwordHash",
    "refreshTokenHash",
    "createdDate",
    "updatedDate"
FROM "users"
WHERE "id" = $1;

-- name: FindUserByUsername :one
SELECT
    "id",
    "username",
    "name",
    "active",
    "role"::text AS "role",
    "passwordHash",
    "refreshTokenHash",
    "createdDate",
    "updatedDate"
FROM "users"
WHERE "username" = $1;

-- name: CreateUser :one
INSERT INTO "users" (
    "id",
    "username",
    "name",
    "active",
    "role",
    "passwordHash",
    "createdDate",
    "updatedDate"
) VALUES (
    sqlc.arg(id),
    sqlc.arg(username),
    sqlc.arg(name),
    true,
    sqlc.arg(role)::"Role",
    sqlc.arg(password_hash),
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP
)
RETURNING
    "id",
    "username",
    "name",
    "active",
    "role"::text AS "role",
    "passwordHash",
    "refreshTokenHash",
    "createdDate",
    "updatedDate";

-- name: UpdateUserProfile :one
UPDATE "users"
SET
    "name" = COALESCE(sqlc.narg(name), "name"),
    "username" = COALESCE(sqlc.narg(username), "username"),
    "active" = COALESCE(sqlc.narg(active), "active"),
    "role" = COALESCE(sqlc.narg(role)::"Role", "role"),
    "updatedDate" = CURRENT_TIMESTAMP
WHERE "id" = sqlc.arg(id)
RETURNING
    "id",
    "username",
    "name",
    "active",
    "role"::text AS "role",
    "passwordHash",
    "refreshTokenHash",
    "createdDate",
    "updatedDate";

-- name: CountUsers :one
SELECT COUNT(*)::bigint AS count
FROM "users"
WHERE
    (sqlc.narg(id)::uuid IS NULL OR "id" = sqlc.narg(id))
    AND (sqlc.narg(username)::text IS NULL OR "username" ILIKE sqlc.narg(username) ESCAPE '\')
    AND (sqlc.narg(name)::text IS NULL OR "name" ILIKE sqlc.narg(name) ESCAPE '\')
    AND (sqlc.narg(role)::text IS NULL OR "role" = sqlc.narg(role)::"Role")
    AND (sqlc.narg(active)::bool IS NULL OR "active" = sqlc.narg(active));

-- name: ListUsers :many
SELECT
    "id",
    "username",
    "name",
    "active",
    "role"::text AS "role",
    "passwordHash",
    "refreshTokenHash",
    "createdDate",
    "updatedDate"
FROM "users"
WHERE
    (sqlc.narg(id)::uuid IS NULL OR "id" = sqlc.narg(id))
    AND (sqlc.narg(username)::text IS NULL OR "username" ILIKE sqlc.narg(username) ESCAPE '\')
    AND (sqlc.narg(name)::text IS NULL OR "name" ILIKE sqlc.narg(name) ESCAPE '\')
    AND (sqlc.narg(role)::text IS NULL OR "role" = sqlc.narg(role)::"Role")
    AND (sqlc.narg(active)::bool IS NULL OR "active" = sqlc.narg(active))
ORDER BY
    CASE WHEN sqlc.arg(sort_field)::text = '' THEN "createdDate" END ASC,
    CASE WHEN sqlc.arg(sort_field)::text = '' THEN "id" END ASC,
    CASE WHEN sqlc.arg(sort_field)::text = 'id' AND NOT sqlc.arg(sort_desc)::bool THEN "id" END ASC,
    CASE WHEN sqlc.arg(sort_field)::text = 'id' AND sqlc.arg(sort_desc)::bool THEN "id" END DESC,
    CASE WHEN sqlc.arg(sort_field)::text = 'username' AND NOT sqlc.arg(sort_desc)::bool THEN "username" END ASC,
    CASE WHEN sqlc.arg(sort_field)::text = 'username' AND sqlc.arg(sort_desc)::bool THEN "username" END DESC,
    CASE WHEN sqlc.arg(sort_field)::text = 'name' AND NOT sqlc.arg(sort_desc)::bool THEN "name" END ASC,
    CASE WHEN sqlc.arg(sort_field)::text = 'name' AND sqlc.arg(sort_desc)::bool THEN "name" END DESC,
    CASE WHEN sqlc.arg(sort_field)::text = 'active' AND NOT sqlc.arg(sort_desc)::bool THEN "active" END ASC,
    CASE WHEN sqlc.arg(sort_field)::text = 'active' AND sqlc.arg(sort_desc)::bool THEN "active" END DESC,
    CASE WHEN sqlc.arg(sort_field)::text = 'role' AND NOT sqlc.arg(sort_desc)::bool THEN "role" END ASC,
    CASE WHEN sqlc.arg(sort_field)::text = 'role' AND sqlc.arg(sort_desc)::bool THEN "role" END DESC,
    CASE WHEN sqlc.arg(sort_field)::text = 'passwordHash' AND NOT sqlc.arg(sort_desc)::bool THEN "passwordHash" END ASC,
    CASE WHEN sqlc.arg(sort_field)::text = 'passwordHash' AND sqlc.arg(sort_desc)::bool THEN "passwordHash" END DESC,
    CASE WHEN sqlc.arg(sort_field)::text = 'refreshTokenHash' AND NOT sqlc.arg(sort_desc)::bool THEN "refreshTokenHash" END ASC,
    CASE WHEN sqlc.arg(sort_field)::text = 'refreshTokenHash' AND sqlc.arg(sort_desc)::bool THEN "refreshTokenHash" END DESC,
    CASE WHEN sqlc.arg(sort_field)::text = 'createdDate' AND NOT sqlc.arg(sort_desc)::bool THEN "createdDate" END ASC,
    CASE WHEN sqlc.arg(sort_field)::text = 'createdDate' AND sqlc.arg(sort_desc)::bool THEN "createdDate" END DESC,
    CASE WHEN sqlc.arg(sort_field)::text = 'updatedDate' AND NOT sqlc.arg(sort_desc)::bool THEN "updatedDate" END ASC,
    CASE WHEN sqlc.arg(sort_field)::text = 'updatedDate' AND sqlc.arg(sort_desc)::bool THEN "updatedDate" END DESC
LIMIT sqlc.arg(take_count) OFFSET sqlc.arg(skip_count);

-- name: ReplacePassword :execrows
UPDATE "users"
SET
    "passwordHash" = $2,
    "refreshTokenHash" = NULL,
    "updatedDate" = CURRENT_TIMESTAMP
WHERE "id" = $1;

-- name: SaveRefreshToken :execrows
UPDATE "users"
SET
    "refreshTokenHash" = $2,
    "updatedDate" = CURRENT_TIMESTAMP
WHERE "id" = $1;

-- name: RotateRefreshToken :execrows
UPDATE "users"
SET
    "refreshTokenHash" = sqlc.arg(new_refresh_token_hash),
    "updatedDate" = CURRENT_TIMESTAMP
WHERE "id" = sqlc.arg(id) AND "refreshTokenHash" = sqlc.arg(old_refresh_token_hash);

-- name: ClearRefreshToken :execrows
UPDATE "users"
SET
    "refreshTokenHash" = NULL,
    "updatedDate" = CURRENT_TIMESTAMP
WHERE "id" = $1;

-- name: DeactivateUser :execrows
UPDATE "users"
SET
    "active" = false,
    "refreshTokenHash" = NULL,
    "updatedDate" = CURRENT_TIMESTAMP
WHERE "id" = $1;

-- name: UpsertSeedUser :exec
INSERT INTO "users" (
    "id",
    "username",
    "name",
    "active",
    "role",
    "passwordHash",
    "createdDate",
    "updatedDate"
) VALUES (
    sqlc.arg(id),
    sqlc.arg(username),
    sqlc.arg(name),
    true,
    sqlc.arg(role)::"Role",
    sqlc.arg(password_hash),
    CURRENT_TIMESTAMP,
    CURRENT_TIMESTAMP
)
ON CONFLICT ("username") DO UPDATE
SET
    "name" = EXCLUDED."name",
    "role" = EXCLUDED."role",
    "passwordHash" = EXCLUDED."passwordHash",
    "active" = true,
    "updatedDate" = CURRENT_TIMESTAMP;
