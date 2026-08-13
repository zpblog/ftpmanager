# 可行性评估与优化建议

## 一、总体评估

| 维度 | 评估 | 说明 |
|------|------|------|
| **技术可行性** | ✓ 可行 | 无不可实现的技术点，Go + MySQL + pure-pw 均为成熟方案 |
| **复杂度** | 适中 | 阶段清晰，可迭代完成，预估总工时 8–12 天 |
| **依赖风险** | 低 | 仅 MySQL、PureFTPd 为外部依赖，均可自建 |
| **执行顺序** | 明确 | 阶段 1→2→3→4 必须顺序，5 与 6 可并行但 6 依赖 3 |

---

## 二、发现的问题与修复

### 2.1 API 文档与密码方案矛盾

**问题**：`docs/02-api.md` 中 `/agent/config` 返回 `password_hash`（bcrypt），但 bcrypt 不可逆，agent 无法用于 pure-pw。

**修复**：统一为 `password`（明文），由服务端用 `password_sync` 解密后下发，经 HTTPS 传输。内网 HTTP 场景需在文档中标注安全提示。

### 2.2 init.sql 与 setup 向导冲突

**问题**：`init.sql` 中有 `INSERT admin`，setup 向导也会创建管理员，会造成重复或覆盖。

**修复**：**内嵌的初始化逻辑不插入 admin**，仅建表；admin 完全由 setup 表单创建。`scripts/init.sql` 保留 INSERT 仅用于手动部署场景，文档中注明「向导式部署不使用该 INSERT」。

### 2.3 Agent 的 server_id 冗余

**问题**：Agent 必须同时配置 `api_key` 和 `server_id`，而服务端可根据 api_key 唯一确定 server。

**优化**：**server_id 改为可选**。API 根据 api_key 识别 server，返回的 config 中已包含 server_id，agent 首次同步后可缓存用于日志。必填项仅保留 `server.url` 和 `server.api_key`，降低配置错误。

### 2.4 servers 表缺少心跳字段

**问题**：API 返回 `last_heartbeat_at`，但 `servers` 表无此字段，需 join `agent_heartbeats` 取最新记录。

**优化**：在 `servers` 表增加 `last_heartbeat_at`，agent 心跳时 `UPDATE servers SET last_heartbeat_at = NOW()`，简化查询。

### 2.5 pure-pw 非交互式密码传递

**问题**：pure-pw 文档未明确支持从 stdin 读密码，需在实现时验证。

**建议**：实现时使用 `exec.Cmd` + `Stdin` pipe，例如：
```go
cmd := exec.Command("pure-pw", "useradd", user, "-u", "ftp", "-d", homeDir, "-m")
cmd.Stdin = strings.NewReader(password + "\n")
cmd.Run()
```
若交互式提示「Password:」和「Repeat:」，则需写入两次密码。建议在开发阶段实际测试 pure-pw 版本行为，必要时查 README.Virtual-Users 或源码。

### 2.6 init.sql 多语句执行

**问题**：Go MySQL 驱动需处理 `CREATE DATABASE`、`USE`、多个 `CREATE TABLE` 的顺序执行。

**建议**：
1. 先连接不带库名的 DSN，执行 `CREATE DATABASE IF NOT EXISTS ftpmanager`
2. 再以 `ftpmanager` 为库连接，逐条执行建表语句（按 `;` 分割，跳过空行和注释）
3. 或使用 `multiStatements=true`（若驱动支持），但 `CREATE DATABASE` 与 `USE` 需单独处理

### 2.7 配置路径优先级统一

**问题**：06 文档中「工作目录」与「可执行文件目录」混用，易混淆。

**明确规则**：
1. `-config` 显式指定时，仅使用该路径
2. 未指定时：优先 **当前工作目录** `config.yaml`
3. 若工作目录无，再尝试 **可执行文件同目录** `config.yaml`（`filepath.Join(filepath.Dir(execPath), "config.yaml")`）

---

## 三、优化建议汇总

### 3.1 架构与流程

| 优化项 | 说明 |
|--------|------|
| Agent 只需 api_key | server_id 可选，从 API 响应获取并缓存 |
| 配置向导简化 | JWT/加密密钥默认自动生成，用户可不填 |
| 首次使用流程微调 | 先建站点、再建服务器更符合心智：实际应「先服务器（含 agent）→ 再站点」，文档保持不变 |

### 3.2 安全性

| 优化项 | 说明 |
|--------|------|
| HTTP 场景说明 | 内网用 HTTP 时，在 UI/文档提示「生产环境建议 HTTPS」 |
| setup 防重入 | 已初始化后，/setup 不再执行建表，仅做连接测试或展示只读信息 |
| 密码传输 | API 返明确文 password，依赖 TLS；无 TLS 时标注为「自担风险」 |

### 3.3 实现细节

| 优化项 | 说明 |
|--------|------|
| 嵌入 init 逻辑 | 使用 `//go:embed scripts/init.sql`，按语句分割执行，剔除 INSERT admin |
| pure-pw 封装 | 抽象 `PurePW.AddUser(user, home, password)`，内部处理 stdin 与错误 |
| Agent 权限说明 | 文档写明：通常需 root 或能执行 pure-pw、写 pureftpd.pdb 的用户 |

### 3.4 阶段依赖修正

```
阶段 1 (框架+向导) → 阶段 2 (认证) → 阶段 3 (服务器+站点) → 阶段 4 (权限)
                                                              ↓
阶段 7 (审计) ←────────────────────────────────────── 阶段 5 (前端)
                                                              +
                                                        阶段 6 (Agent)
```

- 阶段 6 依赖阶段 3 完成（需有 server 和 api_key）
- 阶段 5 与 6 可并行，但 6 的端到端测试需 3 完成

---

## 四、待实现时验证的点

1. **pure-pw 版本差异**：不同发行版的 pure-pw 对 stdin 的支持，需在目标环境实测
2. **pureftpd.pdb 路径**：不同安装方式的默认路径，agent 是否需配置 `pure_db_path`
3. **系统用户**：`ftp` vs `ftpuser` 等，需在配置项中可配置
4. **站点目录权限**：ftp_base_dir 需存在且系统用户可访问，缺失时 agent 应有明确报错

---

## 五、风险与缓解

| 风险 | 影响 | 缓解 |
|------|------|------|
| pure-pw 不支持非交互 | 无法自动化 | 提前在目标环境测试；必要时用 expect/pexpect 或改 pure-pw 调用方式 |
| MySQL 版本差异 | 建表失败 | 使用 5.7+ 兼容语法，避免 8.0 特有语法 |
| 内网无 HTTPS | 密码传输风险 | 文档标注；可考虑 agent 与 server 同机或 VPN |
| Agent 需 root | 部署门槛 | 文档说明；探索以特定组权限运行 pure-pw 的方案 |

---

## 六、建议的实现顺序（微调）

1. **阶段 1**：完成基础框架 + 启动模式 + 配置向导（不含 INSERT admin）
2. **阶段 2**：认证 + 用户 CRUD
3. **阶段 3**：服务器 + 站点 CRUD；**同时**在 servers 表加 `last_heartbeat_at`，init 中加对应字段
4. **阶段 4**：权限分配 API
5. **阶段 5 与 6 并行**：前端 + Agent（Agent 以 server_id 可选实现）
6. **阶段 7**：审计、日志、文档

以上优化将同步更新到各相关文档。
