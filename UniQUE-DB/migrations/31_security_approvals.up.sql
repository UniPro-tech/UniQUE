CREATE TABLE security_approvals (
    token_hash BINARY(32) PRIMARY KEY,
    session_id CHAR(26) NOT NULL,
    user_id CHAR(26) NOT NULL,
    purpose VARCHAR(80) NOT NULL,
    expires_at DATETIME(6) NOT NULL,
    FOREIGN KEY (session_id) REFERENCES sessions(id) ON DELETE CASCADE,
    INDEX (expires_at)
) ENGINE=InnoDB;

CREATE TABLE security_stepup_limits (
    user_id CHAR(26) PRIMARY KEY,
    failures INT NOT NULL,
    window_start DATETIME(6) NOT NULL,
    last_totp_step BIGINT NOT NULL DEFAULT 0,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB;
