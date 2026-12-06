# Codex Account Desk

Codex Account Desk 是本地运行的 Codex 多账号管理工具。打开浏览器即可登录或导入账号、
查看和重置额度、管理续期日期，或切换当前使用的账号。

服务默认只监听本机 loopback 地址，不设计为公网、局域网或多用户系统。SQLite 只保存
账号元数据和 usage snapshot；Codex `auth.json` 保存在账号隔离凭据目录中，不写入
数据库、浏览器持久化存储或 API 响应。

![Codex Account Desk 管理页面截图](image.png)

> [!IMPORTANT]
> 本项目面向本地单实例运行。一个应用实例应独占自己的 SQLite `state.db`、
> `credentialsDir` 和 `codexHome`，不要让多个应用实例共享同一个 SQLite 文件，也不要
> 将 SQLite 文件放在 NFS 等网络文件系统上。多实例部署需要 PostgreSQL 等共享数据库
> 以及 operation ownership、lease、heartbeat 和任务协调机制，当前版本不支持。

## 功能概览

- 本地 Web 管理页以 Tabler 为主要 UI 样式基础，由 Go 服务直接提供静态资源，无需单独启动前端开发服务器。详见[前端说明](frontend/README.md)。
- 支持 Codex browser 登录添加、选择 `auth.json` 文件导入、粘贴 JSON 内容导入。
- 支持刷新账号额度、消费 reset credit 重置额度、手工设置自动续期和续期／到期日期、激活账号和删除账号。
- 每个账号使用独立凭据目录，激活时才替换当前 `CODEX_HOME/auth.json`。
- 提供 SQLite 持久化、SQL migration、统一 API response envelope 和请求安全校验。
- 内置 fake provider，便于不使用真实 Codex 账号时验收前端交互。
- 提供本地统一脚本；保留 Dockerfile 和 `compose.yaml` 作为可选托管运行方式。

仍需在真实 Codex 账号环境中做发布前验收；自动化测试不能替代真实账号登录、额度刷新
和 IDE reload 验收。

## 开发环境

项目使用 `mise` 管理 Go 工具链，使用 `nvm` 管理 Node.js 版本。

安装并启用 `mise` 后，在项目目录执行：

```bash
mise install
go version
```

`mise.toml` 会自动选择项目需要的 Go 版本。不建议依赖 Homebrew 全局 Go 版本；项目内以
`mise` 激活的 Go 为准。

Node.js 版本固定在 [`.nvmrc`](.nvmrc)。安装并加载 `nvm` 后，在项目根目录执行：

```bash
nvm install
nvm use
node --version
node --test frontend/tests/*.test.mjs
```

后续进入项目时执行 `nvm use` 即可切换到项目版本；只有配置了 shell 自动切换钩子时，
进入目录才会自动切换。Node.js 用于前端测试和 JavaScript 语法检查，应用启动无需 npm
安装或前端构建。

### zsh 进入项目时自动切换 Node.js

