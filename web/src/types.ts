// 与 docs/api.md 保持一致
export type Provider = 'github' | 'gitlab' | 'gitea' | 'plain';

export interface RepoPullResult {
  repoId: number;
  repoName: string;
  branch: string;
  targetBranch: string;
  mirrorUpdated: boolean;
  localUpdated: boolean;
  reason?: string;
  error?: string;
}

export interface RepoPullStatus {
  repoId: number;
  repoName: string;
  local: boolean;
  branch: string;
  targetBranch: string;
  clean: boolean;
  canPull: boolean;
  reason: string;
}

export interface MergedBranch {
  name: string;
  sha: string;
  author: string;
  email: string;
  subject: string;
  date: string;
}

export interface Repo {
  id: number;
  projectId: number;
  name: string;
  provider: Provider;
  remoteUrl: string;
  ownerRepo: string;
  defaultBranch: string;
  testCommand: string;
}

export type DevMode = 'single_main' | 'main_dev';

export interface ProjectWorkflow {
  ddd: boolean;
  tdd: boolean;
  ubMode: boolean;
  ste: boolean;
  testLoop: boolean;
  maxIterations: number;
}

export interface Project {
  id: number;
  name: string;
  slug: string;
  version?: string;
  pinned: boolean;
  description: string;
  devMode?: DevMode;
  targetBranch: string;
  autoPrOnConfirm: boolean;
  autoDevelop: boolean;
  autoDevelopAgent: string;
  autoDevelopLabels: string[];
  autoDevelopText: boolean;
  autoDevelopAuthors: string[];
  autoDevelopDailyLimit: number;
  automationRules: AutomationRule[];
  pullBranches: string[];
  runnerId?: string;
  workflow?: ProjectWorkflow;
  taskListsEnabled: boolean;
  repos: Repo[];
  createdAt: string;
  updatedAt: string;
}

export interface RemoteAgentCapability {
  name: string;
  available: boolean;
  path?: string;
  error?: string;
}

export interface RemoteRunnerInfo {
  id: string;
  name: string;
  version: string;
  online: boolean;
  connectedAt?: string;
  agents?: RemoteAgentCapability[];
  agentsKnown: boolean;
}

export interface RuleConditions {
  author?: string;
  pattern?: string;
  reviewState?: string;
  branch?: string;
}

export interface RuleAction {
  type: 'merge_pr' | 'set_issue_status' | 'pull_local' | 'notify' | 'create_issue' | 'trigger_run' | 'add_labels';
  status?: string;
  strategy?: 'squash' | 'merge' | 'rebase';
  message?: string;
  agent?: string;
  prompt?: string;
  labels?: string[];
}

export interface AutomationRule {
  id: string;
  name: string;
  enabled: boolean;
  trigger: 'pr_comment' | 'pr_review' | 'branch_push';
  conditions: RuleConditions;
  actions: RuleAction[];
  projectIds?: number[];
}

export interface HookStatus {
  name: string;
  event: string;
  path: string;
  exists: boolean;
  executable: boolean;
  description: string;
}

export interface PluginUIInfo {
  entry: string;
  title: string;
  slots: string[];
}

export interface PluginInfo {
  id: string;
  name: string;
  version: string;
  apiVersion: number;
  description: string;
  author: string;
  events: string[];
  permissions: string[];
  path: string;
  enabled: boolean;
  hasReadme: boolean;
  hasConfig: boolean;
  ui?: PluginUIInfo;
  error?: string;
}

export interface PluginReadme {
  name: string;
  content: string;
  path: string;
}

export interface PluginConfigFile {
  exists: boolean;
  template: boolean;
  content: string;
  path: string;
}

export type IssueStatus = 'todo' | 'running' | 'review' | 'pr_open' | 'done' | 'failed';
export type IssuePriority = 'low' | 'normal' | 'high' | 'urgent';

export const ISSUE_PRIORITIES: { id: IssuePriority; label: string }[] = [
  { id: 'low', label: '低' },
  { id: 'normal', label: '普通' },
  { id: 'high', label: '高' },
  { id: 'urgent', label: '紧急' },
];

export const ISSUE_STATUSES: IssueStatus[] = ['todo', 'running', 'review', 'pr_open', 'done', 'failed'];

