-- Jumlah tiket yang dibeli pada transaksi ini. Dibutuhkan supaya callback
-- payment gateway (async, terpisah dari request awal) tahu berapa tiket
-- yang harus diterbitkan tanpa bergantung pada cache init-order yang sudah
-- dibersihkan begitu transaksi PENDING dibuat.
ALTER TABLE transactions ADD COLUMN quantity BIGINT NOT NULL DEFAULT 1;

ALTER TABLE transactions ADD CONSTRAINT ck_transactions_quantity_positive CHECK (quantity > 0);
