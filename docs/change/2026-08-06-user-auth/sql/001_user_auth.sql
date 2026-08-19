-- 账号与用户隔离
-- 初始管理员：admin / admin123（请登录后修改密码）

CREATE TABLE IF NOT EXISTS wb_user (
  id            bigint NOT NULL AUTO_INCREMENT COMMENT '主键',
  username      varchar(64) NOT NULL DEFAULT '' COMMENT '用户名',
  password_hash varchar(128) NOT NULL DEFAULT '' COMMENT '密码哈希',
  role          varchar(16) NOT NULL DEFAULT 'user' COMMENT '角色，枚举，admin-管理员，user-普通用户',
  status        tinyint NOT NULL DEFAULT 1 COMMENT '状态，枚举，1-启用，0-禁用',
  deleted_at    bigint NOT NULL DEFAULT 0 COMMENT '删除时间',
  created_at    timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  updated_at    timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (id),
  UNIQUE KEY uk_user_username (username)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户';

INSERT INTO wb_user (username, password_hash, role, status, deleted_at)
SELECT 'admin', '$2a$10$HUCTb5T3BJ3UIIUSEgi31esnL9Q.BoTDtFqjxkMdLTJim7yrIfIMC', 'admin', 1, 0
FROM DUAL
WHERE NOT EXISTS (SELECT 1 FROM wb_user WHERE username = 'admin' AND deleted_at = 0);

ALTER TABLE wb_memo
  ADD COLUMN user_id bigint NOT NULL DEFAULT 0 COMMENT '用户ID，关联wb_user.id' AFTER id,
  ADD KEY idx_memo_user_id (user_id, id);

ALTER TABLE wb_tag
  ADD COLUMN user_id bigint NOT NULL DEFAULT 0 COMMENT '用户ID，关联wb_user.id' AFTER id,
  DROP INDEX uk_tag_name,
  ADD UNIQUE KEY uk_tag_user_name (user_id, name),
  ADD KEY idx_tag_user_id (user_id, id);

ALTER TABLE wb_favorite
  ADD COLUMN user_id bigint NOT NULL DEFAULT 0 COMMENT '用户ID，关联wb_user.id' AFTER id,
  ADD KEY idx_fav_user_id (user_id, id);

ALTER TABLE wb_fav_category
  ADD COLUMN user_id bigint NOT NULL DEFAULT 0 COMMENT '用户ID，关联wb_user.id' AFTER id,
  ADD UNIQUE KEY uk_fav_cat_user_name (user_id, name),
  ADD KEY idx_fav_cat_user (user_id, sort, id);

ALTER TABLE wb_fav_tag
  ADD COLUMN user_id bigint NOT NULL DEFAULT 0 COMMENT '用户ID，关联wb_user.id' AFTER id,
  ADD UNIQUE KEY uk_fav_tag_user_name (user_id, name),
  ADD KEY idx_fav_tag_user (user_id, id);

ALTER TABLE wb_tool_usage
  ADD COLUMN user_id bigint NOT NULL DEFAULT 0 COMMENT '用户ID，关联wb_user.id' AFTER id,
  ADD KEY idx_tool_user_used (user_id, tool, used_at);

UPDATE wb_memo SET user_id = (SELECT id FROM wb_user WHERE username = 'admin' AND deleted_at = 0 LIMIT 1) WHERE user_id = 0;
UPDATE wb_tag SET user_id = (SELECT id FROM wb_user WHERE username = 'admin' AND deleted_at = 0 LIMIT 1) WHERE user_id = 0;
UPDATE wb_favorite SET user_id = (SELECT id FROM wb_user WHERE username = 'admin' AND deleted_at = 0 LIMIT 1) WHERE user_id = 0;
UPDATE wb_fav_category SET user_id = (SELECT id FROM wb_user WHERE username = 'admin' AND deleted_at = 0 LIMIT 1) WHERE user_id = 0;
UPDATE wb_fav_tag SET user_id = (SELECT id FROM wb_user WHERE username = 'admin' AND deleted_at = 0 LIMIT 1) WHERE user_id = 0;
UPDATE wb_tool_usage SET user_id = (SELECT id FROM wb_user WHERE username = 'admin' AND deleted_at = 0 LIMIT 1) WHERE user_id = 0;