export interface Issue {
  id: number;
  projectId: number;
  key: string;
  source: 'local' | 'remote';
  repoId: number | null;
  parentIssueId: number | null;
  remoteNumber: number | null;
  remoteUrl: string;
  title: string;
  body: string;
  labels: string[];
  priority: IssuePriority;
  status: IssueStatus;
  activeRunId: number | null;
  awaiting: boolean;
  prUrl: string;
  prState: string;
  createdAt: string;
  updatedAt: string;
  archivedAt?: string;
  syncError?: string;
}

export interface IssuePRLink {
  id: number;
  issueId: number;
  url: string;
  title: string;
  state: string;
  createdAt: string;
}

export interface IssueEvent {
  id: number;
  issueId: number;
  kind: string;
  actor: string;
  message: string;
  createdAt: string;
}

export interface Attachment {
  id: number;
  issueId: number;
  name: string;
  mime: string;
  size: number;
  url: string;
  createdAt: string;
}

export interface Comment {
  id: number;
  issueId: number;
  author: string;
  body: string;
  remoteId?: string;
  remoteUrl?: string;
  createdAt: string;
}

export type RunStatus =
  | 'queued'
  | 'starting'
  | 'running'
  | 'awaiting_permission'
  | 'completed'
  | 'failed'
  | 'cancelled'
  | 'submitted'
  | 'discarded';

export const ACTIVE_RUN_STATUSES: RunStatus[] = ['queued', 'starting', 'running', 'awaiting_permission'];

export interface Run {
  id: number;
  issueId: number;
  agent: string;
  model: string;
  status: RunStatus;
  branch: string;
  targetBranch: string;
  workdir: string;
  sessionId: string;
  summary: string;
  error: string;
  prUrl: string;
  prState: string;
  changeRecord: string;
  runnerId?: string;
  inputTokens: number;
  outputTokens: number;
  totalTokens: number;
  contextUsed: number;
  contextSize: number;
  costAmount: number;
  costCurrency: string;
  usageCumulativeCost: number;
  usageJson?: string;
  usageUpdatedAt: string | null;
  createdAt: string;
  startedAt: string | null;
  endedAt: string | null;
}

export type RunEventType =
  | 'message'
  | 'thought'
  | 'tool_call'
  | 'tool_call_update'
  | 'plan'
  | 'permission_request'
  | 'permission_resolved'
  | 'status'
  | 'stderr'
  | 'system'
  | 'usage'
  | 'user';

export interface RunEvent {
  id: number;
  runId: number;
  seq: number;
  type: RunEventType;
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  data: any;
  createdAt: string;
}

export type PermissionOptionKind = 'allow_once' | 'allow_always' | 'reject_once' | 'reject_always';

export interface PermissionOption {
  optionId: string;
  name: string;
  kind: PermissionOptionKind;
}

export interface PlanEntry {
  content: string;
  status: string;
  priority: string;
}

export interface Health {
  ok: boolean;
  version: string;
  editorUrlTemplate: string;
}

export interface AgentInfo {
  name: string;
  command: string;
  args: string[];
  env?: Record<string, string>;
  memoryMB: number;
  defaultModel: string;
  models: string[];
  available: boolean;
}

export interface AgentConfigInput {
  command: string;
  args: string[];
  env?: Record<string, string>;
  memoryMB: number;
  defaultModel: string;
  models: string[];
}

export interface ModelOption {
  value: string;
  name: string;
  provider: string;
}

export interface AgentModels {
  agent: string;
  currentModel: string;
  defaultModel: string;
  customModels: string[];
  providers: string[];
  models: ModelOption[];
  probeError?: string;
  warning?: string;
}

export type FileStatus = 'M' | 'A' | 'D' | 'R' | '?';

export interface ChangedFile {
  path: string;
  status: FileStatus;
  additions: number;
  deletions: number;
}

export interface RepoChanges {
  repoId: number;
  repoName: string;
  branch: string;
  worktreePath?: string;
  files: ChangedFile[];
  patch?: string;
}

export interface SubmitResult {
  repoId: number;
  repoName: string;
  branch: string;
  targetBranch: string;
  commit: string;
  prUrl: string;
  changeRecord: string;
  error: string;
}

export interface SubmitRequest {
  mode: 'pr' | 'push' | 'merge_local';
  title?: string;
  body?: string;
  commitMessage?: string;
  targetBranch?: string;
  changeItems?: string[];
  remark?: string;
}

