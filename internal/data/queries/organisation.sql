-- name: GetMaxTemplatesByOrgID :one
SELECT * FROM organisation
WHERE id = $1;

-- name: CreateOrganisation :one
INSERT INTO organisation (name)
VALUES ($1)
RETURNING *;

-- name: GetOrganisationByName :one
SELECT * FROM organisation
WHERE name = $1;
