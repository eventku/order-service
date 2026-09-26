ALTER TABLE transactions DROP CONSTRAINT IF EXISTS ck_transactions_quantity_positive;
ALTER TABLE transactions DROP COLUMN IF EXISTS quantity;
