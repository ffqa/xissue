# xIssue (`xpier-issue`)


> **定位与范围**：单人自托管的 issue 编排台（issue → Agent → 隔离执行 → 审查 Diff → 合并/PR → 留档），同时是 xkb 的编排后端。范围以 [`docs/POSITIONING.md`](docs/POSITIONING.md) 为准：三方生态（插件市场、brew/自动更新、MCP 一键安装、i18n）转维护模式；任务清单（todo/test-plan）为按项目可选；主路径只保留核心循环的最小面。

**多 Git 仓库 + 拖拽式看板 + AI Agent 编排 + MCP 全 IDE 接入 + PR/分支监控 + Diff 审查** 工具（单文件二进制，内置 Web UI 与 SQLite）。

仓库地址：<https://github.com/ffqa/xissue>

---

## 🚀 快速开始与安装

xIssue 提供多种安装与运行方式（已内置完整前端与数据引擎，单文件独立运行，无需配置 Node.js 或 Go）：

### 方式一：Homebrew 安装（推荐，支持自动升级与服务托管）

```bash
# 1. 添加 tap 并安装
brew tap ffqa/tap
brew install ffqa/tap/xissue

# 2. 安装并启动系统级常驻自启服务（二选一）：
xissue service install               # 推荐：xIssue 内置自管服务（开机自启）
# 或使用 Homebrew 托管：
brew services start ffqa/tap/xissue

# 3. （可选）一键把 xIssue MCP 插件注册到本机所有主流 IDE / CLI Agent
xissue mcp --install

# 4. （可选）安装生态插件（通知渠道、提交追踪、Run 审计等）
xissue plugin install custom-notifier
xissue plugin list
```

### 方式二：下载预编译 Release 单文件运行

