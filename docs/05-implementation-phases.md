# 实现阶段与任务拆解

按模块拆分，便于按阶段迭代开发。

---

## 阶段 1：基础框架（约 1–2 天）

### 1.1 项目初始化

- [ ] `go mod init`，引入 gin、mysql driver、viper、bcrypt
- [ ] 创建 `cmd/server/main.go`、`cmd/agent/main.go`
- [ ] 按 `docs/01-overview.md` 建立 `internal/` 目录
- [ ] 编写 `Makefile`

### 1.2 配置加载

- [ ] `internal/pkg/config`：读取 YAML
- [ ] server 配置结构体
- [ ] agent 配置结构体
- [ ] 配置路径：优先 `-config`，其次同目录 `config.yaml`

### 1.3 数据库连接

- [ ] 连接 MySQL
- [ ] `internal/server/model` 定义与 DB 对应的结构体

### 1.4 服务端骨架

- [ ] Gin 路由注册
- [ ] 健康检查 `GET /health`
- [ ] **启动模式判断**：无 config 或 DB 未初始化 → 进入 setup 模式

### 1.5 配置向导（Setup Wizard）

- [ ] `/setup` 页面：表单（数据库、端口、管理员账号等）
- [ ] `POST /api/setup`：校验、测试连接、建库建表、写 config、创建 admin
- [ ] 内嵌 `init.sql` 建表逻辑（embed，不含 INSERT admin）
- [ ] 初始化完成后，禁止再次访问 setup 完成流程
- [ ] 默认端口 8021，支持 `-port` 覆盖

详见 [06-zero-config-deployment.md](06-zero-config-deployment.md)。

---

## 阶段 2：认证与用户（约 1–2 天）

### 2.1 认证

- [ ] `POST /api/v1/auth/login`：校验用户名密码，返回 JWT
- [ ] `internal/pkg/jwt`：签发、校验 JWT
- [ ] 认证中间件：解析 Bearer Token，写入 context

### 2.2 用户 CRUD

- [ ] `GET /api/v1/users`：列表、分页、角色过滤
- [ ] `POST /api/v1/users`：创建（含密码 bcrypt）
- [ ] `PUT /api/v1/users/:id`：更新
- [ ] `DELETE /api/v1/users/:id`：删除
- [ ] `PUT /api/v1/users/:id/password`：修改密码

### 2.3 权限中间件

- [ ] 按 `users.role` 鉴权
- [ ] 超管、管理员可访问的接口区分

---

## 阶段 3：服务器与站点（约 1 天）

### 3.1 服务器

- [ ] `GET /api/v1/servers`：列表（含 last_heartbeat_at，来自 servers 表）
- [ ] `POST /api/v1/servers`：创建，生成随机 `api_key`
- [ ] `PUT /api/v1/servers/:id`：更新
- [ ] `DELETE /api/v1/servers/:id`：删除（需无站点）

### 3.2 站点

- [ ] `GET /api/v1/sites`：列表，支持 `server_id` 过滤
- [ ] `POST /api/v1/sites`：创建（仅超管）
- [ ] `PUT /api/v1/sites/:id`：更新
- [ ] `DELETE /api/v1/sites/:id`：删除

---

## 阶段 4：权限分配（约 0.5 天）

- [ ] `GET /api/v1/users/:id/sites`：获取用户已分配站点
- [ ] `POST /api/v1/users/:id/sites`：批量分配
- [ ] `DELETE /api/v1/users/:id/sites/:site_id`：移除

---

## 阶段 5：前端管理界面（约 2–3 天）

### 5.1 基础页面

- [ ] 登录页
- [ ] 仪表盘（统计、最近活动）
- [ ] 服务器列表、站点列表、用户列表

### 5.2 表单与操作

- [ ] 创建/编辑站点
- [ ] 创建/编辑用户
- [ ] 权限分配（选择用户→勾选站点→保存）

### 5.3 集成方式

- 方案 A：Go `html/template` + Alpine.js（无构建）
- 方案 B：独立 Vue/React 项目，`make build` 后嵌入 `web/`

---

## 阶段 6：Agent 与 pure-pw（约 2 天）

### 6.0 Agent 首次运行

- [ ] 启动时检测同目录 `config.yaml` 是否存在
- [ ] 不存在：内嵌模板生成 `config.yaml`，打印提示到 stdout，exit(0)
- [ ] 提示内容：说明需填写 server.url、api_key（server_id 可选）
- [ ] 存在则校验必填项（api_key 必填），无效则提示并 exit(1)

### 6.1 API Key 认证

- [ ] 中间件：校验 `X-API-Key`，解析 `server_id`
- [ ] `GET /api/v1/agent/config`：返回该服务器下站点及 FTP 用户
- [ ] 密码：使用 `encryption.key` 加密存储，下发时解密（仅 HTTPS）

### 6.2 Agent 主流程

- [ ] 定时请求 `/agent/config`
- [ ] 解析响应，生成 add/update/delete 操作列表
- [ ] 封装 `internal/agent/pureftpd`：调用 `pure-pw`

### 6.3 pure-pw 封装

- [ ] `UserAdd(ftpUser, homeDir, password)`
- [ ] `UserDel(ftpUser)`
- [ ] `Passwd(ftpUser, password)`
- [ ] `Mkdb()`

### 6.4 本地缓存

- [ ] SQLite 表 `ftp_users`
- [ ] 对比 API 与缓存，决定增删改
- [ ] 离线时使用缓存，不做修改

### 6.5 心跳

- [ ] `POST /api/v1/agent/heartbeat`
- [ ] 写入 `agent_heartbeats` 表，并 `UPDATE servers SET last_heartbeat_at = NOW()`
- [ ] 服务端展示「最后心跳时间」（来自 servers.last_heartbeat_at）

---

## 阶段 7：审计与优化（约 0.5–1 天）

- [ ] 关键操作写 `audit_logs`
- [ ] 错误处理、日志规范
- [ ] README、部署文档补充

---

## 依赖关系

```
阶段1 ──> 阶段2 ──> 阶段3 ──> 阶段4 ──> 阶段5
                    │
                    └──────────────> 阶段6 ──> 阶段7
```

建议顺序：1 → 2 → 3 → 4，然后 5 与 6 可并行，最后 7。
