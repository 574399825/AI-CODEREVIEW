-- 初始化种子数据

SET NAMES utf8mb4;

-- 插入默认角色
INSERT INTO `roles` (`name`, `description`, `menu_permissions`, `api_permissions`) VALUES
('admin', '超级管理员', '["dashboard","projects","templates","reviews","reports","sentinels","users","roles","logs","config"]',
 '[{"path":"/api/v1/*","method":"*"}]'),
('developer', '开发者', '["dashboard","projects","reviews","reports"]',
 '[{"path":"/api/v1/dashboard/*","method":"GET"},{"path":"/api/v1/projects","method":"GET"},{"path":"/api/v1/reviews","method":"GET"},{"path":"/api/v1/reviews/*","method":"GET"}]'),
('viewer', '观察者', '["dashboard","reviews"]',
 '[{"path":"/api/v1/dashboard/*","method":"GET"},{"path":"/api/v1/reviews","method":"GET"}]')
ON DUPLICATE KEY UPDATE `name`=`name`;

-- 插入默认管理员账号（密码: Admin@123456）
-- 密码哈希使用 bcrypt cost=10
INSERT INTO `users` (`username`, `email`, `password_hash`, `role_id`, `is_active`)
SELECT 'admin', 'admin@example.com',
       '$2a$10$cKmggyAAG.VrQfNO1D5f1eJD7Ak1r9PLkvSVH0lW.RX8VFHoHdJ6m',
       r.id, 1
FROM `roles` r WHERE r.name = 'admin'
ON DUPLICATE KEY UPDATE `username`=`username`;

-- 插入默认 AI 配置（DeepSeek）
INSERT INTO `ai_configs` (`name`, `provider`, `model`, `api_key`, `base_url`, `temperature`, `max_tokens`, `is_default`)
VALUES ('DeepSeek Chat', 'deepseek', 'deepseek-chat', '', 'https://api.deepseek.com', 0.70, 4096, 1)
ON DUPLICATE KEY UPDATE `name`=`name`;

-- 插入默认项目模板
INSERT INTO `project_templates` (`name`, `description`, `file_extensions`, `base_prompt`, `review_style`)
VALUES (
  '通用代码审查模板',
  '适用于大多数项目的通用代码审查配置',
  '[".go",".java",".py",".ts",".tsx",".js",".jsx",".cs",".cpp",".c",".rb",".php",".rs",".kt",".swift"]',
  '你是一名资深的代码审查专家。请对以下代码变更进行专业的代码审查，重点关注：\n1. 代码质量和可维护性\n2. 潜在的安全漏洞\n3. 性能问题\n4. 最佳实践遵循情况\n5. 错误处理\n\n请给出具体的改进建议，并对代码质量进行 0-100 分的综合评分。\n\n返回格式（JSON）：\n{\n  "score": <评分>,\n  "summary": "<简短总结>",\n  "issues": [\n    {"severity": "critical|major|minor|info", "category": "<分类>", "file": "<文件>", "line": <行号>, "description": "<描述>", "suggestion": "<建议>"}\n  ]\n}',
  'professional'
)
ON DUPLICATE KEY UPDATE `name`=`name`;
