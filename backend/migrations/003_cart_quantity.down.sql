ALTER TABLE cart_items DROP COLUMN IF EXISTS quantity;
DROP INDEX IF EXISTS idx_cart_items_user_offer;
ALTER TABLE cart_items ADD UNIQUE (user_id, offer_id);