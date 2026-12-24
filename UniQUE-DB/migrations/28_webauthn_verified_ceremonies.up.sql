ALTER TABLE webauthn_credentials
    ADD COLUMN credential_data JSON NULL,
    ADD UNIQUE KEY uq_webauthn_credentials_credential_id (credential_id);

CREATE TABLE webauthn_ceremonies (
    id CHAR(26) NOT NULL PRIMARY KEY,
    user_id CHAR(26) NOT NULL,
    ceremony_type ENUM('registration', 'authentication') NOT NULL,
    session_data JSON NOT NULL,
    expires_at DATETIME(6) NOT NULL,
    consumed_at DATETIME(6) NULL,
    created_at DATETIME(6) NOT NULL,
    INDEX idx_webauthn_ceremonies_user_type (user_id, ceremony_type),
    INDEX idx_webauthn_ceremonies_expires_at (expires_at),
    CONSTRAINT fk_webauthn_ceremonies_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
) ENGINE=InnoDB;
