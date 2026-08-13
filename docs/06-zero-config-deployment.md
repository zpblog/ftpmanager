# 零配置 / 向导式部署方案

## 一、设计原则

- **服务端**：双击/单命令启动 → 浏览器配置 → 自动完成初始化，无需手动导库、改配置
- **客户端**：首次运行生成配置 → 提示修改 → 再次运行即可，配置与二进制同目录
- **单文件**：服务端和客户端均为单一可执行文件，无额外依赖

---

## 二、服务端部署流程

### 2.1 启动逻辑

```
启动程序
    │
    ├─ 同目录存在 config.yaml 且有效？
    │       │
    │       ├─ 是 → 连接数据库成功？
    │       │         ├─ 是 → 进入正常模式，提供 Web 管理界面
    │       │         └─ 否 → 进入「配置修复」模式（仅 /setup 可访问）
    │       │
    │       └─ 否 → 进入「首次安装」模式
    │
    └─ 默认监听 :8021（可通过 -port 覆盖）
```

### 2.2 首次安装模式

1. **触发条件**：同目录下不存在 `config.yaml`，或存在但 `database` 尚未初始化
2. **行为**：
   - 启动 HTTP 服务，监听默认端口（如 8021）
   - 根路径 `/` 及所有未配置路由重定向到 `/setup`
   - 仅 `/setup` 和 `/api/setup` 可访问
3. **配置页 `/setup` 包含**：

   | 字段 | 说明 | 示例 |
   |------|------|------|
   | 数据库地址 | MySQL host:port | 127.0.0.1:3306 |
   | 数据库用户名 | | root |
   | 数据库密码 | | ****** |
   | 数据库名 | 可自动创建 | ftpmanager |
   | 监听端口 | HTTP 端口 | 8021 |
   | JWT 密钥 | 至少 32 字符，可自动生成 | （自动生成） |
   | 加密密钥 | 32 字节 hex，可自动生成 | （自动生成） |
   | 超级管理员账号 | 首次登录账号 | admin |
   | 超级管理员密码 | | ****** |

4. **提交后动作**：
   - 校验表单
   - 测试数据库连接
   - 若数据库不存在则创建
   - 执行建表 SQL（内嵌 `scripts/init.sql` 或嵌入迁移逻辑）
   - 创建超级管理员（使用表单中的账号密码）
   - 将配置写入 `config.yaml`（与二进制同目录）
   - 自动生成 JWT 密钥、加密密钥（若用户未填写）
   - 重定向到 `/login` 或直接登录跳转至仪表盘

### 2.3  config.yaml 路径规则

```
当前工作目录（或可执行文件所在目录）/config.yaml
```

- 优先：`-config /path/to/config.yaml` 指定
- 其次：工作目录下的 `config.yaml`
- 建议：将二进制和 config 放在同一目录，如 `/opt/ftpmanager/`

### 2.4 安全约束

- 一旦数据库已初始化且存在 `users` 表且有超级管理员，**禁止再次访问 /setup 完成初始化**（防止覆盖）
- 可保留「配置检查」入口：在已初始化状态下，/setup 仅做连接测试，不执行建表

---

## 三、客户端（Agent）部署流程

### 3.1 首次运行逻辑

```
启动程序
    │
    ├─ 同目录存在 config.yaml？
    │       │
    │       ├─ 否 → 生成 config.yaml（从内嵌模板）
    │       │        打印提示信息到 stdout
    │       │        exit(0)
    │       │
    │       └─ 是 → 校验必要字段（server.url, server.api_key 等）
    │                 ├─ 有效 → 正常同步流程
    │                 └─ 无效 → 打印错误，指出需修改的项，exit(1)
    │
    └─ 配置路径：同目录 config.yaml 或 -config 指定
```

### 3.2 首次运行提示信息

当生成 `config.yaml` 后，输出示例：

