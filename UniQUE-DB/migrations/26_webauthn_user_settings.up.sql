CREATE TABLE webauthn_user_settings (
    user_id CHAR(26) NOT NULL PRIMARY KEY,
    passkey_only BOOLEAN NOT NULL DEFAULT FALSE,
    created_at DATETIME(6) NOT NULL,
    updated_at DATETIME(6) NOT NULL,
    CONSTRAINT fk_webauthn_user_settings_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE
) ENGINE=InnoDB;
