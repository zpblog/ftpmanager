-- FTP Manager 数据库初始化脚本
-- MySQL 5.7+ / 8.0+

CREATE DATABASE IF NOT EXISTS ftpmanager DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE ftpmanager;

-- 1. 服务器表（物理机，部署 agent）
CREATE TABLE servers (
    id                   BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    name                 VARCHAR(64) NOT NULL COMMENT '服务器名称，如 srv-web-01',
    host                 VARCHAR(255) NOT NULL COMMENT '主机 IP 或域名',
    api_key              VARCHAR(96) NOT NULL COMMENT '客户端认证 Key，唯一',
    last_heartbeat_at    DATETIME NULL COMMENT '客户端最后心跳时间',
    created_at           DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at           DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uk_api_key (api_key),
    UNIQUE KEY uk_name (name)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='服务器';

-- 2. 站点表（隶属于某台服务器）
CREATE TABLE sites (
    id          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    server_id   BIGINT UNSIGNED NOT NULL COMMENT '所属服务器',
    name        VARCHAR(128) NOT NULL COMMENT '站点显示名称',
    abbr        VARCHAR(32) NOT NULL COMMENT '站点缩写，用于生成 FTP 用户名，如 site_prod',
    ftp_base_dir VARCHAR(512) NOT NULL COMMENT 'FTP 根目录，如 /data/site_prod',
    created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uk_server_abbr (server_id, abbr),
    KEY idx_server_id (server_id),
    FOREIGN KEY (server_id) REFERENCES servers(id) ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='站点';

-- 3. 平台用户表（统一账户，可登录管理平台）
CREATE TABLE users (
    id               BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    username         VARCHAR(64) NOT NULL COMMENT '登录用户名',
    password_hash    VARCHAR(128) NOT NULL COMMENT 'bcrypt 哈希，用于 Web 登录',
    password_sync    BLOB NULL COMMENT 'AES 加密的密码，用于下发 agent 同步 FTP，仅服务端解密',
    role             ENUM('super_admin', 'admin', 'user') NOT NULL DEFAULT 'user',
    display_name     VARCHAR(64) NULL COMMENT '显示名称',
    created_at       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uk_username (username)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='平台用户';

-- 4. 用户-站点分配表（用户可访问的站点）
CREATE TABLE user_sites (
    id         BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    user_id    BIGINT UNSIGNED NOT NULL,
    site_id    BIGINT UNSIGNED NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY uk_user_site (user_id, site_id),
    KEY idx_site_id (site_id),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (site_id) REFERENCES sites(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户站点权限';

-- 5. 客户端心跳表（可选，用于记录心跳便于排查）
CREATE TABLE agent_heartbeats (
    id          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    server_id   BIGINT UNSIGNED NOT NULL,
    reported_at DATETIME NOT NULL COMMENT '客户端上报时间',
    sync_status VARCHAR(32) NULL COMMENT 'last sync: success|failed',
    sync_at     DATETIME NULL COMMENT '上次同步时间',
    created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    KEY idx_server_reported (server_id, reported_at),
    FOREIGN KEY (server_id) REFERENCES servers(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='客户端心跳';

-- 6. 操作日志表（审计用，可选）
CREATE TABLE audit_logs (
    id          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    user_id     BIGINT UNSIGNED NULL COMMENT '操作人',
    action      VARCHAR(64) NOT NULL COMMENT '操作类型：user_create, site_assign 等',
    target_type VARCHAR(32) NULL COMMENT '操作对象类型：user, site, server',
    target_id   BIGINT UNSIGNED NULL,
    detail      JSON NULL COMMENT '操作详情',
    ip          VARCHAR(64) NULL,
    created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    KEY idx_user_created (user_id, created_at),
    KEY idx_action_created (action, created_at),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='操作审计';

-- 7. 初始化超级管理员（仅用于手动部署，向导式部署由 setup 表单创建）
-- 若使用配置向导，请勿执行本段；手动部署时取消注释执行
-- INSERT INTO users (username, password_hash, role, display_name)
-- VALUES ('admin', '$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', 'super_admin', '超级管理员');
