-- Workbench 初始化表结构
-- 规范：.cursor/rules/database.mdc（wb_ 前缀、deleted_at bigint、COMMENT/DEFAULT）

CREATE TABLE IF NOT EXISTS wb_memo (
  id          bigint NOT NULL AUTO_INCREMENT COMMENT '主键',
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
  FULLTEXT KEY ft_memo (title, body)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='备忘';

CREATE TABLE IF NOT EXISTS wb_tag (
  id          bigint NOT NULL AUTO_INCREMENT COMMENT '主键',
  name        varchar(64) NOT NULL DEFAULT '' COMMENT '标签名',
  deleted_at  bigint NOT NULL DEFAULT 0 COMMENT '删除时间',
  created_at  timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  updated_at  timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (id),
  UNIQUE KEY uk_tag_name (name)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='标签';

CREATE TABLE IF NOT EXISTS wb_memo_tag (
  memo_id bigint NOT NULL DEFAULT 0 COMMENT '备忘ID，关联wb_memo.id',
  tag_id  bigint NOT NULL DEFAULT 0 COMMENT '标签ID，关联wb_tag.id',
  PRIMARY KEY (memo_id, tag_id),
  KEY idx_memo_tag_tag (tag_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='备忘标签关联';

CREATE TABLE IF NOT EXISTS wb_favorite (
  id          bigint NOT NULL AUTO_INCREMENT COMMENT '主键',
  source      varchar(32) NOT NULL DEFAULT 'unknown' COMMENT '来源，枚举，douyin-抖音，wechat-微信，web-网页，unknown-未知',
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
  KEY idx_fav_source_id (source, id),
  KEY idx_fav_id (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='链接收藏';

CREATE TABLE IF NOT EXISTS wb_tool_usage (
  id          bigint NOT NULL AUTO_INCREMENT COMMENT '主键',
  tool        varchar(32) NOT NULL DEFAULT '' COMMENT '工具标识，枚举，json-JSON，timestamp-时间戳，base64-Base64，uuid-UUID',
  used_at     timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '使用时间',
  PRIMARY KEY (id),
  KEY idx_tool_used (tool, used_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='工具使用记录';
