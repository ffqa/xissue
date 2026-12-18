# xIssue 定位与裁剪清单

状态：已确认（2026-12-16 用户拍板“按计划实施”，kander 编排组废弃）。实施进度见文末。

## 定位

xIssue 是**单人自托管**的 issue 编排台：issue → 指派 Agent → 隔离执行 → 审查 Diff → 合并/提 PR → 留档。
它也是 **xkb 的编排后端**：xkb 通过 `/api/runs/{id}/changes?patch=1`、`worktreePath`、MCP 的 `send_message` / `submit_run` 驱动 Agent。
判断是否在范围内只用一个问题：**它是否让上面这条循环更快、更清楚，或让 xkb 更好驱动？** 否，则不进主路径。

前提修正：过去十几个版本的隐含前提是"做成通用 issue 平台，各种需求靠加功能面"。交互不顺、通知死板、重复子系统的共同根源是这个前提。改为：**主路径只保留最小面，多样的需求交给 xkb 编排、自动化规则和反馈闭环消化。**

## 当前体积（实测，v0.8.15）

| 项 | 数量 |
|---|---|
| HTTP 路由 | 126 |
| MCP 工具 | 21（其中 10 个是 todo/test-plan） |
| Web 路由 / 组件 / Modal | 17 / 30 / 17 |
| 可改配置 | 50+，monitor 设置有两个编辑入口 |
| 通知通道 | 5 条（站内、WS、Telegram、Webhook、插件） |
| 最大单文件 | `watcher.go` 2292 行，`store.go` 1825 行 |

## 裁剪清单

### 冻结（转维护，不再新增）
- 三方插件生态（`internal/automation/` 约 37KB 及 PluginFrame/PluginPage）
- Homebrew tap / `brew-publish.sh` / 自动更新（`internal/updater/`）
- macOS 自签名 codesign 脚本（保留脚本，不再投入）
- i18n、主题切换、MCP 一键安装到 5 个 IDE
- 理由：这些服务"外部用户"，不是单人编排循环。

### 合并（纯删除 + 收敛）
- 两个 monitor 设置入口 → 只留 `/settings` 里的一个（或 `/monitor`，二选一）
- PR 面板 与 提交页 → 一个审查面（PR + 对应 Run 摘要 + Issue 上下文）
- 知识库 / README / docs API → 一处
- 通知通道配置 → 一个路由表

### 降级（默认关，MCP 面收缩）
- 项目 todo / test-plan → per-project 可选（`taskListsEnabled`），新项目默认关、存量项目保持开启；MCP 的 10 个 todo/test-plan 工具保留定义，但对未开启项目返回明确错误（有效面积 21→11，定义收缩后继再做）
- 自动 done 时生成 test-plan → 随开关生效

### 保留并聚焦（下一步的真正主线）
1. 核心循环的队列与状态视图（排队 / 运行 / 待验收一屏可见）
2. 反馈台账（C1）→ 可教学 triage（C2）→ 经验库蒸馏。这是"处理各种不同需求"的正确机制
3. xkb 编排契约（worktreePath / patch / send_message / submit_run / 角色分发）保持稳定

### 暂缓
- Telegram 遥控命令（C3）：在通知/交互重设计之前不做
- `watcher.go` 拆分：不单独排期，下次改它时顺手拆

## 不做的事

- 不再为单个需求新增长期子系统页面。
- 不新增三方生态接口。
- 不在本轮做 UI 全面重设计；先裁剪，再谈交互。

## 确认后顺序

1. 冻结清单生效，更新 README / HANDOFF 的定位段落。
2. 合并项逐条出小卡（每项可独立验收：删入口 + 保留一个）。
3. 降级 todo/testplan 开关。
4. 再启动 C1/C2；C3 暂缓。

## 实施进度

- 2026-12-16：kander 三卡废弃（其中 C1 反馈台账于 0.8.17 按原方案直接实施）（看板数据目录已被移除，本地/远程 kander 分支与 worktree 已清理）；本清单第 1–3 步实施：README/HANDOFF 定位更新、monitor 设置合并为单编辑入口（/monitor 保留运行状态+日志+手动同步）、`taskListsEnabled` 落地（新项目关、存量开、自动测试计划随开关、MCP 按项目门禁、侧栏入口随开关隐藏）。
- 2026-12-18：反馈台账落地（0.8.17）；下一步为可教学 Triage（C2）。
