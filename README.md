# FTP Manager

统一的 FTP 用户管理平台，支持多服务器、多站点、统一账户与权限分配。

## 特性

- **统一账户**：一个平台用户，多站点访问，FTP 用户名为 `账户名_站点缩写`
- **服务端 + 客户端**：中心化管理，本地执行，支持离线可用
- **PureFTPd 集成**：使用 pure-pw 虚拟用户
- **分级权限**：超级管理员管理站点，管理员管理用户与分配

## 快速开始

```bash
make build
```

### 服务端（零配置）

```bash
./bin/ftpmanager-server
```

浏览器打开 `http://<IP>:8021`，首次访问进入**配置向导**，填写数据库和管理员信息，提交后自动完成初始化。**请重启服务**后使用管理员账号登录。

### 客户端（首次运行生成配置）

```bash
./bin/ftpmanager-agent
```

首次运行会生成同目录 `config.yaml`，按提示编辑 `server.url`、`server.api_key` 后再次运行即可。

## 文档

| 文档 | 说明 |
|------|------|
| [docs/01-overview.md](docs/01-overview.md) | 技术方案总览、架构、目录结构 |
| [docs/02-api.md](docs/02-api.md) | API 设计 |
| [docs/03-agent-pureftpd.md](docs/03-agent-pureftpd.md) | Agent 与 pure-pw 集成 |
| [docs/04-deployment.md](docs/04-deployment.md) | 部署指南 |
| [docs/05-implementation-phases.md](docs/05-implementation-phases.md) | 实现阶段与任务拆解 |
| [docs/06-zero-config-deployment.md](docs/06-zero-config-deployment.md) | 零配置 / 向导式部署 |
| [docs/07-feasibility-and-optimization.md](docs/07-feasibility-and-optimization.md) | 可行性评估与优化 |
| [prototype/](prototype/) | 界面原型 |

## 项目结构

```
ftpmanager/
├── cmd/server/          # 服务端入口
├── cmd/agent/           # 客户端入口
├── internal/            # 内部包
├── configs/             # 配置示例
├── scripts/             # 数据库脚本
├── docs/                # 方案文档
└── prototype/           # HTML 原型
```

## License

MIT
