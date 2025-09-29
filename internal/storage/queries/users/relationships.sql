-- name: SendFriendRequest :one
-- Надіслати запит у друзі (або «пере-відкрити», якщо було declined/canceled)
INSERT INTO core.user_relationships (requester_id, addressee_id, status, blocked_by)
VALUES ($1, $2, 'pending', NULL)
ON CONFLICT ((LEAST(requester_id, addressee_id)), (GREATEST(requester_id, addressee_id)))
    DO UPDATE SET status       = CASE
                                     WHEN core.user_relationships.status IN ('canceled', 'declined') THEN 'pending'
                                     ELSE core.user_relationships.status
    END,
                  requester_id = CASE
                                     WHEN core.user_relationships.status IN ('canceled', 'declined')
                                         THEN EXCLUDED.requester_id
                                     ELSE core.user_relationships.requester_id
                      END,
                  addressee_id = CASE
                                     WHEN core.user_relationships.status IN ('canceled', 'declined')
                                         THEN EXCLUDED.addressee_id
                                     ELSE core.user_relationships.addressee_id
                      END,
                  blocked_by   = CASE
                                     WHEN core.user_relationships.status IN ('canceled', 'declined') THEN NULL
                                     ELSE core.user_relationships.blocked_by
                      END
WHERE core.user_relationships.status IN ('canceled', 'declined')
RETURNING *;

-- name: AcceptFriendRequest :one
UPDATE core.user_relationships
SET status       = 'accepted',
    responded_at = now(),
    blocked_by   = NULL
WHERE requester_id = $2
  AND addressee_id = $1
  AND status = 'pending'
RETURNING *;

-- name: DeclineFriendRequest :one
UPDATE core.user_relationships
SET status       = 'declined',
    responded_at = now()
WHERE requester_id = $2
  AND addressee_id = $1
  AND status = 'pending'
RETURNING *;

-- name: CancelOwnPendingRequest :one
UPDATE core.user_relationships
SET status       = 'canceled',
    responded_at = now()
WHERE requester_id = $1
  AND addressee_id = $2
  AND status = 'pending'
RETURNING *;

-- name: Unfriend :one
UPDATE core.user_relationships
SET status       = 'canceled',
    responded_at = now()
WHERE status = 'accepted'
  AND LEAST(requester_id, addressee_id) = LEAST($1, $2)
  AND GREATEST(requester_id, addressee_id) = GREATEST($1, $2)
RETURNING *;

-- name: BlockUser :one
WITH upsert AS (
    INSERT INTO core.user_relationships (requester_id, addressee_id, status, blocked_by)
        VALUES ($1, $2, 'blocked', $1)
        ON CONFLICT ((LEAST(requester_id, addressee_id)), (GREATEST(requester_id, addressee_id)))
            DO UPDATE SET status = 'blocked', blocked_by = $1, responded_at = now()
        RETURNING *)
SELECT *
FROM upsert;

-- name: UnblockUser :one
UPDATE core.user_relationships
SET status='canceled',
    blocked_by=NULL,
    responded_at=now()
WHERE status = 'blocked'
  AND blocked_by = $1
  AND LEAST(requester_id, addressee_id) = LEAST($1, $2)
  AND GREATEST(requester_id, addressee_id) = GREATEST($1, $2)
RETURNING *;

-- name: ListFriends :many
SELECT u.*
FROM core.user_relationships r
         JOIN core.users u
              ON u.id = CASE WHEN r.requester_id = $1 THEN r.addressee_id ELSE r.requester_id END
WHERE r.status = 'accepted'
  AND ($1 = r.requester_id OR $1 = r.addressee_id)
ORDER BY r.responded_at DESC NULLS LAST, r.created_at DESC, u.id
LIMIT $2 OFFSET $3;

-- name: CountFriends :one
SELECT COUNT(*)::bigint AS total
FROM core.user_relationships r
WHERE r.status = 'accepted'
  AND ($1 = r.requester_id OR $1 = r.addressee_id);

-- name: IncomingPending :many
SELECT requester_id AS from_user, created_at
FROM core.user_relationships
WHERE status = 'pending'
  AND addressee_id = $1
ORDER BY created_at DESC;

-- name: OutgoingPending :many
SELECT addressee_id AS to_user, created_at
FROM core.user_relationships
WHERE status = 'pending'
  AND requester_id = $1
ORDER BY created_at DESC;
