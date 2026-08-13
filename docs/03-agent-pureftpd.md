# Agent 与 PureFTPd 集成方案

## 一、pure-pw 命令速查

```bash
# 添加用户（-u 映射的系统用户，-d 虚拟根目录，-m 写入数据库）
pure-pw useradd <ftp_username> -u ftpuser -d <ftp_base_dir> -m

# 修改密码（通过 stdin 传入，实现时需验证本机 pure-pw 版本行为）
echo "password" | pure-pw passwd <ftp_username> -m
# 或使用 Go exec.Cmd 的 Stdin pipe 写入密码

# 删除用户
pure-pw userdel <ftp_username> -m

# 重建数据库（修改后必须执行）
pure-pw mkdb
```

PureFTPd 虚拟用户通常映射到系统用户 `ftp` 或 `ftpuser`，需提前在系统创建。

## 二、密码传递方案

平台用户统一密码，FTP 登录使用相同密码。pure-pw 需要明文密码来写入其数据库。

**方案**：服务端加密存储 + HTTPS 传输

1. 用户表增加字段 `password_encrypted`（AES-256-GCM），用配置中的 `ENCRYPTION_KEY` 加密存储
2. 创建/修改用户时：`password_hash`（bcrypt 用于 Web 登录）+ `password_encrypted`（用于下发 agent）
3. Agent 拉取配置时，API 返回 `password_encrypted`，agent 用本地配置的 `decryption_key` 解密（或服务端解密后通过 HTTPS 传输，依赖 TLS 保密）
4. 简化实现：**服务端解密后通过 HTTPS 下发**，agent 仅内存使用，调用 pure-pw 后丢弃，不落盘

**实现建议**：

- 配置项 `server.encryption_key`（32 字节 hex），仅服务端持有
- 表 `users` 增加 `password_sync` BLOB，存储 AES(password, key)
- API `/agent/config` 返回时解密填充 `password` 字段（仅 HTTPS，且 API Key 绑定 server）
- Agent 收到后逐个调用 `echo $password | pure-pw passwd $user -m` 或 `pure-pw useradd ...`（新建时）

## 三、Agent 同步逻辑

### 3.1 流程图

```
┌─────────────┐     ┌─────────────┐     ┌─────────────┐
│ 请求 API    │────>│ 对比本地缓存 │────>│ 生成待执行   │
│ GET /config │     │ (SQLite)    │     │ 操作列表     │
└─────────────┘     └─────────────┘     └──────┬──────┘
                                               │
       ┌──────────────────────────────────────┼──────────────────────────────────────┐
       │                                      │                                      │
       ▼                                      ▼                                      ▼
┌─────────────┐                        ┌─────────────┐                        ┌─────────────┐
│ useradd     │                        │ passwd      │                        │ userdel     │
│ 新用户      │                        │ 密码变更    │                        │ 已移除用户  │
└─────────────┘                        └─────────────┘                        └─────────────┘
       │                                      │                                      │
       └──────────────────────────────────────┼──────────────────────────────────────┘
                                              ▼
                                       ┌─────────────┐
                                       │ pure-pw mkdb│
                                       └─────────────┘
```

### 3.2 本地 SQLite 结构（agent 端）

```sql
CREATE TABLE ftp_users (
    ftp_username TEXT PRIMARY KEY,
    site_abbr     TEXT NOT NULL,
    ftp_home      TEXT NOT NULL,
    password_hash TEXT NOT NULL,  -- 用于检测是否需更新密码
    updated_at    TEXT NOT NULL
);
```

对比逻辑：

- API 返回用户列表
- 本地存在、API 无 → `userdel`
- 本地无、API 有 → `useradd`
- 本地有、API 有且 password_hash 不同 → `passwd`

### 3.3 与 pure-pw 的对应关系

| 平台       | FTP 用户名      | pure-pw 参数示例                    |
|------------|-----------------|-------------------------------------|
| 用户 lisi  | lisi_site_prod  | `-u ftpuser -d /data/site_prod`      |
| 站点 site_prod | 同上         | 根目录来自 sites.ftp_base_dir       |

系统用户（如 `ftp`）需事先创建，且对 `/data/site_prod` 等目录有读权限（或为目录属主）。**Agent 通常需 root 或可执行 pure-pw、写 pureftpd.pdb 的用户权限**。

## 四、Agent 配置项

```yaml
# agent.yaml
server:
  url: "https://ftpmanager.example.com"
  api_key: "sk_xxxxxxxx"

local:
  server_id: 1                    # 本机在平台中注册的 server_id
  server_name: "srv-web-01"        # 可选，用于日志
  pure_pw_path: "/usr/bin/pure-pw"
  pure_db_path: "/etc/pure-ftpd/pureftpd.pdb"  # 若需显式指定
  ftp_system_user: "ftpuser"
  ftp_system_group: "ftpuser"

sync:
  interval_seconds: 300
  retry_interval_seconds: 60
  cache_path: "/var/lib/ftpmanager-agent/cache.db"
```

## 五、目录与权限

- Agent 需有权限执行 `pure-pw`（通常 root 或同 pureftpd 组）
- `pure-pw mkdb` 生成的 `pureftpd.pdb` 需可被 PureFTPd 读取
- 各站点 `ftp_base_dir` 需存在，且 `ftpuser` 有访问权限

## 六、离线策略

1. 首次同步成功后将用户列表写入 SQLite
2. 若 API 不可达，跳过本次同步，不修改 pure-pw 数据库
3. 继续使用上次成功的配置，用户仍可登录
4. API 恢复后，下次同步自动追上

**不实现**：离线时根据 SQLite 主动修改 pure-pw（避免与 server 状态不一致）。
