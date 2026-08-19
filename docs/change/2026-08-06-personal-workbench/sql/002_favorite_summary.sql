-- 收藏增加描述字段，加长标题
ALTER TABLE wb_favorite
  ADD COLUMN summary varchar(1000) NOT NULL DEFAULT '' COMMENT '描述/摘要' AFTER title,
  MODIFY COLUMN title varchar(255) NOT NULL DEFAULT '' COMMENT '标题';
