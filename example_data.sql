-- Example data for easier testing.
-- Recommended: run the API and use /register to create users so PIN hashes match bcrypt.
-- If you still want SQL inserts, you can paste bcrypt hashes from your DB after registering.

-- Example (after you have a bcrypt hash):
-- INSERT INTO users (id, first_name, last_name, phone_number, address, pin_hash, balance)
-- VALUES ('00000000-0000-0000-0000-000000000001', 'Guntur', 'Saputro', '0811255501', 'Jl. Kebon Sirih No. 1', '<bcrypt_hash_here>', 0);