可以直接从 [GitHub Releases](https://github.com/ffqa/xissue/releases) 下载对应系统的预编译包：

```bash
# 1. 下载最新发布包（以 macOS Apple Silicon 为例，架构可选：darwin-arm64 / darwin-amd64 / linux-amd64 / linux-arm64）
curl -fL "$(curl -s https://api.github.com/repos/ffqa/xissue/releases/latest | grep "browser_download_url.*darwin-arm64.tar.gz" | cut -d '"' -f 4)" | tar -xz
cd xissue-*-darwin-arm64

# 2. 一键安装为开机自启常驻服务（自动复制到 ~/.local/bin 并生成配置，无需保留解压包）
./xissue service install
```

> **安全与持久化保障**：
> `xissue service install` 会自动将二进制复制安装到 `$HOME/.local/bin/xissue` 并清理 macOS 隔离属性。
> LaunchAgent plist（macOS）与 systemd（Linux）配置**100% 固定指向持久化路径**，安装完成后可立刻删除下载解压的目录，常驻后台服务完全不受影响！

### 🛠️ 常驻后台服务管理命令 (`xissue service`)

无论通过 Homebrew 安装还是预编译包安装，均可直接使用 `xissue service` 管理后台常驻服务：

```bash
xissue service status     # 查看常驻服务运行状态与 7789 端口监听
xissue service restart    # 重启常驻服务
xissue service uninstall  # 停止并卸载常驻自启服务
```

### 🔄 检查与版本自动升级 (`xissue update`)

无论是通过 Homebrew 还是直接下载预编译二进制安装，均可通过一行命令自动检查或升级至最新版本：

```bash
# 检查是否有更新
xissue update --check

# 一键自动升级（Homebrew 模式自动调用 brew upgrade，独立二进制模式自动下载替换最新版本并热重启服务）
xissue update
```

### 🖥️ 远程执行节点 (`xissue runner`)

项目默认在本机执行 Agent；也可以把 Run 派发到另一台已安装 xIssue 的机器。远程节点**主动拨出** WebSocket 连接，因此不需要公网 IP、端口映射或反向代理。

```bash
# 在被用作执行节点的机器上运行（xissue 二进制需与主服务版本一致）
xissue runner --server http://SERVER_IP:7789 --token YOUR_TOKEN --name build-mac-mini
```

- 主服务配置了 `token` 时，远程 Runner 必须用 `--token` 或 `XISSUE_TOKEN` 携带同一 Token；未配置 Token 时只允许本机回环连接。
- 连接成功后，在项目「⚙️ 项目设置 → 执行节点」中选择该 Runner；项目之后创建的 Run 会在该节点执行。
- 每个 Run 的工作区位于节点的 `~/.xissue-runner/runs/run-N/`（`--data-dir` 可改），仓库镜像复用 `~/.xissue-runner/mirrors/`。
- 节点需要自行具备 Agent CLI、对应模型凭据，以及 `git push` 所需的 SSH/HTTPS 凭据；主服务负责在推送成功后通过 Provider API 创建 PR。
- 远程节点暂不支持「直接合入目标分支（merge_local）」，请使用 PR 或 push；节点断线时，正在执行的 Run 会标记为失败并可重试。
- `GET /api/runners` 返回当前在线 Runner；项目设置的 Runner 下拉框每 15 秒刷新一次。

### macOS 首次运行被系统拦截（Gatekeeper）

若手动下载的二进制首次执行被 macOS 拦截：

```bash
sudo xattr -r -c ~/.local/bin/xissue
chmod +x ~/.local/bin/xissue
```

---

## ✨ 核心特性

- **Issue 元数据、子任务与时间线**：创建/编辑 Issue 支持可点击常用标签、优先级（低/普通/高/紧急）、附件与贴图（可拖入）；绑定仓库时可在创建时同步远程 Issue 并回填远程编号，后续同步按远程 key 更新而不是重复导入。详情页支持子任务、父任务跳转、附件拖放，以及由创建、状态、优先级、标签、评论、Run、附件组成的统一时间线。
- **计划与任务队列**：Todo → Running → Review → Done 四列；Done 超过保留期自动归档；分支删除、后台任务进入持久化队列，状态栏显示当前任务与进度；Issue 详情聚合 Run 产生的多个 PR，并支持手动关联。
- **已合并分支清理**：项目仓库面板提供「清理已合并分支」，按本机 Git 身份只列出已合并但未删除的远程分支，支持单选/多选后直接从 origin 删除。
- **Git 平台适配**：GitHub 复用本机 `gh`；Gitea/Forgejo 与 GitLab 使用 REST API（Issue/评论/标签/PR 或 MR 创建/合并/关闭/状态同步）。连接信息只从环境变量读取：Gitea 用 `XISSUE_GITEA_URL`（或 `GITEA_URL`）与 `XISSUE_GITEA_TOKEN`（或 `GITEA_TOKEN` / `GITEA_ACCESS_TOKEN`）；GitLab 用 `XISSUE_GITLAB_URL`（或 `GITLAB_URL`，如 `https://gitlab.com`）与 `XISSUE_GITLAB_TOKEN`（或 `GITLAB_TOKEN` / `GITLAB_PRIVATE_TOKEN`）。Token 不写入数据库或 Web UI，也不会传给 Agent 子进程。PR/MR 列表会展示 CI 汇总徽标；GitLab 支持嵌套 group/project 路径。
- **🖥️ 远程执行节点**：项目可把 Run 派发到另一台机器上的 `xissue runner`；节点主动拨出 WebSocket，无需公网入口。远程 Run 支持事件流、权限审批、会话续跑、Diff 编辑、提交/提 PR，服务端负责状态与 PR 编排。
- **单仓 / 多仓统一模型**：一个 Project 包含 `1..N` 个 Git 仓库。每次 Run 为各仓库从本地 bare mirror 创建独立 `git worktree` 放在同一父目录下，Agent 可跨仓库修改；提交时按仓库分别 commit / push / 提 PR。
- **精简四列拖拽流转看板**：
  - 看板卡片仅展示**标题**与**两行摘要**，干净清爽；完整描述、评论、状态下拉与代码审查均在详情页内操作。
  - 支持直接拖拽卡片跨列流转：将卡片拖入 **⚡ 执行中 (Running)** 列即可自动唤醒默认 AI Agent 开始执行任务。
- **全 IDE / CLI Agent 通用 MCP 接入 (`xissue mcp`)**：
  - 支持 `xissue mcp --install` 一键注入到 Claude Code、Cursor、Windsurf、OpenCode、Qoder CLI (`qoderclicn`) 等已检测到的客户端（可在 Web 界面或 `GET /api/mcp/status` 查看本机支持的目标）。
  - `xissue mcp list` 列出全部 MCP 工具、说明和参数（`--json` 输出原始 schema，无需服务在运行）；`xissue mcp http` 显示可共享的 Streamable HTTP 地址。
  - 支持通过 MCP 直接创建任务并传 `autoRun=true` 立即调度后台 Agent。
- **通用 ACP Agent 驱动 & 热会话复用（Warm ACP Session）**：
  - 通过 Agent Client Protocol (stdio JSON-RPC) 统一对接 `opencode`、`omp`、`codex` 等 Agent。
  - 首轮完成后进程自动进入 20 分钟热驻留池；发送追加指令（“继续”）时直接在原进程内热恢复上下文，**0 进程重启、0 重复历史 Token 消耗**。
- **🔔 通知中心 + 分支监控 (Watch) + PR 状态自动同步**：
  - 监控任意仓库分支推送动态，发现新提交立即发送应用内通知；可在「📜 提交记录」中查看最近 25 条 Commit、复制 SHA、跳转平台或基于该提交新建 Issue（Cherry-Pick 入口位于项目页顶部菜单）。
  - 支持 Telegram / 飞书 / 企微 / 钉钉 / Slack 等外部通知；可在监控设置里填写「外部访问地址」，让通知里的链接在手机或其他设备上可直接点开。
  - 自动轮询同步 `PR Open` 任务的远端合并/关闭状态，合并后自动流转至 `Done`。
- **🤖 远程 Issue 自动预开发（只发 PR，不合并）**：
  - 每次同步拉取到新 Issue 后先自动三分类：Bug / 需求 / 建议；Bug 与需求打上对应标签，建议只打标、等待作者补充。
  - 开启 `monitor.autoDevelopIssues` 后可全局自动开发判定为 Bug/需求的 Issue；也可按项目开启并配置标签/关键字。完成后自动创建 PR 并把 Issue 置为待审核，**绝不自动合并**。
  - 项目设置中可单独指定预开发 Agent、触发标签与关键字，并受每日配额限制。
- **📜 提交记录独立页 + 实时状态栏**：
  - 每个项目的提交记录有独立页面，支持仓库/分支切换、GitHub 风格文件增删统计与统一 diff；通知可直达并高亮具体 Commit。
  - 底部状态栏实时显示版本、运行时长、内存、进程 CPU、磁盘、GC 与 Goroutine；优先走 WebSocket 推送，断线才回退 HTTP。
  - 知识库支持全屏、隐藏目录侧栏，目录树默认折叠且目录优先。
- **🚀 自动升级**：
  - 默认每小时检查官方 Release；发现新版本自动下载、SHA256 校验并重启服务，升级前后推送通知；有执行中的任务时顺延。
- **🍒 Cherry-Pick 创建 PR & 标准改动记录生成**：
  - 支持在提交审查或 Cherry-Pick 时自动生成团队规范格式改动记录（`本次改动：a. / b. / 分支 / PR / 备注`），一键复制备查。
- **⚡ ABC 三层自动化与插件扩展架构**：
  - **🅰️ 声明式规则 (Layer 1)**：在项目设置中直接配置特定审核人员（如 `@qa-team` 或 `@release-bot`）的 Report 格式与正则模式，满足条件自动触发合并 PR (Squash/Merge)、将 Issue 状态流转为 `Done`、自动 Pull 本地代码及桌面通知；
  - **🅱️ 项目级 Hooks 脚本 (Layer 2)**：在代码库根目录放置 `.xissue/hooks/on-pr-comment` 或 `on-pr-review` 脚本，接收 stdin JSON 上下文并自由定制私有流转逻辑（*注：本项目 Hook 仅对以本地目录添加的仓库生效；远程镜像仓库及 `pr_merged` 事件不执行仓库内脚本，避免外部合并触发本地代码执行。`branch_push` 仅本地仓库执行，且受自动化规则作者门控*）；
  - **🅲️ 规范化生态插件 (Layer 3)**：`xissue plugin install <name>` 从官方目录安装，或直接从 GitHub 仓库安装带 `plugin.yaml` v1 清单的插件；支持 `branch_push`、`pr_*`、`issue_*`、`run_*` 等生命周期事件。模板与插件目录见 <https://github.com/ffqa/xissue-plugin-template> 与 <https://github.com/ffqa/xissue-plugins>。
  - **🧩 全局插件管理**：顶栏「插件」可即时启用/停用、预览 README、生成/编辑 `config.json`；停用后不再接收任何事件。
  - **🪟 插件 UI（同源 iframe + 插槽）**：`plugin.yaml` 可声明 `ui.entry`（必须位于 `ui/` 下）、`ui.title` 与 `ui.slots`。插件页面挂在 `/plugins/<id>`；`project.header`、`project.page`、`project.toolbar`、`issue.actions`、`issue.page`、`issue.toolbar` 插槽可把同一 UI 嵌入宿主页面。插件是操作者自己安装的可信扩展，默认 iframe 同源、拥有与主应用相同的权限（可直接访问 `parent.document`、Cookie、fetch 与 localStorage）；可在「设置 → 通用 → 🧩 插件 UI」开启全局「插件 UI 沙盒模式」恢复隔离。另有 `postMessage` 的 `context/notify/open/reload/resize` 便捷桥。示例见 [`examples/plugin-ui`](examples/plugin-ui)。
- **内置审查与暗色/亮色主题切换**：
  - Web UI 内嵌本地打包的 Monaco DiffEditor，支持行内编辑保存、一键跳回 VSCode/Cursor。

---

## 🛠️ 从源码构建与常用命令

```bash
# 查看所有可用命令
make

# 完整构建（前端 + Go 单文件二进制 ./bin/xissue）
make build

# 编译并发布到本机常驻服务 (http://127.0.0.1:7789)
make deploy

# 一键安装 MCP 到本机所有 IDE / Agent
make mcp-install
```

常用启动参数：

```bash
./bin/xissue -listen 127.0.0.1:7789 -data-dir ~/.xissue -token your-optional-token
```
