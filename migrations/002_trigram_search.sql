-- Drop old FTS5 contentless table
DROP TABLE IF EXISTS orders_fts;

-- Create FTS5 with trigram tokenizer for substring matching
CREATE VIRTUAL TABLE IF NOT EXISTS orders_fts USING fts5(
    order_id,
    client_name,
    client_phone,
    car_plate,
    tire_name,
    tokenize='trigram'
);
