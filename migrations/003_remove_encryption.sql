-- Remove field-level encryption: recreate orders table with TEXT columns instead of BLOB.
-- App is freshly deployed with only test data, so we drop and recreate.

DROP TABLE IF EXISTS orders_fts;
DROP TABLE IF EXISTS orders;

CREATE TABLE orders (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    client_name TEXT NOT NULL,
    client_phone TEXT NOT NULL,
    client_address TEXT DEFAULT '',
    car_plate TEXT NOT NULL,
    tire_name TEXT NOT NULL,
    tire_condition TEXT DEFAULT '',
    quantity INTEGER NOT NULL,
    with_rims BOOLEAN NOT NULL DEFAULT 0,
    seasonality TEXT DEFAULT '' CHECK (seasonality IN ('winter', 'summer', 'allseason', '')),
    received_date DATE NOT NULL,
    storage_until DATE,
    price INTEGER,
    status TEXT NOT NULL DEFAULT 'stored' CHECK (status IN ('stored', 'returned')),
    returned_date DATE,
    consent_given BOOLEAN NOT NULL DEFAULT 1,
    notes TEXT DEFAULT '',
    created_by INTEGER NOT NULL REFERENCES users(id),
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TRIGGER IF NOT EXISTS orders_updated_at
AFTER UPDATE ON orders
BEGIN
    UPDATE orders SET updated_at = CURRENT_TIMESTAMP WHERE id = NEW.id;
END;

CREATE VIRTUAL TABLE IF NOT EXISTS orders_fts USING fts5(
    order_id,
    client_name,
    client_phone,
    car_plate,
    tire_name,
    tokenize='trigram'
);
