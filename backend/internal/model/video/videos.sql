CREATE TABLE videos (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    upload_id BIGINT UNSIGNED NOT NULL,
    user_id BIGINT UNSIGNED NOT NULL,
    school_id VARCHAR(32) NOT NULL,
    description VARCHAR(100) NOT NULL,
    storage_key VARCHAR(64) NOT NULL,
    duration_ms BIGINT NOT NULL,
    status VARCHAR(24) NOT NULL,
    process_key VARCHAR(32) NOT NULL DEFAULT '',
    processing_error VARCHAR(48) NOT NULL DEFAULT '',
    created_at DATETIME(3) NULL,
    updated_at DATETIME(3) NULL,
    PRIMARY KEY (id),
    UNIQUE KEY ux_video_upload (upload_id),
    UNIQUE KEY ux_video_storage (storage_key),
    KEY ix_video_processing (status, updated_at)
) ENGINE=InnoDB;