在其他机器上，先安装并加载 [nvm](https://github.com/nvm-sh/nvm#installing-and-updating)，
再在项目根目录执行一次 `nvm install`，安装 `.nvmrc` 指定的版本。

将以下内容添加到 `~/.zshrc` 中，放在现有 nvm 和 mise 初始化之后。将 `project_dir`
改为这台机器上仓库的实际绝对路径；示例使用 `$HOME/Developer/codex-account-desk`。
如果已经配置过此项目的自动切换钩子，只需确认现有钩子中的目录指向当前路径。

```zsh
_use_codex_account_desk_node() {
  local project_dir="$HOME/Developer/codex-account-desk"
  [[ "$PWD" == "$project_dir" || "$PWD" == "$project_dir/"* ]] || return 0
  [[ -r "$project_dir/.nvmrc" ]] || return 0
  (( $+functions[nvm] )) || return 0

  nvm use --silent || return

  # 如果已有 mise/nvm 工具优先级函数，保留其行为。
  if (( $+functions[_prefer_project_node_tools] )); then
    _prefer_project_node_tools
  fi
}

autoload -Uz add-zsh-hook
add-zsh-hook chpwd _use_codex_account_desk_node
_use_codex_account_desk_node
```

重新打开终端，或执行 `source ~/.zshrc`，然后进入项目验证（路径同样需要替换）：

```zsh
cd "$HOME/Developer/codex-account-desk"
cat .nvmrc
node --version
node -p process.execPath
```

`node --version` 应与 `.nvmrc` 一致（输出多一个 `v` 前缀），实际可执行文件应位于
nvm 的版本目录。进入项目子目录时也会触发切换；新终端直接在项目目录启动时，末尾的
函数调用会立即应用版本。钩子不会自动安装缺失的版本；如果提示版本未安装，在项目根
目录执行 `nvm install` 后重新进入即可。离开项目时不主动恢复其他 Node.js 版本。

该配置保存在本机 `~/.zshrc`，不会随仓库自动同步；每台机器需单独配置。

## 快速开始

从 GitHub 获取代码并进入项目目录：

```bash
git clone https://github.com/lilinzezzzzzz/codex-account-desk.git
cd codex-account-desk
```

默认监听地址是 `127.0.0.1:43127`。

使用统一脚本启动本地完整应用：

```bash
./scripts/local.sh start
```

`start` 和 `restart` 会在启动前检查当前分支 upstream 是否有远程更新。脚本只执行
`git fetch` 和落后提交数检查，不会自动 `git pull` 或修改本地代码；如果远程有新提交，
服务启动后会提示执行 `git pull --ff-only`。脚本输出在交互式终端中会使用颜色标识步骤、
成功、警告和错误；如需关闭颜色，可设置 `NO_COLOR=1`。

查看日志：

```bash
./scripts/local.sh logs --follow
```

后台启动时日志追加写入 `logs/server.log`，并按自然日轮转为
`logs/server-YYYY-MM-DD.log`；日志格式为
`time | level | location - trace_id msg ...`，不包含参数名。每个 HTTP 响应都会返回
`X-Trace-ID`，对应日志内容中的第一个值。

服务启动后，用浏览器打开日志中的本地 URL 即可使用。

停止服务：

```bash
./scripts/local.sh stop
```

如果只需要验收前端交互，可使用 fake provider：

```bash
./scripts/local.sh fake
```

开发调试时也可以前台运行，便于直接查看日志和中断进程：

```bash
./scripts/local.sh start --foreground
```

也可以直接运行 Go server：

```bash
go run ./cmd/codex-account-desk
```

指定 fake 配置：

```bash
go run ./cmd/codex-account-desk --config config/app.fake.json
```

## Docker 托管（可选）

默认本地开发不需要 Docker。如果希望交给外部 supervisor 托管生命周期，可以使用
Docker Compose。Docker 默认也只发布到宿主机 loopback 地址：

```bash
docker compose up --build
```

Compose 默认项目名为 `codex-account-desk`。容器通过 [`config/app.docker.json`](config/app.docker.json)
启动。`aicam-data` 卷保存 `/data` 下的 SQLite、登录任务和隔离凭据，`codex-home` 卷保存
`/codex` 下的活动 Codex 凭据。
如需复用宿主机 Codex 登录态，可以将 `codex-home` 改为只限本机使用的 bind mount，例如
`~/.codex:/codex`。

升级现有部署时，先用 `docker compose ls -a` 确认原项目名。旧镜像设置的 `BIND_ADDR` 和 `DATA_DIR`
类环境变量已不被应用读取，SQLite 和隔离凭据可能仍在旧容器的 `/app/.data` 和 `/app/.credentials`。
如果这两个目录里已有数据，先停旧容器，并在重建前将两个目录的内容分别迁移到 `aicam-data`
卷的根目录和 `.credentials` 子目录，确保容器用户 `app` 可读写。复制时应将凭据保存在受限的
本机目录，并避免覆盖卷中已有的数据。

使用 `docker compose -p <原项目名> up --build` 升级可沿用现有服务和数据卷。如果原项目名来自
旧目录，使用 `-p ai-coding-account-manager`。服务标识和数据卷键继续沿用旧值，以便 Compose
识别已有资源。

Compose 同样只支持单副本运行；不要对当前服务执行多副本扩容，也不要让多个容器共享
同一份 SQLite `/data/state.db` 和 Codex 凭据目录。

不要把真实 `auth.json` 放入 build context 或镜像 layer。

## 配置

配置读取顺序：内置默认值、`config/app.json`。可参考
`config/app.example.json` 创建本地配置。

| 字段 | 默认值 | 说明 |
| --- | --- | --- |
| `bindAddr` | `127.0.0.1:43127` | HTTP 监听地址，允许 `127.0.0.1`、`localhost` 或 `0.0.0.0`；请求 Host 仍只接受本机地址 |
| `dataDir` | `.data` | SQLite 和登录任务运行数据目录 |
| `credentialsDir` | `.credentials` | 账号隔离凭据目录 |
| `codexBin` | 空 | Codex CLI 可执行文件路径；空值时自动发现 |
| `codexHome` | `CODEX_HOME` 或 `~/.codex` | 活动 Codex 凭据目录；配置文件优先于 `CODEX_HOME` |
| `providerMode` | 空 | 设为 `fake` 时使用 fake provider |

运行配置来自 JSON 文件。`CODEX_HOME` 作为外部工具约定，在 JSON 未设置 `codexHome` 时使用。
日志文件可通过 `CODEX_ACCOUNT_DESK_LOG_FILE` 指定，后台启动脚本会自动设置。
旧变量 `AI_CODING_ACCOUNT_MANAGER_LOG_FILE` 仍可作为兼容回退。

Codex runtime 按以下顺序发现，候选校验失败后继续尝试下一个：

1. `codexBin` 显式指定的可执行文件。
2. macOS 的 `/Applications`、`~/Applications` 中桌面应用内置的 CLI：
   `Codex.app/Contents/Resources/codex` 或
   `ChatGPT.app/Contents/Resources/codex-cli/CodexCLI.app/Contents/MacOS/codex`。
3. 当前进程 `PATH` 中的 `codex`，作为桌面 CLI 不可用时的回退。

自动发现不扫描 VS Code 或 Cursor 扩展。只安装桌面应用时，无需把内置 CLI 加入
终端 `PATH`；其他安装位置可以通过 `codexBin` 指定。每个候选需要在 2 秒内完成
`--version`、`login --help`、`app-server --help` 校验。日志中的
`codex runtime selected` 记录选中的来源和完整路径，
`codex runtime validation failed` 记录候选路径及失败的命令、退出状态或超时原因，
不记录 CLI 输出或登录凭据。

## 使用说明

### 登录添加

管理页面的“添加账号 -> 登录”会创建隔离的临时 `CODEX_HOME`，引导用户完成官方
Codex 登录，然后读取真实账号 email 和套餐信息，并把临时目录里的 `auth.json` 导入到
该账号的隔离凭据目录。

如果浏览器当前已登录其他 OpenAI/Codex 账号，官方登录页可能直接使用该账号。需要在
官方页面切换到目标账号，或使用无痕窗口。

登录添加不会替换当前活动 `CODEX_HOME/auth.json`；只有点击“激活”才会切换活动账号。

### 导入 auth.json

管理页面的“添加账号 -> 导入账号”支持两种方式：

- “文件”：选择本地 `auth.json` 文件导入。
- “JSON”：粘贴 `auth.json` 内容导入。

两种方式都会先在临时 Codex 运行目录中识别账号并刷新 usage，成功后才写入账号数据库
记录、最近 usage snapshot 和账号隔离凭据目录。选择文件时如果取消文件选择，不会关闭
导入对话框或清空已有内容。

如果账号识别或刷新失败，本次导入不会创建新的账号记录。不要把 `auth.json` 内容提交到
Git、日志、issue 或聊天记录。

### 刷新、重置额度和激活

刷新账号时，后端会在临时 Codex 运行目录中读取账号和 rate limit 信息，并把刷新后的
`auth.json` 写回账号隔离目录。刷新不会修改当前活动账号。

账号卡片会在 provider 返回 reset credit 信息时显示额度重置按钮。可重置次数大于 0 时，
点击按钮会二次确认并消费 1 次 reset credit；可重置次数为 0 时按钮不可点击。后端在调用
provider 重置前也会校验最近 usage snapshot 中的 `rateLimitResetCredits.availableCount`
大于 0；缺少可验证的 reset credit 数据时，需要先刷新账号状态。

点击“激活”会把对应账号隔离目录里的 `auth.json` 原子替换到配置的活动 `codexHome`
目录。已经运行中的 VS Code/Codex 进程可能仍持有旧 token，通常需要在 VS Code 中执行
`Developer: Reload Window`。

### 手工维护套餐信息

点击账号卡片上的日期，选择“自动续期：是／否”和日期，默认选择“是”；选择“是”时录入
续期日期，选择“否”时录入到期日期，日期留空可清除。卡片只显示日期，以绿色表示自动续期、
红色表示不自动续期；悬浮提示只显示编辑说明，日期含义见编辑弹窗。切换是／否时保留同一个
日期。该信息由用户维护，刷新额度不会覆盖，也不会自动推算下次日期。

对应的 `plan/update` 接口接收 `planAutoRenew`（`true` 或 `false`，省略时默认 `true`）和
必填的 `planDate`（Unix 毫秒时间戳或 `null`），`planDate: null` 表示清除日期。
套餐日期的存储、显示及接口输入均按毫秒处理，不自动识别或转换秒时间戳。
数据库和账号响应统一使用 `planAutoRenew` / `planDate`（数据库列为 `plan_auto_renew` /
`plan_date`）。建库脚本已收敛为当前结构，不提供旧结构升级；运行新版需使用新的 `dataDir`。

### 删除账号

活动和非活动账号均可删除，Codex runtime 不可用时也可以删除。删除会清理对应账号隔离凭据目录，并移除数据库中的账号记录；凭据清理失败时保留记录供重试。删除活动账号不会退出 Codex 客户端，也不会删除当前 `CODEX_HOME/auth.json`。

同一账号的删除、刷新和额度重置操作互斥；操作进行中再次请求会返回
`OPERATION_IN_PROGRESS`，请等待完成后重试。不同账号仍可并行刷新。

## 数据目录

默认本地目录：

```text
config/app.json                                      本地配置，默认被 Git 忽略
.data/state.db                                      SQLite 数据库
.data/login-tasks/<task_id>/                        登录任务临时目录
.credentials/providers/codex/accounts/<account_id>/ 账号隔离凭据目录
.run/                                               本地脚本运行目录
logs/                                               本地服务日志目录
```

备份时建议同时保存 `.data/state.db` 和 `.credentials/`。只备份数据库无法恢复真实 Codex
凭据；只备份凭据目录会丢失账号元数据、活动状态和 usage snapshot。

需要清理本地运行数据时，先停止服务，再按需删除 `.run/`、`.data/` 或 `.credentials/`。
删除 `.credentials/` 会移除所有已导入账号凭据。

## API

API 统一返回 `{data, code, message}` 结构。业务成功或失败通过响应体判断：

```json
{
  "data": {},
  "code": "SUCCESS",
  "message": "成功"
}
```

失败时：

```json
{
  "data": null,
  "code": "NOT_FOUND",
  "message": "接口不存在"
}
```

主要接口：

```text
GET    /api/health
GET    /api/providers
GET    /api/accounts
POST   /api/providers/{providerId}/accounts/create
POST   /api/providers/{providerId}/accounts/import-current
POST   /api/providers/{providerId}/accounts/auth-json/import
POST   /api/providers/{providerId}/accounts/{accountId}/activate
POST   /api/providers/{providerId}/accounts/{accountId}/plan/update
POST   /api/providers/{providerId}/accounts/{accountId}/relogin
POST   /api/providers/{providerId}/accounts/{accountId}/refresh
POST   /api/providers/{providerId}/accounts/{accountId}/rate-limit/reset
DELETE /api/providers/{providerId}/accounts/{accountId}
POST   /api/providers/{providerId}/login-tasks/create
GET    /api/providers/{providerId}/login-tasks/{taskId}
POST   /api/providers/{providerId}/login-tasks/{taskId}/cancel
```

所有写请求都需要同源 Origin。POST 请求需要 `Content-Type: application/json`。

## 项目结构

```text
cmd/codex-account-desk/         进程入口
frontend/static/                前端静态资源
frontend/static/components/     原生 JS DOM 组件
internal/app/                   配置加载、依赖装配、启动和关闭编排
internal/config/                启动配置读取和校验
internal/router/                Chi router、路由注册和 middleware 组装
internal/controller/            HTTP controller
internal/httpcontract/          HTTP API request/response contract
internal/service/               业务用例编排
internal/dao/                   持久化访问边界
internal/model/                 GORM 持久化模型
internal/infra/                 database、provider、credentials、app-server 实现
scripts/                        本地统一入口脚本
config/                         配置示例和 fake provider 配置
docs/                           设计、计划和补充文档
```

## 测试

常规测试：

```bash
go test ./...
```

如果本机 Go build cache 目录不可写，可以临时指定 `GOCACHE`：

```bash
GOCACHE=/tmp/codex-account-desk-go-build go test ./...
```

发布前建议补充：

```bash
gofmt -l .
go vet ./...
go test -race ./...
CGO_ENABLED=0 go build ./cmd/codex-account-desk
docker compose config
docker compose build
```

真实 Codex 验收至少覆盖：

- 登录添加账号后不修改原活动 `CODEX_HOME/auth.json`。
- 新账号可以刷新额度并显示 email、plan 和 reset time。
- reset credit 大于 0 的账号可以完成额度重置；reset credit 为 0 时前端按钮不可点击，
  后端也拒绝直接重置。
- 激活账号后，VS Code reload 后 Codex 使用目标账号。
- 删除账号后，对应 `.credentials` 子目录被清理；删除活动账号保留当前 `CODEX_HOME/auth.json`。
- `git status` 不出现凭据文件。

## 安全边界

- 不向局域网或公网暴露管理服务。
- 只接受配置端口上的 `127.0.0.1` 或 `localhost` Host。
- 写请求需要同源 Origin、`Content-Type: application/json`，并限制请求体大小。
- JSON 请求体使用 strict decode，拒绝未知字段、空 body、多个 JSON 值和超大 body。
- 不把 token 或完整 `auth.json` 写入数据库、项目文件、浏览器持久化存储或 API 响应。
- 日志和错误响应只能包含脱敏上下文，不能输出 token、refresh token 或完整
  `auth.json`。
