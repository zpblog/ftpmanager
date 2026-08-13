# 部署指南

## 一、环境要求

| 组件 | 版本 |
|------|------|
| Go | 1.21+ |
| MySQL | 5.7+ / 8.0+ |
| PureFTPd | 已安装，支持 pure-pw 虚拟用户 |
| 操作系统 | Linux |

---

## 二、服务端部署（推荐：零配置方式）

### 2.1 快速部署（向导式，无需手动导库）

```bash
./ftpmanager-server
```

1. 程序默认监听 **8021** 端口
2. 浏览器打开 `http://<服务器IP>:8021`
3. 首次访问会进入**配置向导页**，填写：
   - 数据库地址、用户名、密码、数据库名
   - 超级管理员账号和密码
   - （可选）监听端口、JWT 密钥等，留空可自动生成
4. 提交后，程序自动：
   - 创建数据库（若不存在）
   - 执行建表
   - 创建超级管理员
   - 在同目录生成 `config.yaml`
5. 完成后跳转登录页，使用刚创建的账号登录

**配置文件**：与二进制同目录的 `config.yaml`，首次向导自动生成。

### 2.2 手动部署（可选）

若需预先准备好配置，可参考 [06-zero-config-deployment.md](06-zero-config-deployment.md) 或使用示例配置：

```bash
cp configs/server.yaml.example config.yaml
# 编辑 config.yaml 中的 database.dsn, jwt.secret, encryption.key
mysql -u root -p < scripts/init.sql
./ftpmanager-server -config config.yaml
```

### 2.3 systemd 单元（示例）

```ini
# /etc/systemd/system/ftpmanager-server.service
[Unit]
Description=FTP Manager Server
After=network.target mysql.service

[Service]
Type=simple
User=ftpmanager
WorkingDirectory=/opt/ftpmanager
ExecStart=/opt/ftpmanager/bin/ftpmanager-server -config /opt/ftpmanager/config.yaml
Restart=on-failure
RestartSec=5

[Install]
WantedBy=multi-user.target
```

---

## 三、客户端（Agent）部署

### 3.1 快速部署（首次运行自动生成配置）

```bash
./ftpmanager-agent
```

1. **首次运行**：同目录下无 `config.yaml` 时，程序会：
   - 自动生成 `config.yaml` 模板
   - 在终端输出提示信息，告知需填写的项
   - 正常退出

2. **编辑配置**：修改生成的 `config.yaml`，填写：
   - `server.url`：服务端地址（如 `http://192.168.1.100:8021`）
   - `server.api_key`：在管理平台创建服务器后获取
   - （可选）`local.server_id`：该服务器在平台中的 ID，不填时从 API 自动获取

3. **再次运行**：配置有效后，程序开始定时同步

### 3.2 前置条件

- 已安装 PureFTPd 和 pure-pw
- 平台已创建对应「服务器」并获取 api_key
- 系统存在 FTP 虚拟用户映射的系统用户（如 `ftp`）

### 3.3 配置与运行

- **配置路径**：默认与二进制同目录的 `config.yaml`
- **指定配置**：`./ftpmanager-agent -config /path/to/config.yaml`

```bash
./ftpmanager-agent
```

### 3.4 缓存目录

首次同步时，若 `sync.cache_path` 为相对路径（如 `./cache.db`），会在当前目录创建；也可改为绝对路径如 `/var/lib/ftpmanager-agent/cache.db`，需确保目录存在且可写。

### 3.5 systemd 单元（示例）

```ini
# /etc/systemd/system/ftpmanager-agent.service
[Unit]
Description=FTP Manager Agent
After=network.target pure-ftpd.service

[Service]
Type=simple
User=root
ExecStart=/opt/ftpmanager-agent/bin/ftpmanager-agent -config /etc/ftpmanager-agent/config.yaml
Restart=on-failure
RestartSec=30

[Install]
WantedBy=multi-user.target
```

---

## 四、PureFTPd 配置检查

确保 PureFTPd 使用纯虚拟用户（PAM 或 pureftpd DB），例如：

```
PureDB /etc/pure-ftpd/pureftpd.pdb
```

或 MySQL 模式（若使用 MySQL 认证，需另行对接）。

pure-pw 生成的文件需被 PureFTPd 读取，且路径一致。

---

## 五、首次使用流程（零配置方式）

1. 运行 `./ftpmanager-server` → 浏览器打开配置向导 → 填写并提交
2. 使用配置向导中设置的超级管理员账号登录
3. 创建「服务器」，记录 api_key 和 server_id
4. 在目标服务器运行 `./ftpmanager-agent`（首次会生成 config）→ 编辑 config → 再次运行
5. 创建「站点」，关联到该服务器
6. 创建「用户」，并分配站点
7. 等待 agent 同步，用户即可用 `用户名_站点缩写` 登录 FTP

---

## 六、Makefile 目标（建议）

```makefile
.PHONY: build-server build-agent build all

build-server:
	go build -o bin/ftpmanager-server ./cmd/server

build-agent:
	go build -o bin/ftpmanager-agent ./cmd/agent

build: build-server build-agent

all: build
```
