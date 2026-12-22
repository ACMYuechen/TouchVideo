-- Initial goctl input. Maintain GORM options in the Go model for AutoMigrate.
CREATE TABLE users (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    email VARCHAR(254) CHARACTER SET ascii COLLATE ascii_bin NOT NULL
        COMMENT 'type:varchar(254) CHARACTER SET ascii COLLATE ascii_bin;not null;uniqueIndex:ux_users_email',
    email_verified_at DATETIME(3) NOT NULL COMMENT 'not null',
    password_hash VARCHAR(255) NULL COMMENT 'size:255',
    school_id VARCHAR(32) CHARACTER SET ascii COLLATE ascii_bin NULL,
    status VARCHAR(16) NOT NULL DEFAULT 'active' COMMENT 'size:16;not null;default:active',
    auth_version BIGINT UNSIGNED NOT NULL DEFAULT 1 COMMENT 'not null;default:1',
    created_at DATETIME(3) NULL,
    updated_at DATETIME(3) NULL,
    PRIMARY KEY (id),
    UNIQUE KEY ux_users_email (email)
) ENGINE=InnoDB;
