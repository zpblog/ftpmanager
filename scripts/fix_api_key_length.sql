-- 修复 api_key 列长度不足（67 字符超过原 VARCHAR(64)）
-- 已有数据库请执行此脚本

USE ftpmanager;

ALTER TABLE servers MODIFY COLUMN api_key VARCHAR(96) NOT NULL COMMENT '客户端认证 Key，唯一';
