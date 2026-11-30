ALTER TABLE cart_items ADD COLUMN quantity INT NOT NULL DEFAULT 1;
DROP INDEX IF EXISTS idx_cart_items_user_id;
CREATE INDEX idx_cart_items_user_id ON cart_items(user_id);
ALTER TABLE cart_items DROP CONSTRAINT IF EXISTS cart_items_user_id_offer_id_key;
CREATE UNIQUE INDEX idx_cart_items_user_offer ON cart_items(user_id, offer_id);