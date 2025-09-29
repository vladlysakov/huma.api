DO
$$
    BEGIN
        IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'friend_status') THEN
            CREATE TYPE friend_status AS ENUM ('pending', 'accepted', 'declined', 'canceled', 'blocked');
        END IF;
    END
$$;

CREATE TABLE IF NOT EXISTS core.user_relationships
(
    id           UUID PRIMARY KEY       DEFAULT gen_random_uuid(),
    requester_id UUID          NOT NULL REFERENCES core.users (id) ON DELETE CASCADE,
    addressee_id UUID          NOT NULL REFERENCES core.users (id) ON DELETE CASCADE,
    status       friend_status NOT NULL DEFAULT 'pending',
    blocked_by   UUID          NULL REFERENCES core.users (id) ON DELETE SET NULL,

    created_at   TIMESTAMPTZ   NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ   NOT NULL DEFAULT now(),
    responded_at TIMESTAMPTZ   NULL,

    CONSTRAINT chk_not_self CHECK (requester_id <> addressee_id)
);

CREATE UNIQUE INDEX IF NOT EXISTS ux_user_relationships_pair
    ON core.user_relationships (
                           LEAST(requester_id, addressee_id),
                           GREATEST(requester_id, addressee_id)
        );

CREATE INDEX IF NOT EXISTS ix_user_relationships_requester ON core.user_relationships (requester_id);
CREATE INDEX IF NOT EXISTS ix_user_relationships_addressee ON core.user_relationships (addressee_id);
CREATE INDEX IF NOT EXISTS ix_user_relationships_status    ON core.user_relationships (status);