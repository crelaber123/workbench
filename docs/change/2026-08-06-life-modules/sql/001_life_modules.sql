-- 生活模块：习惯 / 记账 / 纪念日
-- 规范：.cursor/rules/database.mdc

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
