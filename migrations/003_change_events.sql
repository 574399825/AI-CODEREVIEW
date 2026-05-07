-- 变更事件表：webhook 触发时只记录，不自动审查
CREATE TABLE IF NOT EXISTS `change_events` (
    `id`           BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    `project_id`   BIGINT UNSIGNED NOT NULL,
    `platform`     VARCHAR(20)  NOT NULL COMMENT 'gitlab|github|gitee|gitea',
    `event_type`   VARCHAR(30)  NOT NULL COMMENT 'push|merge_request',
    `commit_sha`   VARCHAR(64)  NOT NULL,
    `branch`       VARCHAR(255) NOT NULL DEFAULT '',
    `mr_id`        VARCHAR(64)  NOT NULL DEFAULT '',
    `mr_title`     VARCHAR(512) NOT NULL DEFAULT '',
    `author`       VARCHAR(128) NOT NULL DEFAULT '',
    `author_email` VARCHAR(256) NOT NULL DEFAULT '',
    `status`       VARCHAR(20)  NOT NULL DEFAULT 'pending' COMMENT 'pending|reviewed|ignored',
    `raw_payload`  TEXT COMMENT '原始 webhook body（可选存储）',
    `created_at`   DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    `updated_at`   DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (`id`),
    KEY `idx_project_status` (`project_id`, `status`),
    KEY `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
