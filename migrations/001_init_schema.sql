-- AI CodeReview Pro 初始化数据库 Schema

SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

-- ----------------------------
-- 角色表
-- ----------------------------
CREATE TABLE IF NOT EXISTS `roles` (
  `id`               BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `name`             VARCHAR(64) NOT NULL COMMENT '角色名称',
  `description`      VARCHAR(255) DEFAULT '' COMMENT '角色描述',
  `menu_permissions` JSON DEFAULT NULL COMMENT '菜单权限列表 ["dashboard","projects",...]',
  `api_permissions`  JSON DEFAULT NULL COMMENT 'API权限列表 [{"path":"/api/v1/users","method":"GET"},...]',
  `created_at`       DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at`       DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `deleted_at`       DATETIME(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_name` (`name`),
  KEY `idx_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='角色表';

-- ----------------------------
-- 用户表
-- ----------------------------
CREATE TABLE IF NOT EXISTS `users` (
  `id`            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `username`      VARCHAR(64) NOT NULL COMMENT '用户名',
  `email`         VARCHAR(128) NOT NULL COMMENT '邮箱',
  `password_hash` VARCHAR(255) NOT NULL COMMENT 'bcrypt 密码哈希',
  `role_id`       BIGINT UNSIGNED DEFAULT NULL COMMENT '角色ID',
  `is_active`     TINYINT(1) NOT NULL DEFAULT 1 COMMENT '是否启用',
  `last_login_at` DATETIME(3) DEFAULT NULL COMMENT '最后登录时间',
  `created_at`    DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at`    DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `deleted_at`    DATETIME(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_username` (`username`),
  UNIQUE KEY `uk_email` (`email`),
  KEY `idx_role_id` (`role_id`),
  KEY `idx_deleted_at` (`deleted_at`),
  CONSTRAINT `fk_users_role` FOREIGN KEY (`role_id`) REFERENCES `roles` (`id`) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户表';

-- ----------------------------
-- AI 配置表
-- ----------------------------
CREATE TABLE IF NOT EXISTS `ai_configs` (
  `id`          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `name`        VARCHAR(128) NOT NULL COMMENT '配置名称',
  `provider`    VARCHAR(64) NOT NULL COMMENT 'deepseek|openai|openrouter|zhipuai|ollama|vllm|bailian',
  `model`       VARCHAR(128) NOT NULL COMMENT '模型名称',
  `api_key`     VARCHAR(512) DEFAULT '' COMMENT 'API密钥（加密存储）',
  `base_url`    VARCHAR(512) DEFAULT '' COMMENT '自定义API地址',
  `temperature` DECIMAL(3,2) DEFAULT 0.70 COMMENT '温度参数',
  `max_tokens`  INT DEFAULT 4096 COMMENT '最大Token数',
  `is_default`  TINYINT(1) NOT NULL DEFAULT 0 COMMENT '是否默认配置',
  `created_at`  DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at`  DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `deleted_at`  DATETIME(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_provider` (`provider`),
  KEY `idx_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='AI模型配置表';

-- ----------------------------
-- 项目模板表
-- ----------------------------
CREATE TABLE IF NOT EXISTS `project_templates` (
  `id`               BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `name`             VARCHAR(128) NOT NULL COMMENT '模板名称',
  `description`      VARCHAR(512) DEFAULT '' COMMENT '模板描述',
  `file_extensions`  JSON DEFAULT NULL COMMENT '关注的文件扩展名列表 [".go",".java",...]',
  `base_prompt`      TEXT COMMENT '基础审查提示词',
  `review_style`     VARCHAR(32) DEFAULT 'professional' COMMENT '审查风格: professional|sarcastic|gentleman|humorous|custom',
  `created_at`       DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at`       DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `deleted_at`       DATETIME(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='项目模板表';

-- ----------------------------
-- 审查规则表（绑定到模板）
-- ----------------------------
CREATE TABLE IF NOT EXISTS `review_rules` (
  `id`             BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `template_id`    BIGINT UNSIGNED NOT NULL COMMENT '所属模板ID',
  `name`           VARCHAR(128) NOT NULL COMMENT '规则名称',
  `path_pattern`   VARCHAR(512) DEFAULT '' COMMENT '文件路径匹配模式（glob）',
  `file_extension` VARCHAR(64) DEFAULT '' COMMENT '文件扩展名匹配（如 .go）',
  `inject_prompt`  TEXT COMMENT '命中时追加的提示词',
  `priority`       INT NOT NULL DEFAULT 0 COMMENT '优先级（数字越大越优先）',
  `created_at`     DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at`     DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `deleted_at`     DATETIME(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_template_id` (`template_id`),
  KEY `idx_deleted_at` (`deleted_at`),
  CONSTRAINT `fk_review_rules_template` FOREIGN KEY (`template_id`) REFERENCES `project_templates` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='审查规则表';

-- ----------------------------
-- 项目表
-- ----------------------------
CREATE TABLE IF NOT EXISTS `projects` (
  `id`             BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `name`           VARCHAR(128) NOT NULL COMMENT '项目名称',
  `platform`       VARCHAR(32) NOT NULL COMMENT 'gitlab|github|gitee|gitea',
  `clone_url`      VARCHAR(512) NOT NULL COMMENT '仓库地址',
  `namespace`      VARCHAR(256) DEFAULT '' COMMENT '命名空间/owner',
  `repo_name`      VARCHAR(256) DEFAULT '' COMMENT '仓库名',
  `token`          VARCHAR(512) DEFAULT '' COMMENT 'Git平台访问Token（加密存储）',
  `webhook_secret` VARCHAR(256) DEFAULT '' COMMENT 'Webhook签名密钥',
  `template_id`    BIGINT UNSIGNED DEFAULT NULL COMMENT '关联模板ID',
  `ai_config_id`   BIGINT UNSIGNED DEFAULT NULL COMMENT '关联AI配置ID',
  `custom_prompt`  TEXT COMMENT '项目级自定义提示词（覆盖模板）',
  `enabled`        TINYINT(1) NOT NULL DEFAULT 1 COMMENT '是否启用',
  `created_at`     DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at`     DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `deleted_at`     DATETIME(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_platform` (`platform`),
  KEY `idx_template_id` (`template_id`),
  KEY `idx_ai_config_id` (`ai_config_id`),
  KEY `idx_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='项目表';

-- ----------------------------
-- IM 通知配置表
-- ----------------------------
CREATE TABLE IF NOT EXISTS `im_configs` (
  `id`              BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `project_id`      BIGINT UNSIGNED NOT NULL COMMENT '所属项目ID',
  `type`            VARCHAR(32) NOT NULL COMMENT 'dingtalk|wecom|feishu',
  `webhook_url`     VARCHAR(512) NOT NULL COMMENT 'Webhook地址',
  `secret`          VARCHAR(256) DEFAULT '' COMMENT '签名密钥',
  `score_threshold` INT DEFAULT 60 COMMENT '低于此分数触发通知',
  `at_submitter`    TINYINT(1) NOT NULL DEFAULT 0 COMMENT '是否@提交者',
  `enabled`         TINYINT(1) NOT NULL DEFAULT 1 COMMENT '是否启用',
  `created_at`      DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at`      DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `deleted_at`      DATETIME(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_project_id` (`project_id`),
  KEY `idx_deleted_at` (`deleted_at`),
  CONSTRAINT `fk_im_configs_project` FOREIGN KEY (`project_id`) REFERENCES `projects` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='IM通知配置表';

-- ----------------------------
-- 审查记录表
-- ----------------------------
CREATE TABLE IF NOT EXISTS `review_records` (
  `id`            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `project_id`    BIGINT UNSIGNED NOT NULL COMMENT '项目ID',
  `event_type`    VARCHAR(32) NOT NULL COMMENT 'push|merge_request',
  `commit_sha`    VARCHAR(64) DEFAULT '' COMMENT 'Commit SHA',
  `mr_id`         VARCHAR(64) DEFAULT '' COMMENT 'MR/PR 编号',
  `branch`        VARCHAR(256) DEFAULT '' COMMENT '分支名',
  `author`        VARCHAR(128) DEFAULT '' COMMENT '提交者',
  `author_email`  VARCHAR(256) DEFAULT '' COMMENT '提交者邮箱',
  `score`         INT DEFAULT 0 COMMENT '审查评分 0-100',
  `summary`       TEXT COMMENT '审查摘要',
  `status`        VARCHAR(32) NOT NULL DEFAULT 'pending' COMMENT 'pending|processing|completed|failed',
  `review_type`   VARCHAR(32) NOT NULL DEFAULT 'normal' COMMENT 'normal|deep',
  `ai_provider`   VARCHAR(64) DEFAULT '' COMMENT '使用的AI提供商',
  `ai_model`      VARCHAR(128) DEFAULT '' COMMENT '使用的AI模型',
  `tokens_used`   INT DEFAULT 0 COMMENT '消耗Token数',
  `duration_ms`   INT DEFAULT 0 COMMENT '审查耗时(毫秒)',
  `error_msg`     TEXT COMMENT '失败原因',
  `created_at`    DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at`    DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `deleted_at`    DATETIME(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_project_id` (`project_id`),
  KEY `idx_event_type` (`event_type`),
  KEY `idx_author` (`author`),
  KEY `idx_status` (`status`),
  KEY `idx_created_at` (`created_at`),
  KEY `idx_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='审查记录表';

-- ----------------------------
-- 审查评论表（详细问题列表）
-- ----------------------------
CREATE TABLE IF NOT EXISTS `review_comments` (
  `id`          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `record_id`   BIGINT UNSIGNED NOT NULL COMMENT '审查记录ID',
  `file_path`   VARCHAR(512) DEFAULT '' COMMENT '文件路径',
  `line_number` INT DEFAULT 0 COMMENT '行号（0表示文件级）',
  `content`     TEXT NOT NULL COMMENT '审查意见内容',
  `severity`    VARCHAR(32) DEFAULT 'info' COMMENT 'critical|major|minor|info',
  `category`    VARCHAR(64) DEFAULT '' COMMENT '问题分类：security|performance|style|logic|...',
  `created_at`  DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  KEY `idx_record_id` (`record_id`),
  KEY `idx_severity` (`severity`),
  CONSTRAINT `fk_review_comments_record` FOREIGN KEY (`record_id`) REFERENCES `review_records` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='审查评论详情表';

-- ----------------------------
-- 系统日志表
-- ----------------------------
CREATE TABLE IF NOT EXISTS `logs` (
  `id`         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `level`      VARCHAR(16) NOT NULL COMMENT 'debug|info|warn|error',
  `module`     VARCHAR(64) DEFAULT 'app' COMMENT '模块名',
  `message`    TEXT NOT NULL COMMENT '日志内容',
  `context`    JSON DEFAULT NULL COMMENT '上下文字段',
  `created_at` DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  KEY `idx_level` (`level`),
  KEY `idx_module` (`module`),
  KEY `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='系统日志表';

-- ----------------------------
-- 报告配置表
-- ----------------------------
CREATE TABLE IF NOT EXISTS `report_configs` (
  `id`          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `project_id`  BIGINT UNSIGNED DEFAULT NULL COMMENT '项目ID，NULL表示全局报告',
  `name`        VARCHAR(128) NOT NULL COMMENT '报告名称',
  `report_type` VARCHAR(32) NOT NULL DEFAULT 'daily' COMMENT 'daily|weekly|monthly|custom',
  `cron_expr`   VARCHAR(128) NOT NULL COMMENT 'Cron 表达式',
  `recipients`  JSON DEFAULT NULL COMMENT 'IM配置ID列表或邮件地址',
  `is_active`   TINYINT(1) NOT NULL DEFAULT 1 COMMENT '是否启用',
  `last_run_at` DATETIME(3) DEFAULT NULL COMMENT '上次执行时间',
  `created_at`  DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at`  DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `deleted_at`  DATETIME(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_project_id` (`project_id`),
  KEY `idx_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='报告配置表';

-- ----------------------------
-- 项目哨兵表
-- ----------------------------
CREATE TABLE IF NOT EXISTS `sentinels` (
  `id`              BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `project_id`      BIGINT UNSIGNED NOT NULL COMMENT '项目ID',
  `name`            VARCHAR(128) NOT NULL COMMENT '哨兵名称',
  `description`     VARCHAR(512) DEFAULT '' COMMENT '描述',
  `metric`          VARCHAR(64) NOT NULL COMMENT '监控指标: avg_score|commit_count|failed_rate|...',
  `operator`        VARCHAR(16) NOT NULL COMMENT '比较算符: lt|gt|lte|gte|eq',
  `threshold`       DECIMAL(10,2) NOT NULL COMMENT '阈值',
  `time_window`     INT NOT NULL DEFAULT 24 COMMENT '时间窗口（小时）',
  `frequency_cron`  VARCHAR(128) NOT NULL COMMENT '检查频率 Cron 表达式',
  `im_config_ids`   JSON DEFAULT NULL COMMENT '告警通知的IM配置ID列表',
  `is_active`       TINYINT(1) NOT NULL DEFAULT 1 COMMENT '是否启用',
  `last_triggered`  DATETIME(3) DEFAULT NULL COMMENT '上次触发告警时间',
  `last_checked`    DATETIME(3) DEFAULT NULL COMMENT '上次检查时间',
  `created_at`      DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at`      DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `deleted_at`      DATETIME(3) DEFAULT NULL,
  PRIMARY KEY (`id`),
  KEY `idx_project_id` (`project_id`),
  KEY `idx_is_active` (`is_active`),
  KEY `idx_deleted_at` (`deleted_at`),
  CONSTRAINT `fk_sentinels_project` FOREIGN KEY (`project_id`) REFERENCES `projects` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='项目哨兵表';

SET FOREIGN_KEY_CHECKS = 1;