export interface RepoInput {
  name: string;
  provider: Provider;
  remoteUrl: string;
  ownerRepo: string;
  defaultBranch: string;
  testCommand: string;
}

export interface DirEntry {
  name: string;
  path: string;
  isGit: boolean;
}

export interface BrowseResult {
  path: string;
  parent: string;
  isGit: boolean;
  entries: DirEntry[];
}

export interface InspectedRepo {
  path: string;
  name: string;
  provider: Provider;
  remoteUrl: string;
  ownerRepo: string;
  defaultBranch: string;
  testCommand: string;
}

export interface InspectResult {
  path: string;
  suggestedName: string;
  repos: InspectedRepo[];
}

export interface BranchWatch {
  id: number;
  projectId: number;
  repoId: number;
  repoName: string;
  branch: string;
  lastSha: string;
  lastMessage: string;
  lastAuthor: string;
  updatedAt: string;
}

export interface CommitInfo {
  sha: string;
  shortSha: string;
  subject: string;
  author: string;
  authorEmail?: string;
  date: string;
  parents?: string[];
}

export interface Feedback {
  id: number;
  projectId: number;
  issueId?: number;
  runId?: number;
  kind: string;
  payload: Record<string, unknown>;
  actor: string;
  createdAt: string;
}

export interface RepoBlob {
  content: string;
  binary: boolean;
  truncated: boolean;
}

export interface CommitFile {
  status: string;
  path: string;
  oldPath?: string;
  additions: number;
  deletions: number;
}

export interface CommitDetail extends CommitInfo {
  authorEmail: string;
  body: string;
  parents: string[];
  files: CommitFile[];
  patch: string;
  truncated: boolean;
}

export interface Notification {
  id: number;
  kind: 'pr_status' | 'branch_push' | 'run_done' | 'permission' | string;
  title: string;
  body: string;
  link: string;
  meta: string;
  read: boolean;
  createdAt: string;
}

export interface MCPTargetStatus {
  id: string;
  name: string;
  configPath: string;
  detected: boolean;
  installed: boolean;
  transport?: 'stdio' | 'http';
}

export interface MCPStatus {
  binaryPath: string;
  httpUrl: string;
  targets: MCPTargetStatus[];
}

export interface CherryPickRequest {
  repoId: number;
  issueId?: number;
  sourceBranch: string;
  targetBranch: string;
  newBranch?: string;
  shas: string[];
  mode: 'pr' | 'push';
  title?: string;
  changeItems?: string[];
  remark?: string;
}

export interface CherryPickResult {
  issueId: number;
  issueKey: string;
  runId: number;
  branch: string;
  targetBranch: string;
  commit: string;
  prUrl: string;
  changeRecord: string;
}

export interface ProjectPRPage {
  prs: RemotePR[];
  nextCursor?: string;
  mineKnown: boolean;
}

export interface RemotePR {
  number: number;
  title: string;
  body: string;
  state: 'open' | 'merged' | 'closed';
  url: string;
  headBranch: string;
  baseBranch: string;
  author: string;
  mine?: boolean;
  labels: string[];
  createdAt: string;
  updatedAt: string;
  mergedAt?: string;
  repoId: number;
  repoName: string;
  ciState?: 'success' | 'failure' | 'pending' | 'unknown';
  ciPassed?: number;
  ciFailed?: number;
  ciPending?: number;
}

export type WsMessage =
  | { type: 'run_event'; runId: number; issueId: number; event: RunEvent }
  | { type: 'run_updated'; run: Run }
  | { type: 'issue_updated'; issue: Issue }
  | { type: 'notification'; notification: Notification }
  | { type: 'status'; status: SystemStatus }
  | { type: 'heartbeat' };

export interface MonitorLogEntry {
  timestamp: string;
  level: 'INFO' | 'WARN' | 'EVENT' | 'ERROR';
  source: string;
  message: string;
}

export interface MonitorConfig {
  enabled: boolean;
  activeHours: string;
  publicUrl?: string;
  telegramBotToken?: string;
  telegramChatId?: string;
  webhookUrl?: string;
  syncIssues: boolean;
  syncIntervalMin: number;
  autoDevelopIssues: boolean;
  autoFixCIFailures?: boolean;
  notificationRoutes?: Record<string, string[]>;
}

