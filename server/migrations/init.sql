-- Workbench 全量初始化（新库一次执行）
-- 规范：.cursor/rules/database.mdc（wb_ 前缀、deleted_at bigint、COMMENT/DEFAULT）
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

CREATE TABLE IF NOT EXISTS wb_memo_folder (
  id          bigint NOT NULL AUTO_INCREMENT COMMENT '主键',
  user_id     bigint NOT NULL DEFAULT 0 COMMENT '用户ID，关联wb_user.id',
  parent_id   bigint NOT NULL DEFAULT 0 COMMENT '父文件夹ID，0为根，关联wb_memo_folder.id',
  name        varchar(64) NOT NULL DEFAULT '' COMMENT '文件夹名称',
  sort        int NOT NULL DEFAULT 0 COMMENT '排序，越大越靠前',
  deleted_at  bigint NOT NULL DEFAULT 0 COMMENT '删除时间',
  created_at  timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  updated_at  timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (id),
  KEY idx_memo_folder_user_parent (user_id, parent_id, deleted_at),
  KEY idx_memo_folder_user_id (user_id, id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='备忘文件夹';

CREATE TABLE IF NOT EXISTS wb_memo (
  id          bigint NOT NULL AUTO_INCREMENT COMMENT '主键',
  user_id     bigint NOT NULL DEFAULT 0 COMMENT '用户ID，关联wb_user.id',
  folder_id   bigint NOT NULL DEFAULT 0 COMMENT '文件夹ID，0未分类，关联wb_memo_folder.id',
  title       varchar(128) NOT NULL DEFAULT '' COMMENT '备忘标题',
  body        mediumtext NOT NULL COMMENT '正文 Markdown',
  is_todo     tinyint NOT NULL DEFAULT 0 COMMENT '是否待办，枚举，1-是，0-否',
  is_done     tinyint NOT NULL DEFAULT 0 COMMENT '是否完成，枚举，1-是，0-否',
  is_pinned   tinyint NOT NULL DEFAULT 0 COMMENT '是否置顶，枚举，1-是，0-否',
  archived_at timestamp NULL DEFAULT NULL COMMENT '归档时间',
  deleted_at  bigint NOT NULL DEFAULT 0 COMMENT '删除时间',
  created_at  timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  updated_at  timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (id),
  KEY idx_memo_user_id (user_id, id),
  KEY idx_memo_user_folder (user_id, folder_id, id),
  FULLTEXT KEY ft_memo (title, body)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='备忘';

CREATE TABLE IF NOT EXISTS wb_tag (
  id          bigint NOT NULL AUTO_INCREMENT COMMENT '主键',
  user_id     bigint NOT NULL DEFAULT 0 COMMENT '用户ID，关联wb_user.id',
  name        varchar(64) NOT NULL DEFAULT '' COMMENT '标签名',
  deleted_at  bigint NOT NULL DEFAULT 0 COMMENT '删除时间',
  created_at  timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  updated_at  timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (id),
  UNIQUE KEY uk_tag_user_name (user_id, name),
  KEY idx_tag_user_id (user_id, id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='标签';

CREATE TABLE IF NOT EXISTS wb_memo_tag (
  memo_id bigint NOT NULL DEFAULT 0 COMMENT '备忘ID，关联wb_memo.id',
  tag_id  bigint NOT NULL DEFAULT 0 COMMENT '标签ID，关联wb_tag.id',
  PRIMARY KEY (memo_id, tag_id),
  KEY idx_memo_tag_tag (tag_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='备忘标签关联';

CREATE TABLE IF NOT EXISTS wb_fav_category (
  id          bigint NOT NULL AUTO_INCREMENT COMMENT '主键',
  user_id     bigint NOT NULL DEFAULT 0 COMMENT '用户ID，关联wb_user.id',
  name        varchar(64) NOT NULL DEFAULT '' COMMENT '分类名称',
  sort        int NOT NULL DEFAULT 0 COMMENT '排序，越大越靠前',
  deleted_at  bigint NOT NULL DEFAULT 0 COMMENT '删除时间',
  created_at  timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  updated_at  timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (id),
  UNIQUE KEY uk_fav_cat_user_name (user_id, name),
  KEY idx_fav_cat_user (user_id, sort, id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='收藏分类';

CREATE TABLE IF NOT EXISTS wb_fav_tag (
  id          bigint NOT NULL AUTO_INCREMENT COMMENT '主键',
  user_id     bigint NOT NULL DEFAULT 0 COMMENT '用户ID，关联wb_user.id',
  name        varchar(64) NOT NULL DEFAULT '' COMMENT '标签名称',
  deleted_at  bigint NOT NULL DEFAULT 0 COMMENT '删除时间',
  created_at  timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  updated_at  timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (id),
  UNIQUE KEY uk_fav_tag_user_name (user_id, name),
  KEY idx_fav_tag_user (user_id, id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='收藏标签';

CREATE TABLE IF NOT EXISTS wb_favorite (
  id          bigint NOT NULL AUTO_INCREMENT COMMENT '主键',
  user_id     bigint NOT NULL DEFAULT 0 COMMENT '用户ID，关联wb_user.id',
  source      varchar(32) NOT NULL DEFAULT 'unknown' COMMENT '来源，枚举，douyin-抖音，wechat-微信，xhs-小红书，web-网页，unknown-未知',
  category_id bigint NOT NULL DEFAULT 0 COMMENT '分类ID，关联wb_fav_category.id',
  url         varchar(2048) NOT NULL DEFAULT '' COMMENT '链接',
  title       varchar(255) NOT NULL DEFAULT '' COMMENT '标题',
  summary     varchar(1000) NOT NULL DEFAULT '' COMMENT '描述/摘要',
  cover_url   varchar(2048) NOT NULL DEFAULT '' COMMENT '封面URL',
  raw_text    mediumtext NULL COMMENT '原始粘贴文本',
  note        varchar(255) NOT NULL DEFAULT '' COMMENT '备注',
  is_starred  tinyint NOT NULL DEFAULT 0 COMMENT '是否星标，枚举，1-是，0-否',
  deleted_at  bigint NOT NULL DEFAULT 0 COMMENT '删除时间',
  created_at  timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  updated_at  timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (id),
  KEY idx_fav_user_id (user_id, id),
  KEY idx_fav_source_id (source, id),
  KEY idx_fav_id (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='链接收藏';

CREATE TABLE IF NOT EXISTS wb_favorite_tag (
  favorite_id bigint NOT NULL DEFAULT 0 COMMENT '收藏ID，关联wb_favorite.id',
  tag_id      bigint NOT NULL DEFAULT 0 COMMENT '标签ID，关联wb_fav_tag.id',
  PRIMARY KEY (favorite_id, tag_id),
  KEY idx_fav_tag_tag (tag_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='收藏标签关联';

CREATE TABLE IF NOT EXISTS wb_tool_usage (
  id          bigint NOT NULL AUTO_INCREMENT COMMENT '主键',
  user_id     bigint NOT NULL DEFAULT 0 COMMENT '用户ID，关联wb_user.id',
  tool        varchar(32) NOT NULL DEFAULT '' COMMENT '工具标识',
  used_at     timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '使用时间',
  PRIMARY KEY (id),
  KEY idx_tool_user_used (user_id, tool, used_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='工具使用记录';

CREATE TABLE IF NOT EXISTS wb_habit (
  id          bigint NOT NULL AUTO_INCREMENT COMMENT '主键',
  user_id     bigint NOT NULL DEFAULT 0 COMMENT '用户ID，关联wb_user.id',
  name        varchar(64) NOT NULL DEFAULT '' COMMENT '习惯名称',
  icon        varchar(32) NOT NULL DEFAULT '' COMMENT '图标标识',
  freq        varchar(16) NOT NULL DEFAULT 'daily' COMMENT '频次，枚举，daily-每天，weekly-按周几',
  weekdays    tinyint NOT NULL DEFAULT 127 COMMENT '周几位图，Mon=1<<0至Sun=1<<6，127为全周',
  target      int NOT NULL DEFAULT 1 COMMENT '当日目标次数',
  sort        int NOT NULL DEFAULT 0 COMMENT '排序，越大越靠前',
  enabled     tinyint NOT NULL DEFAULT 1 COMMENT '是否启用，枚举，1-是，0-否',
  note        varchar(255) NOT NULL DEFAULT '' COMMENT '备注',
  deleted_at  bigint NOT NULL DEFAULT 0 COMMENT '删除时间',
  created_at  timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  updated_at  timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (id),
  KEY idx_habit_user_sort (user_id, deleted_at, sort, id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='习惯';

CREATE TABLE IF NOT EXISTS wb_habit_log (
  id          bigint NOT NULL AUTO_INCREMENT COMMENT '主键',
  user_id     bigint NOT NULL DEFAULT 0 COMMENT '用户ID，关联wb_user.id',
  habit_id    bigint NOT NULL DEFAULT 0 COMMENT '习惯ID，关联wb_habit.id',
  day         date NOT NULL COMMENT '打卡日期',
  count       int NOT NULL DEFAULT 1 COMMENT '当日完成次数',
  deleted_at  bigint NOT NULL DEFAULT 0 COMMENT '删除时间',
  created_at  timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  updated_at  timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (id),
  UNIQUE KEY uk_habit_log_day (habit_id, day, deleted_at),
  KEY idx_habit_log_user_day (user_id, day, deleted_at),
  KEY idx_habit_log_habit (habit_id, deleted_at, day)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='习惯打卡';

CREATE TABLE IF NOT EXISTS wb_ledger_category (
  id          bigint NOT NULL AUTO_INCREMENT COMMENT '主键',
  user_id     bigint NOT NULL DEFAULT 0 COMMENT '用户ID，关联wb_user.id',
  kind        varchar(16) NOT NULL DEFAULT 'expense' COMMENT '类型，枚举，income-收入，expense-支出',
  name        varchar(64) NOT NULL DEFAULT '' COMMENT '分类名称',
  sort        int NOT NULL DEFAULT 0 COMMENT '排序，越大越靠前',
  deleted_at  bigint NOT NULL DEFAULT 0 COMMENT '删除时间',
  created_at  timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  updated_at  timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (id),
  KEY idx_ledger_cat_user (user_id, deleted_at, kind, sort, id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='记账分类';

CREATE TABLE IF NOT EXISTS wb_ledger_entry (
  id           bigint NOT NULL AUTO_INCREMENT COMMENT '主键',
  user_id      bigint NOT NULL DEFAULT 0 COMMENT '用户ID，关联wb_user.id',
  kind         varchar(16) NOT NULL DEFAULT 'expense' COMMENT '类型，枚举，income-收入，expense-支出',
  amount       bigint NOT NULL DEFAULT 0 COMMENT '金额，单位分',
  category_id  bigint NOT NULL DEFAULT 0 COMMENT '分类ID，关联wb_ledger_category.id',
  occurred_on  date NOT NULL COMMENT '发生日期',
  note         varchar(255) NOT NULL DEFAULT '' COMMENT '备注',
  deleted_at   bigint NOT NULL DEFAULT 0 COMMENT '删除时间',
  created_at   timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  updated_at   timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (id),
  KEY idx_ledger_entry_user_day (user_id, deleted_at, occurred_on, id),
  KEY idx_ledger_entry_cat (user_id, category_id, deleted_at),
  KEY idx_ledger_entry_user_id (user_id, id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='记账流水';

CREATE TABLE IF NOT EXISTS wb_anniversary (
  id           bigint NOT NULL AUTO_INCREMENT COMMENT '主键',
  user_id      bigint NOT NULL DEFAULT 0 COMMENT '用户ID，关联wb_user.id',
  title        varchar(128) NOT NULL DEFAULT '' COMMENT '标题',
  event_on     date NOT NULL COMMENT '基准日期',
  cycle        varchar(16) NOT NULL DEFAULT 'once' COMMENT '重复，枚举，once-一次性，yearly-每年',
  remind_days  int NOT NULL DEFAULT 7 COMMENT '提前提醒天数',
  note         varchar(255) NOT NULL DEFAULT '' COMMENT '备注',
  deleted_at   bigint NOT NULL DEFAULT 0 COMMENT '删除时间',
  created_at   timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  updated_at   timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (id),
  KEY idx_anniversary_user (user_id, deleted_at, id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='纪念日';

-- 默认收藏分类（归属初始管理员）
INSERT INTO wb_fav_category (user_id, name, sort)
SELECT u.id, v.name, v.sort
FROM wb_user u
JOIN (
  SELECT '学习' AS name, 10 AS sort UNION ALL
  SELECT '工作', 20 UNION ALL
  SELECT '生活', 30 UNION ALL
  SELECT '灵感', 40
) v
WHERE u.username = 'admin' AND u.deleted_at = 0
  AND NOT EXISTS (
    SELECT 1 FROM wb_fav_category c
    WHERE c.user_id = u.id AND c.name = v.name AND c.deleted_at = 0
  );
