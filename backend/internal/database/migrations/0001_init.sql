CREATE TABLE users (
    id            uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    name          text        NOT NULL,
    email         text        NOT NULL,
    password_hash text        NOT NULL,
    role          text        NOT NULL CHECK (role IN ('owner', 'customer')),
    created_at    timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT users_email_key UNIQUE (email),
    CONSTRAINT users_email_normalized CHECK (email = lower(btrim(email)))
);

CREATE TABLE auth_sessions (
    id         uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    uuid        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at timestamptz NOT NULL,
    revoked_at timestamptz
);
CREATE INDEX auth_sessions_user ON auth_sessions (user_id);

CREATE TABLE refresh_tokens (
    token_hash text        PRIMARY KEY,
    session_id uuid        NOT NULL REFERENCES auth_sessions(id) ON DELETE CASCADE,
    used_at    timestamptz
);
CREATE INDEX refresh_tokens_session ON refresh_tokens (session_id);

CREATE TABLE restaurants (
    id          uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id    uuid        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name        text        NOT NULL,
    description text        NOT NULL,
    address     text        NOT NULL,
    cuisine     text        NOT NULL,
    image_url   text,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT restaurants_owner_id_key UNIQUE (owner_id)
);

CREATE TABLE menu_items (
    id            uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    restaurant_id uuid        NOT NULL REFERENCES restaurants(id) ON DELETE CASCADE,
    name          text        NOT NULL,
    description   text        NOT NULL,
    category      text        NOT NULL,
    food_type     text        NOT NULL CHECK (food_type IN ('veg', 'non_veg')),
    price_paise   bigint      NOT NULL CHECK (price_paise >= 0),
    image_url     text,
    is_available  boolean     NOT NULL,
    version       integer     NOT NULL DEFAULT 1,
    archived_at   timestamptz,
    updated_at    timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX menu_items_live ON menu_items (restaurant_id, category, name) WHERE archived_at IS NULL;

CREATE TABLE subscriptions (
    id                  uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id             uuid        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    item_id             uuid        NOT NULL REFERENCES menu_items(id) ON DELETE CASCADE,
    status              text        NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'notified', 'cancelled')),
    subscribed_version  integer     NOT NULL,
    created_at          timestamptz NOT NULL DEFAULT now(),
    completed_at        timestamptz,
    cancellation_reason text,
    CHECK ((status = 'active') = (completed_at IS NULL))
);

CREATE UNIQUE INDEX subscriptions_one_active ON subscriptions (user_id, item_id) WHERE status = 'active';
CREATE INDEX subscriptions_item_status ON subscriptions (item_id, status);
CREATE INDEX subscriptions_user_status ON subscriptions (user_id, status); 

CREATE TABLE outbox_events (
    id           uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    item_id      uuid        NOT NULL REFERENCES menu_items(id) ON DELETE CASCADE,
    item_version integer     NOT NULL,
    created_at   timestamptz NOT NULL DEFAULT now(),
    published_at timestamptz,
    UNIQUE (item_id, item_version)
);
CREATE INDEX outbox_unpublished ON outbox_events (created_at) WHERE published_at IS NULL;

CREATE TABLE notifications (
    id                  uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    subscription_id     uuid        NOT NULL REFERENCES subscriptions(id) ON DELETE CASCADE,
    event_id            uuid        NOT NULL REFERENCES outbox_events(id) ON DELETE CASCADE,
    item_version        integer     NOT NULL,
    status              text        NOT NULL DEFAULT 'pending'
                        CHECK (status IN ('pending', 'sending', 'sent', 'failed', 'skipped')),
    attempts            integer     NOT NULL DEFAULT 0,
    next_attempt_at     timestamptz NOT NULL DEFAULT now(),
    first_attempt_at    timestamptz,
    delivery_uncertain  boolean     NOT NULL DEFAULT false,
    provider_message_id text,
    last_error          text,
    email_payload       jsonb       NOT NULL,
    created_at          timestamptz NOT NULL DEFAULT now(),
    sent_at             timestamptz,
    CONSTRAINT notifications_subscription_event_key UNIQUE (subscription_id, event_id)
);
CREATE UNIQUE INDEX notifications_one_sent ON notifications (subscription_id) WHERE status = 'sent';
CREATE INDEX notifications_due ON notifications (next_attempt_at) WHERE status IN ('pending', 'sending');