export interface AgentRoles {
  issueReview: string;
  issueDevelop: string;
  prReview: string;
  autoMerge: string;
}

export interface AppSettings {
  autoUpdate: boolean;
  pluginUISandbox: boolean;
  defaultAgent: string;
  agentRoles: AgentRoles;
  globalAutomationRules: AutomationRule[];
}

export interface MonitorStatus {
  running: boolean;
  enabled: boolean;
  activeHours: string;
  telegramConfigured: boolean;
  webhookConfigured: boolean;
  intervalSeconds: number;
  lastCheckTime?: string;
  nextCheckTime?: string;
  lastDurationMs: number;
  watchesCount: number;
  openPRsCount: number;
  watchedBranches: BranchWatch[];
  lastTriggeredWatches: number;
  lastUpdatedPRs: number;
  issueSyncEnabled: boolean;
  issueSyncIntervalMin: number;
  lastIssueSyncTime?: string;
  lastIssueSyncCount: number;
  lastIssueSyncError?: string;
}

export type DocSource = 'github_wiki' | 'local_doc';

export interface DocItem {
  id: string;
  projectId: number;
  repoId: number;
  repoName: string;
  source: DocSource;
  title: string;
  path: string;
  category: string;
  size: number;
  excerpt: string;
  updatedAt: string;
}

export interface DocDetail extends DocItem {
  content: string;
}

export interface ProjectReadme {
  repoId: number;
  repoName: string;
  branch: string;
  path: string;
  title: string;
  content: string;
  size: number;
  truncated: boolean;
  found: boolean;
}

export interface DocSearchResult extends DocItem {
  snippet: string;
  score: number;
}



export interface Job {
  id: number;
  kind: string;
  status: 'queued' | 'running' | 'completed' | 'failed' | 'cancelled';
  repoId: number;
  payload: { branch?: string };
  error?: string;
  createdAt: string;
  startedAt?: string;
  finishedAt?: string;
}

export interface ScheduledTask {
  id: string;
  name: string;
  interval: string;
  intervalSeconds: number;
  detail: string;
  enabled: boolean;
  settings?: 'monitor' | 'settings';
  running: boolean;
  nextRun?: string;
}

export interface SystemStatus {
  version: string;
  goVersion: string;
  os: string;
  arch: string;
  pid: number;
  uptimeSeconds: number;
  goroutines: number;
  autoUpdate: boolean;
  latestUpdate?: string;
  memory: {
    heapAlloc: number;
    heapInuse: number;
    heapObjects: number;
    sys: number;
    nextGC: number;
  };
  cpu: {
    processPercent: number;
    cores: number;
  };
  disk: {
    path: string;
    total: number;
    free: number;
    usedPercent: number;
    dataUsed: number;
    runWorkspaces: number;
    database: number;
    error?: string;
  };
  gc: {
    lastGC: string;
    numGC: number;
    nextGCBytes: number;
    estimatedSec: number;
    pauseTotalMs: number;
  };
  queue: {
    pending: number;
    running: number;
    maxConcurrent: number;
    maxQueued: number;
  };
}

export interface UsageDay {
  date: string;
  runs: number;
  inputTokens: number;
  cachedTokens: number;
  outputTokens: number;
  totalTokens: number;
  costByCurrency: Record<string, number>;
}

export interface UsageReport {
  since: string;
  until: string;
  totals: {
    runs: number;
    inputTokens: number;
    cachedTokens: number;
    outputTokens: number;
    totalTokens: number;
    costByCurrency: Record<string, number>;
  };
  daily: UsageDay[];
  topRuns: Run[];
}

export interface ProjectTodo {
  id: number;
  projectId: number;
  title: string;
  detail: string;
  status: 'open' | 'done';
  sourceIssueId?: number;
  sourceKey: string;
  createdAt: string;
  updatedAt: string;
  completedAt?: string;
}

export interface ProjectTestPlan {
  id: number;
  projectId: number;
  baseTitle: string;
  title: string;
  repeatIndex: number;
  detail: string;
  status: 'open' | 'done';
  sourceIssueId?: number;
  sourceKey: string;
  createdAt: string;
  updatedAt: string;
  completedAt?: string;
}
