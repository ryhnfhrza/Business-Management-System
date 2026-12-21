-- name: PingDatabase :one
SELECT 1 AS ok;

-- name: CountFoundationChecks :one
SELECT COUNT(*) AS total FROM foundation_checks;
