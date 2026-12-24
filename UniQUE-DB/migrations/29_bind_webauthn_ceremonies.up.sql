-- Pending ceremonies are transient and predate browser/session binding.
DELETE FROM webauthn_ceremonies;
ALTER TABLE webauthn_ceremonies MODIFY id VARCHAR(43) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
    MODIFY user_id CHAR(26) NULL, ADD COLUMN binding_hash BINARY(32) NOT NULL;
