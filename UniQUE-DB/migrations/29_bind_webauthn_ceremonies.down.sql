DELETE FROM webauthn_ceremonies;
ALTER TABLE webauthn_ceremonies DROP COLUMN binding_hash, MODIFY user_id CHAR(26) NOT NULL, MODIFY id CHAR(26) NOT NULL;
