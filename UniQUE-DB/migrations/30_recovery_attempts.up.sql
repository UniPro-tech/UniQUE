CREATE TABLE recovery_attempts (
    user_id CHAR(26) PRIMARY KEY,
    failures INT UNSIGNED NOT NULL,
    window_start DATETIME(6) NOT NULL,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB;
