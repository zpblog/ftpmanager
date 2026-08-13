# API 设计

## 基础约定

- **Base URL**: `http(s)://host:port/api/v1`
- **Content-Type**: `application/json`
- **认证**: 管理接口需 `Authorization: Bearer <JWT>`
- **客户端认证**: `X-API-Key: <server_api_key>`

## 通用响应格式

```json
{
  "code": 0,
  "msg": "success",
  "data": { ... }
}
```

错误响应：

```json
{
  "code": 400,
  "msg": "错误描述",
  "data": null
}
```

---

## 一、认证接口

### POST /api/v1/auth/login

登录获取 JWT。

**请求**

```json
{
  "username": "admin",
  "password": "admin123"
}
```

**响应**

```json
{
  "code": 0,
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIs...",
    "expires_at": "2025-03-09T12:00:00Z",
    "user": {
      "id": 1,
      "username": "admin",
      "role": "super_admin",
      "display_name": "超级管理员"
    }
  }
}
```

---

## 二、服务器接口

### GET /api/v1/servers

列表（需认证）。

**响应**

```json
{
  "code": 0,
  "data": {
    "list": [
      {
        "id": 1,
        "name": "srv-web-01",
        "host": "192.168.1.101",
        "api_key": "sk_xxx",
        "last_heartbeat_at": "2025-03-08T14:30:00Z",
        "created_at": "2025-03-01T00:00:00Z"
      }
    ],
    "total": 1
  }
}
```

### POST /api/v1/servers

创建服务器（超管）。

**请求**

```json
{
  "name": "srv-web-01",
  "host": "192.168.1.101"
}
```

**响应**：返回完整 server 对象，含新生成的 `api_key`。

### PUT /api/v1/servers/:id

更新服务器（超管）。

### DELETE /api/v1/servers/:id

删除服务器（超管，需无站点）。

---

## 三、站点接口

### GET /api/v1/sites

列表，支持 `?server_id=1` 过滤。

### POST /api/v1/sites

创建站点（超管）。

**请求**

```json
{
  "server_id": 1,
  "name": "生产环境主站",
  "abbr": "site_prod",
  "ftp_base_dir": "/data/site_prod"
}
```

### PUT /api/v1/sites/:id

更新站点（超管）。

### DELETE /api/v1/sites/:id

删除站点（超管）。

---

## 四、用户接口

### GET /api/v1/users

列表，支持 `?role=admin` 过滤。

### POST /api/v1/users

创建用户（超管/管理员）。

**请求**

```json
{
  "username": "lisi",
  "password": "xxx",
  "role": "user",
  "display_name": "李四"
}
```

### PUT /api/v1/users/:id

更新用户。

### DELETE /api/v1/users/:id

删除用户。

### PUT /api/v1/users/:id/password

修改密码（本人或管理员）。

---

## 五、权限分配接口

### GET /api/v1/users/:id/sites

获取用户已分配的站点列表。

**响应**

```json
{
  "code": 0,
  "data": {
    "list": [
      {
        "site_id": 1,
        "site_name": "生产环境主站",
        "site_abbr": "site_prod",
        "ftp_username": "lisi_site_prod"
      }
    ]
  }
}
```

### POST /api/v1/users/:id/sites

批量为用户分配站点。

**请求**

```json
{
  "site_ids": [1, 2, 3]
}
```

### DELETE /api/v1/users/:id/sites/:site_id

移除用户对某站点的访问权限。

---

## 六、客户端专用接口（X-API-Key 认证）

### GET /api/v1/agent/config

agent 拉取本机需同步的 FTP 用户配置。

**认证**: `X-API-Key: <server_api_key>`

**响应**

```json
{
  "code": 0,
  "data": {
    "server_id": 1,
    "sites": [
      {
        "site_id": 1,
        "abbr": "site_prod",
        "ftp_base_dir": "/data/site_prod",
        "users": [
          {
            "ftp_username": "lisi_site_prod",
            "password": "明文密码（服务端从 password_sync 解密）",
            "uid": "ftp",
            "gid": "ftp"
          }
        ]
      }
    ]
  }
}
```

说明：`password` 为明文，由服务端用 encryption_key 解密 `password_sync` 后填充。传输依赖 HTTPS 保密；内网 HTTP 时需在文档中提示风险。

### POST /api/v1/agent/heartbeat

agent 上报心跳。

**请求**

```json
{
  "sync_status": "success",
  "sync_at": "2025-03-08T14:30:00Z",
  "synced_users": 15
}
```

**响应**

```json
{
  "code": 0,
  "data": {
    "next_sync_interval": 300
  }
}
```
