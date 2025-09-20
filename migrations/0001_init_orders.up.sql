-- =====================
-- Таблица заказов
-- =====================
CREATE TABLE IF NOT EXISTS orders (
    order_uid        VARCHAR(32) PRIMARY KEY,
    track_number     VARCHAR(32) NOT NULL,
    entry            VARCHAR(16) NOT NULL,
    locale           VARCHAR(8)  NOT NULL,
    internal_signature VARCHAR(128),
    customer_id      VARCHAR(64),
    delivery_service VARCHAR(64),
    shardkey         VARCHAR(8),
    sm_id            INT,
    date_created     TIMESTAMPTZ NOT NULL,
    oof_shard        VARCHAR(8),
    last_activity    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Индексы для быстрого поиска заказов
CREATE INDEX IF NOT EXISTS idx_orders_track_number ON orders(track_number);
CREATE INDEX IF NOT EXISTS idx_orders_last_activity ON orders(last_activity DESC);
CREATE INDEX IF NOT EXISTS idx_orders_date_created ON orders(date_created DESC);

-- =================================
-- Таблица доставки (один к одному)
-- =================================
CREATE TABLE IF NOT EXISTS delivery (
    order_uid VARCHAR(32) PRIMARY KEY,
    name      VARCHAR(128) NOT NULL,
    phone     VARCHAR(32)  NOT NULL,
    zip       VARCHAR(16),
    city      VARCHAR(64)  NOT NULL,
    address   VARCHAR(256) NOT NULL,
    region    VARCHAR(64)  NOT NULL,
    email     VARCHAR(128),
    CONSTRAINT fk_delivery_order FOREIGN KEY(order_uid) REFERENCES orders(order_uid) ON DELETE CASCADE
);

-- Индексы для поиска по контактным данным
CREATE INDEX IF NOT EXISTS idx_delivery_phone ON delivery(phone);
CREATE INDEX IF NOT EXISTS idx_delivery_email ON delivery(email) WHERE email IS NOT NULL;

-- ==============================
-- Таблица оплаты (один к одному)
-- ==============================
CREATE TABLE IF NOT EXISTS payment (
    transaction   VARCHAR(32) PRIMARY KEY,
    request_id    VARCHAR(64),
    currency      VARCHAR(16) NOT NULL,
    provider      VARCHAR(64) NOT NULL,
    amount        DECIMAL(15,2) NOT NULL CHECK (amount >= 0),
    payment_dt    BIGINT NOT NULL,
    bank          VARCHAR(64),
    delivery_cost DECIMAL(15,2) NOT NULL CHECK (delivery_cost >= 0),
    goods_total   DECIMAL(15,2) NOT NULL CHECK (goods_total >= 0),
    custom_fee    DECIMAL(15,2) NOT NULL CHECK (custom_fee >= 0),
    CONSTRAINT fk_payment_order FOREIGN KEY(transaction) REFERENCES orders(order_uid) ON DELETE CASCADE
);

-- Индекс для поиска платежей
CREATE INDEX IF NOT EXISTS idx_payment_currency ON payment(currency);
CREATE INDEX IF NOT EXISTS idx_payment_provider ON payment(provider);
CREATE INDEX IF NOT EXISTS idx_payment_dt ON payment(payment_dt DESC);

-- ================================
-- Таблица товаров (один ко многим)
-- ================================
CREATE TABLE IF NOT EXISTS items (
    id SERIAL PRIMARY KEY,
    order_uid    VARCHAR(32) NOT NULL,
    chrt_id      BIGINT NOT NULL,
    track_number VARCHAR(32) NOT NULL,
    price        DECIMAL(15,2) NOT NULL CHECK (price >= 0),
    rid          VARCHAR(64),
    name         VARCHAR(128),
    sale         INT NOT NULL CHECK (sale >= 0 AND sale <= 100),
    size         VARCHAR(16),
    total_price  DECIMAL(15,2) NOT NULL CHECK (total_price >= 0),
    nm_id        BIGINT NOT NULL,
    brand        VARCHAR(64),
    status       INT NOT NULL,
    CONSTRAINT fk_items_order FOREIGN KEY(order_uid) REFERENCES orders(order_uid) ON DELETE CASCADE
);

-- Индексы для поиска товаров
CREATE INDEX IF NOT EXISTS idx_items_order_uid ON items(order_uid);
CREATE INDEX IF NOT EXISTS idx_items_track_number ON items(track_number);
CREATE INDEX IF NOT EXISTS idx_items_chrt_id ON items(chrt_id);
CREATE INDEX IF NOT EXISTS idx_items_nm_id ON items(nm_id);

-- Добавляем комментарии к таблицам и полям для документации
COMMENT ON TABLE orders IS 'Основная таблица заказов';
COMMENT ON COLUMN orders.order_uid IS 'Уникальный идентификатор заказа (PK)';
COMMENT ON COLUMN orders.last_activity IS 'Время последнего обращения к заказу для LRU кеша';

COMMENT ON TABLE delivery IS 'Информация о доставке заказа';
COMMENT ON TABLE payment IS 'Информация об оплате заказа';
COMMENT ON TABLE items IS 'Товары в заказе';

-- -- Создаем процедуру для обновления last_activity
-- CREATE OR REPLACE FUNCTION update_last_activity(p_order_uid VARCHAR(32))
-- RETURNS VOID AS $$
-- BEGIN
--     UPDATE orders 
--     SET last_activity = NOW() 
--     WHERE order_uid = p_order_uid;
-- END;
-- $$ LANGUAGE plpgsql;