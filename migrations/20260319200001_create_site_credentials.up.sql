CREATE TABLE IF NOT EXISTS site_credentials (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    user_id BIGINT UNSIGNED NOT NULL,
    site_name VARCHAR(100) NOT NULL,
    domain_pattern VARCHAR(255) NOT NULL,
    credential_type VARCHAR(20) NOT NULL,
    encrypted_value TEXT NOT NULL,
    header_name VARCHAR(100) DEFAULT '',
    expires_at TIMESTAMP NULL,
    last_tested_at TIMESTAMP NULL,
    test_status VARCHAR(20) DEFAULT 'pending',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uk_user_domain (user_id, domain_pattern),
    KEY idx_user_id (user_id),
    KEY idx_credential_type (credential_type)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
