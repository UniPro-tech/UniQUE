DROP TABLE webauthn_ceremonies;
ALTER TABLE webauthn_credentials
    DROP INDEX uq_webauthn_credentials_credential_id,
    DROP COLUMN credential_data;
