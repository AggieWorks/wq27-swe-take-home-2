-- +goose Up
-- The submit form only collects a name. Keep known addresses unique.
ALTER TABLE business DROP CONSTRAINT business_address_key;
CREATE UNIQUE INDEX business_known_address ON business (address) WHERE address <> '';

-- +goose Down
-- Refuse rollback if multiple businesses still have an unknown address.
ALTER TABLE business ADD CONSTRAINT business_address_key UNIQUE (address);
DROP INDEX business_known_address;
