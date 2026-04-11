-- SQLite doesn't support DROP COLUMN before 3.35.0
-- Recreate orders table without client_address and tire_condition
CREATE TABLE orders_new (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    client_name TEXT NOT NULL,
    client_phone TEXT NOT NULL,
    car_plate TEXT NOT NULL,
    tire_name TEXT NOT NULL,
    quantity INTEGER NOT NULL,
    with_rims BOOLEAN NOT NULL DEFAULT 0,
    seasonality TEXT DEFAULT '' CHECK (seasonality IN ('winter', 'summer', 'allseason', '')),
    received_date DATE,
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

-- Merge client_address and tire_condition into notes before dropping columns
INSERT INTO orders_new
SELECT id, client_name, client_phone, car_plate, tire_name, quantity, with_rims, seasonality, received_date, storage_until, price, status, returned_date, consent_given,
  CASE
    WHEN COALESCE(tire_condition, '') != '' AND COALESCE(notes, '') != '' THEN tire_condition || '; ' || notes
    WHEN COALESCE(tire_condition, '') != '' THEN tire_condition
    WHEN COALESCE(notes, '') != '' THEN notes
    ELSE ''
  END,
  created_by, created_at, updated_at FROM orders;

DROP TABLE orders;
ALTER TABLE orders_new RENAME TO orders;

CREATE TRIGGER IF NOT EXISTS orders_updated_at AFTER UPDATE ON orders
BEGIN UPDATE orders SET updated_at = CURRENT_TIMESTAMP WHERE id = NEW.id; END;

CREATE INDEX IF NOT EXISTS idx_orders_status ON orders(status);
CREATE INDEX IF NOT EXISTS idx_orders_created_by ON orders(created_by);
