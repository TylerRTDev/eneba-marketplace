-- Cart items (temporary, cleared on checkout)
CREATE TABLE cart_items (
    id         BIGSERIAL PRIMARY KEY,
    user_id    BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    offer_id   BIGINT NOT NULL REFERENCES offers(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (user_id, offer_id)
);

CREATE INDEX idx_cart_items_user_id ON cart_items(user_id);

-- Add cart_items to existing track (for migration runner)
INSERT INTO schema_migrations (filename) VALUES ('002_cart_and_orders.up.sql') ON CONFLICT DO NOTHING;