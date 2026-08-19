-- 备忘嵌套文件夹
-- 执行前需用户确认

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

ALTER TABLE wb_memo
  ADD COLUMN folder_id bigint NOT NULL DEFAULT 0 COMMENT '文件夹ID，0未分类，关联wb_memo_folder.id' AFTER user_id,
  ADD KEY idx_memo_user_folder (user_id, folder_id, id);
