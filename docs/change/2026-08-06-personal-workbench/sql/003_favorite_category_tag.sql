-- 收藏分类、标签，及收藏关联
ALTER TABLE wb_favorite
  ADD COLUMN category_id bigint NOT NULL DEFAULT 0 COMMENT '分类ID，关联wb_fav_category.id' AFTER source;

CREATE TABLE IF NOT EXISTS wb_fav_category (
  id          bigint NOT NULL AUTO_INCREMENT COMMENT '主键',
  name        varchar(64) NOT NULL DEFAULT '' COMMENT '分类名称',
  sort        int NOT NULL DEFAULT 0 COMMENT '排序，越大越靠前',
  deleted_at  bigint NOT NULL DEFAULT 0 COMMENT '删除时间',
  created_at  timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  updated_at  timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (id),
  KEY idx_fav_cat_sort (sort, id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='收藏分类';

CREATE TABLE IF NOT EXISTS wb_fav_tag (
  id          bigint NOT NULL AUTO_INCREMENT COMMENT '主键',
  name        varchar(64) NOT NULL DEFAULT '' COMMENT '标签名称',
  deleted_at  bigint NOT NULL DEFAULT 0 COMMENT '删除时间',
  created_at  timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  updated_at  timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
  PRIMARY KEY (id),
  KEY idx_fav_tag_name (name)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='收藏标签';

CREATE TABLE IF NOT EXISTS wb_favorite_tag (
  favorite_id bigint NOT NULL DEFAULT 0 COMMENT '收藏ID，关联wb_favorite.id',
  tag_id      bigint NOT NULL DEFAULT 0 COMMENT '标签ID，关联wb_fav_tag.id',
  PRIMARY KEY (favorite_id, tag_id),
  KEY idx_fav_tag_tag (tag_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='收藏标签关联';

INSERT INTO wb_fav_category (name, sort) VALUES
  ('学习', 10),
  ('工作', 20),
  ('生活', 30),
  ('灵感', 40);