```
========================================
FTP Manager Agent - 首次运行
========================================

已生成配置文件: ./config.yaml

请编辑 config.yaml 填写以下必填项：
  - server.url: 服务端地址（如 http://192.168.1.100:8021）
  - server.api_key: 在管理平台创建服务器后获取的 API Key

  可选：local.server_id（用于日志，不填时从 API 响应获取）

修改完成后，请再次运行本程序。

========================================
```

### 3.3 生成的 config.yaml 模板（内嵌）

```yaml
# FTP Manager Agent - 请修改以下配置后再次运行

server:
  url: "http://127.0.0.1:8021"   # 服务端地址
  api_key: ""                     # 必填：在平台创建服务器后获取

local:
  server_id: 0                    # 可选：不填时从 API 响应获取
  server_name: ""                 # 可选：如 srv-web-01
  pure_pw_path: "/usr/bin/pure-pw"
  ftp_system_user: "ftp"
  ftp_system_group: "ftp"

sync:
  interval_seconds: 300
  retry_interval_seconds: 60
  cache_path: "./cache.db"        # 首次运行建议用相对路径
```

### 3.4 二次运行校验

- `api_key` 为空 → 提示并退出
- `server.url` 无法连接 → 可警告但继续（后续同步会重试）
- `server_id` 为 0 或未填 → 不强制退出，首次拉取 config 时从 API 响应获取并缓存

---

## 四、命令行参数（统一约定）

### 4.1 服务端

```bash
./ftpmanager-server [选项]

选项:
  -config string    配置文件路径（默认同目录 config.yaml）
  -port int         监听端口（默认 8021，仅当无 config 时生效）
  -setup            强制进入 setup 模式（仅当 config 无效时有用）
```

### 4.2 客户端

```bash
./ftpmanager-agent [选项]

选项:
  -config string    配置文件路径（默认同目录 config.yaml）
  -once             仅执行一次同步后退出（便于测试）
```

---

## 五、部署步骤对比

### 原流程（手动）

1. 导入 init.sql  
2. 复制并编辑 server.yaml  
3. 启动 server  
4. 复制并编辑 agent.yaml  
5. 启动 agent  

### 新流程（向导式）

**服务端**：
```bash
./ftpmanager-server
# 浏览器打开 http://ip:8021 → 填写配置页 → 提交 → 自动完成
```

**客户端**：
```bash
./ftpmanager-agent
# 首次：生成 config.yaml，按提示修改
./ftpmanager-agent
# 再次：正常同步
```

---

## 六、实现要点

### 6.1 服务端

- [ ] 启动时检测 config 是否存在、DB 是否已初始化
- [ ] 内嵌 init.sql 建表逻辑（embed，不含 INSERT admin，admin 由 setup 表单创建）
- [ ] `/setup` 页面（HTML 表单 + 前端校验）
- [ ] `POST /api/setup` 处理：测试连接、建库建表、写 config、创建 admin
- [ ] 完成后设置「已初始化」标记，禁止再次初始化
- [ ] init.sql 需在 Go 中可执行（按语句分割或使用多语句）

### 6.2 客户端

- [ ] 启动时检测 config 是否存在
- [ ] 不存在则 embed 模板，写入 `config.yaml`
- [ ] 打印友好提示并退出
- [ ] 存在则校验必填项，无效则提示并退出

### 6.3 配置路径解析顺序

1. `-config` 显式指定
2. **当前工作目录** `./config.yaml`（与 systemd 的 WorkingDirectory 一致）
3. 可执行文件同目录 `./config.yaml`（`filepath.Dir(os.Executable)`）

---

## 七、与现有方案的关系

- 保留 `scripts/init.sql`：用于文档、CI、手动初始化等
- 保留 `configs/*.example`：作为参考和 fallback
- 服务端首次安装模式**内嵌** init.sql 逻辑，不依赖外部文件
- systemd 等生产部署仍可用 `-config` 指定固定路径
