-- name: CreatePasswordCredential :exec
INSERT INTO password_credentials (user_id, password_hash)
VALUES ($1, $2);

-- name: GetPasswordCredentialByUserID :one
SELECT * FROM password_credentials
WHERE user_id = $1;
