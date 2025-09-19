-- Удаляем процедуру
DROP FUNCTION IF EXISTS update_last_activity(VARCHAR(32));

-- Удаляем индексы
DROP INDEX IF EXISTS idx_items_nm_id;
DROP INDEX IF EXISTS idx_items_chrt_id;
DROP INDEX IF EXISTS idx_items_track_number;
DROP INDEX IF EXISTS idx_items_order_uid;

DROP INDEX IF EXISTS idx_payment_dt;
DROP INDEX IF EXISTS idx_payment_provider;
DROP INDEX IF EXISTS idx_payment_currency;

DROP INDEX IF EXISTS idx_delivery_email;
DROP INDEX IF EXISTS idx_delivery_phone;

DROP INDEX IF EXISTS idx_orders_date_created;
DROP INDEX IF EXISTS idx_orders_last_activity;
DROP INDEX IF EXISTS idx_orders_track_number;

-- Удаляем таблицы в правильном порядке (из-за внешних ключей)
DROP TABLE IF EXISTS items;
DROP TABLE IF EXISTS payment;
DROP TABLE IF EXISTS delivery;
DROP TABLE IF EXISTS orders;