export interface Problem {
  type: string;
  title: string;
  status: number;
  detail?: string;
  instance?: string;
  request_id?: string;
}

export class ApiError extends Error {
  constructor(
    public problem: Problem,
    public status: number,
  ) {
    super(problem.detail || problem.title);
  }
}

async function getCsrfToken(): Promise<string> {
  if (typeof document === 'undefined') return '';
  const match = document.cookie.match(/(?:^|;\s*)sangam_csrf=([^;]*)/);
  return match ? decodeURIComponent(match[1]) : '';
}

async function request<T>(
  path: string,
  init?: RequestInit,
): Promise<T> {
  const method = init?.method?.toUpperCase() ?? 'GET';
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    ...(init?.headers as Record<string, string> | undefined),
  };
  if (method !== 'GET' && method !== 'HEAD' && method !== 'OPTIONS') {
    headers['X-CSRF-Token'] = await getCsrfToken();
  }
  const res = await fetch(path, {
    ...init,
    credentials: 'include',
    headers,
  });
  if (!res.ok) {
    const problem = (await res.json().catch(() => ({
      title: res.statusText,
      status: res.status,
    }))) as Problem;
    throw new ApiError(problem, res.status);
  }
  if (res.status === 204) {
    return undefined as T;
  }
  return res.json() as Promise<T>;
}

export interface User {
  id: string;
  email: string;
  name: string;
  role: string;
  must_change_password: boolean;
}

export interface LoginResponse {
  user: User;
}

export interface LoginDefaults {
  email: string;
  password: string;
}

export interface UserListItem {
  id: string;
  email: string;
  name: string;
  role: string;
  must_change_password: boolean;
  is_active: boolean;
  last_login_at?: string;
  created_at: string;
}

export interface APITokenItem {
  id: string;
  name: string;
  scope: 'read_only' | 'read_write';
  last_used_at?: string;
  expires_at?: string;
  created_at: string;
}

export interface CreateAPITokenResponse {
  token: string;
  item: APITokenItem;
}

export interface SystemInfo {
  version: string;
  build_sha: string;
  build_date: string;
  encryption_key_fingerprint: string;
}

export interface Cluster {
  id?: string;
  name: string;
  configured: boolean;
  is_default?: boolean;
  host: string;
  port: number;
  database: string;
  username: string;
  has_password: boolean;
  secure: boolean;
  version?: string;
  connected: boolean;
}

export type ClusterFormBody = {
  host: string;
  port: number;
  database: string;
  username: string;
  password?: string;
  secure: boolean;
};

export interface ClusterTestResult {
  connected: boolean;
  version?: string;
  message?: string;
}

export interface TableListItem {
  database: string;
  name: string;
  engine: string;
  rows: number;
  bytes: number;
  last_modified: string;
}

export interface TableDetail {
  database: string;
  name: string;
  engine: string;
  rows: number;
  bytes: number;
  order_by?: string;
  partition_by?: string;
  primary_key?: string;
  ttl?: string;
  create_query?: string;
}

export interface ColumnItem {
  name: string;
  type: string;
  default?: string;
  comment?: string;
  nullable: boolean;
}

export const api = {
  loginDefaults: () => request<LoginDefaults>('/api/v1/auth/login-defaults'),

  login: (email: string, password: string) =>
    request<LoginResponse>('/api/v1/auth/login', {
      method: 'POST',
      body: JSON.stringify({ email, password }),
    }),

  logout: () =>
    request<void>('/api/v1/auth/logout', { method: 'POST' }),

  me: () => request<User>('/api/v1/auth/me'),

  changePassword: (new_password: string, confirm_password: string) =>
    request<void>('/api/v1/auth/change-password', {
      method: 'POST',
      body: JSON.stringify({ new_password, confirm_password }),
    }),

  listClusters: () => request<{ items: Cluster[] }>('/api/v1/clusters'),

  getCluster: (name = 'default') =>
    request<Cluster>(`/api/v1/clusters/${encodeURIComponent(name)}`),

  getActiveCluster: () => request<Cluster>('/api/v1/clusters/default'),

  createCluster: (body: ClusterFormBody & { name: string }) =>
    request<Cluster>('/api/v1/clusters', {
      method: 'POST',
      body: JSON.stringify(body),
    }),

  patchCluster: (name: string, body: ClusterFormBody) =>
    request<Cluster>(`/api/v1/clusters/${encodeURIComponent(name)}`, {
      method: 'PATCH',
      body: JSON.stringify(body),
    }),

  deleteCluster: (name: string) =>
    request<void>(`/api/v1/clusters/${encodeURIComponent(name)}`, { method: 'DELETE' }),

  activateCluster: (name: string) =>
    request<Cluster>(`/api/v1/clusters/${encodeURIComponent(name)}/activate`, {
      method: 'POST',
    }),

  testCluster: (name: string, body?: ClusterFormBody) =>
    request<ClusterTestResult>(`/api/v1/clusters/${encodeURIComponent(name)}/test`, {
      method: 'POST',
      body: body ? JSON.stringify(body) : undefined,
    }),

  listTables: (includeSystem = false) =>
    request<{ items: TableListItem[] }>(
      `/api/v1/tables?include_system=${includeSystem}`,
    ),

  getTable: (database: string, table: string) =>
    request<TableDetail>(`/api/v1/tables/${encodeURIComponent(database)}/${encodeURIComponent(table)}`),

  listColumns: (database: string, table: string) =>
    request<{ items: ColumnItem[] }>(
      `/api/v1/tables/${encodeURIComponent(database)}/${encodeURIComponent(table)}/columns`,
    ),

  listUsers: () => request<{ items: UserListItem[] }>('/api/v1/users'),

  createUser: (body: {
    email: string;
    name: string;
    role: string;
    password: string;
  }) =>
    request<UserListItem>('/api/v1/users', {
      method: 'POST',
      body: JSON.stringify(body),
    }),

  patchUser: (
    id: string,
    body: {
      name?: string;
      role?: string;
      is_active?: boolean;
      new_password?: string;
    },
  ) =>
    request<UserListItem>(`/api/v1/users/${encodeURIComponent(id)}`, {
      method: 'PATCH',
      body: JSON.stringify(body),
    }),

  listAPITokens: () => request<{ items: APITokenItem[] }>('/api/v1/api-tokens'),

  createAPIToken: (body: { name: string; scope: 'read_only' | 'read_write'; expires_in_days?: number }) =>
    request<CreateAPITokenResponse>('/api/v1/api-tokens', {
      method: 'POST',
      body: JSON.stringify(body),
    }),

  revokeAPIToken: (id: string) =>
    request<void>(`/api/v1/api-tokens/${encodeURIComponent(id)}`, { method: 'DELETE' }),

  getSystemInfo: () => request<SystemInfo>('/api/v1/settings/system'),

  // ------- Materialized Views -------
  listMVs: () => request<{ items: MVItem[] }>('/api/v1/materialized-views'),
  getMV: (database: string, name: string) =>
    request<MVDetail>(`/api/v1/materialized-views/${encodeURIComponent(database)}/${encodeURIComponent(name)}`),
  createMV: (body: CreateMVBody) =>
    request<{ database: string; name: string }>('/api/v1/materialized-views', {
      method: 'POST',
      body: JSON.stringify(body),
    }),
  deleteMV: (database: string, name: string) =>
    request<void>(`/api/v1/materialized-views/${encodeURIComponent(database)}/${encodeURIComponent(name)}`, {
      method: 'DELETE',
    }),
  startMVBackfill: (database: string, name: string, body: { from_time?: string; to_time?: string; time_col?: string }) =>
    request<{ run_id: string }>(`/api/v1/materialized-views/${encodeURIComponent(database)}/${encodeURIComponent(name)}/backfill`, {
      method: 'POST',
      body: JSON.stringify(body),
    }),
  listMVBackfillRuns: (database: string, name: string) =>
    request<{ items: MVBackfillRun[] }>(`/api/v1/materialized-views/${encodeURIComponent(database)}/${encodeURIComponent(name)}/backfill-runs`),
  mvLineage: () => request<{ edges: LineageEdge[] }>('/api/v1/materialized-views/lineage'),

  // ------- Workflows -------
  listWorkflows: () => request<{ items: Workflow[] }>('/api/v1/workflows'),
  getWorkflow: (id: string) => request<Workflow>(`/api/v1/workflows/${id}`),
  createWorkflow: (body: WorkflowBody) =>
    request<Workflow>('/api/v1/workflows', { method: 'POST', body: JSON.stringify(body) }),
  updateWorkflow: (id: string, body: WorkflowBody) =>
    request<Workflow>(`/api/v1/workflows/${id}`, { method: 'PUT', body: JSON.stringify(body) }),
  deleteWorkflow: (id: string) =>
    request<void>(`/api/v1/workflows/${id}`, { method: 'DELETE' }),
  triggerWorkflow: (id: string) =>
    request<{ run_id: string }>(`/api/v1/workflows/${id}/trigger`, { method: 'POST' }),
  pauseWorkflow: (id: string) =>
    request<void>(`/api/v1/workflows/${id}/pause`, { method: 'POST' }),
  resumeWorkflow: (id: string) =>
    request<void>(`/api/v1/workflows/${id}/resume`, { method: 'POST' }),
  listWorkflowRuns: (id: string) =>
    request<{ items: WorkflowRun[] }>(`/api/v1/workflows/${id}/runs`),
  getWorkflowRun: (id: string, runId: string) =>
    request<WorkflowRun>(`/api/v1/workflows/${id}/runs/${runId}`),
  listWorkflowSteps: (id: string, runId: string) =>
    request<{ items: WorkflowStepRun[] }>(`/api/v1/workflows/${id}/runs/${runId}/steps`),
  workflowRunLogs: (id: string, runId: string) =>
    request<{ items: StepLogLine[] }>(`/api/v1/workflows/${id}/runs/${runId}/logs`),

  // ------- Pipelines -------
  listPipelines: (sourceKind?: string) =>
    request<{ items: Pipeline[] }>(`/api/v1/pipelines${sourceKind ? `?source_kind=${sourceKind}` : ''}`),
  getPipeline: (id: string) => request<Pipeline>(`/api/v1/pipelines/${id}`),
  getPipelineHealth: (id: string) => request<PipelineHealth>(`/api/v1/pipelines/${id}/health`),
  createKafkaPipeline: (body: KafkaPipelineBody) =>
    request<{ pipeline: Pipeline; plan: KafkaDDLPlan }>('/api/v1/pipelines/kafka', {
      method: 'POST',
      body: JSON.stringify(body),
    }),
  createS3Pipeline: (body: S3PipelineBody) =>
    request<{ pipeline: Pipeline; plan: S3DDLPlan }>('/api/v1/pipelines/s3', {
      method: 'POST',
      body: JSON.stringify(body),
    }),
  pausePipeline: (id: string) =>
    request<void>(`/api/v1/pipelines/${id}/pause`, { method: 'POST' }),
  resumePipeline: (id: string) =>
    request<void>(`/api/v1/pipelines/${id}/resume`, { method: 'POST' }),
  deletePipeline: (id: string) =>
    request<void>(`/api/v1/pipelines/${id}`, { method: 'DELETE' }),
  discoverKafkaPipelines: () =>
    request<{ items: DiscoveredKafkaPipeline[] }>('/api/v1/pipelines/kafka/discover'),
  importKafkaPipelines: (body: { items: KafkaImportItem[] }) =>
    request<{ items: Pipeline[] }>('/api/v1/pipelines/kafka/import', {
      method: 'POST',
      body: JSON.stringify(body),
    }),
  getPipelineObjects: (id: string) =>
    request<PipelineObjectsResponse>(`/api/v1/pipelines/${id}/objects`),
  getPipelineDLQ: (id: string, params?: { limit?: number; cursor?: string }) => {
    const q = new URLSearchParams();
    if (params?.limit) q.set('limit', String(params.limit));
    if (params?.cursor) q.set('cursor', params.cursor);
    const qs = q.toString();
    return request<{ items: PipelineDLQRow[]; next_cursor?: string }>(
      `/api/v1/pipelines/${id}/dlq${qs ? `?${qs}` : ''}`,
    );
  },
  getPipelineDrift: (id: string, params?: { limit?: number; cursor?: string }) => {
    const q = new URLSearchParams();
    if (params?.limit) q.set('limit', String(params.limit));
    if (params?.cursor) q.set('cursor', params.cursor);
    const qs = q.toString();
    return request<{ items: PipelineDriftEvent[]; next_cursor?: string }>(
      `/api/v1/pipelines/${id}/drift${qs ? `?${qs}` : ''}`,
    );
  },
  getPipelineFiles: (id: string, params?: { limit?: number; cursor?: string }) => {
    const q = new URLSearchParams();
    if (params?.limit) q.set('limit', String(params.limit));
    if (params?.cursor) q.set('cursor', params.cursor);
    const qs = q.toString();
    return request<{ items: PipelineS3File[]; next_cursor?: string }>(
      `/api/v1/pipelines/${id}/files${qs ? `?${qs}` : ''}`,
    );
  },
  resampleKafkaPipeline: (id: string) =>
    request<void>(`/api/v1/pipelines/${id}/resample`, { method: 'POST' }),
  refreshPipeline: (id: string) =>
    request<void>(`/api/v1/pipelines/${id}/refresh`, { method: 'POST' }),

  // ------- Kafka brokers -------
  listKafkaBrokers: () => request<{ items: KafkaBroker[] }>('/api/v1/kafka-brokers'),
  createKafkaBroker: (body: { name: string; bootstrap_servers: string }) =>
    request<KafkaBroker>('/api/v1/kafka-brokers', { method: 'POST', body: JSON.stringify(body) }),
  deleteKafkaBroker: (id: string) =>
    request<void>(`/api/v1/kafka-brokers/${id}`, { method: 'DELETE' }),
  listKafkaTopics: (id: string) =>
    request<{ items: string[] }>(`/api/v1/kafka-brokers/${id}/topics`),
  sampleKafkaTopic: (id: string, topic: string, maxMessages = 20) =>
    request<KafkaSampleResult>(`/api/v1/kafka-brokers/${id}/sample`, {
      method: 'POST',
      body: JSON.stringify({ topic, max_messages: maxMessages }),
    }),

  // ------- S3 buckets -------
  listS3Buckets: () => request<{ items: S3Bucket[] }>('/api/v1/s3-buckets'),
  createS3Bucket: (body: CreateS3BucketBody) =>
    request<S3Bucket>('/api/v1/s3-buckets', { method: 'POST', body: JSON.stringify(body) }),
  deleteS3Bucket: (id: string) =>
    request<void>(`/api/v1/s3-buckets/${id}`, { method: 'DELETE' }),
  previewS3Pattern: (id: string, body: S3PreviewBody) =>
    request<S3PreviewResult>(`/api/v1/s3-buckets/${id}/preview`, {
      method: 'POST',
      body: JSON.stringify(body),
    }),

  // ------- Google Sheets connections -------
  listGoogleSheetsConnections: () =>
    request<{ items: GoogleSheetsConnection[] }>('/api/v1/google-sheets-connections'),
  createGoogleSheetsConnection: (body: { name: string; service_account_json: string }) =>
    request<GoogleSheetsConnection>('/api/v1/google-sheets-connections', {
      method: 'POST',
      body: JSON.stringify(body),
    }),
  deleteGoogleSheetsConnection: (id: string) =>
    request<void>(`/api/v1/google-sheets-connections/${id}`, { method: 'DELETE' }),
  previewGoogleSheet: (
    id: string,
    body: { spreadsheet_id: string; sheet_name?: string; range?: string },
  ) =>
    request<GSheetPreviewResult>(`/api/v1/google-sheets-connections/${id}/preview`, {
      method: 'POST',
      body: JSON.stringify(body),
    }),
  listGoogleSheetTabs: (id: string, body: { spreadsheet_id: string }) =>
    request<{ items: string[]; spreadsheet_id: string }>(
      `/api/v1/google-sheets-connections/${id}/sheets`,
      { method: 'POST', body: JSON.stringify(body) },
    ),
  createGSheetPipeline: (body: GSheetPipelineBody) =>
    request<{ pipeline: Pipeline; plan: GSheetDDLPlan }>('/api/v1/pipelines/gsheet', {
      method: 'POST',
      body: JSON.stringify(body),
    }),
  refreshGSheetPipeline: (id: string) =>
    request<void>(`/api/v1/pipelines/${id}/refresh`, { method: 'POST' }),

  // ------- Queries -------
  slowQueries: () => request<{ items: SlowQueryRow[] }>('/api/v1/queries/slow'),
  explain: (sql: string, mode: 'PLAN' | 'PIPELINE' | 'SYNTAX' | 'ESTIMATE' = 'PLAN') =>
    request<{ mode: string; rows: Record<string, unknown>[] }>('/api/v1/queries/explain', {
      method: 'POST',
      body: JSON.stringify({ sql, mode }),
    }),

  // ------- Optimizer -------
  listFindings: (status?: string) =>
    request<{ items: OptimizerFinding[] }>(`/api/v1/optimizer/findings${status ? `?status=${status}` : ''}`),
  listOptimizerScans: () =>
    request<{ items: OptimizerScan[] }>('/api/v1/optimizer/scans'),
  startOptimizerScan: () =>
    request<{ scan_id: string }>('/api/v1/optimizer/scan', { method: 'POST' }),
  applyFinding: (id: string) =>
    request<void>(`/api/v1/optimizer/findings/${id}/apply`, { method: 'POST' }),
  dismissFinding: (id: string) =>
    request<void>(`/api/v1/optimizer/findings/${id}/dismiss`, { method: 'POST' }),
  hotQueries: () => request<{ items: HotQueryRow[] }>('/api/v1/optimizer/queries/hot'),
  analyzeTables: (tables: TableRef[]) =>
    request<{ profiles: TableProfile[]; findings: OptimizerFinding[] }>('/api/v1/optimizer/tables/analyze', {
      method: 'POST',
      body: JSON.stringify({ tables }),
    }),
  listDiskSnapshots: () =>
    request<{ items: DiskSnapshot[] }>('/api/v1/optimizer/disks'),
  startDiskScan: () =>
    request<{ status: string }>('/api/v1/optimizer/disks/scan', { method: 'POST' }),
  diskSnapshotHistory: (disk: string) =>
    request<{ items: DiskSnapshot[] }>(`/api/v1/optimizer/disks/history?disk=${encodeURIComponent(disk)}`),

  // ------- Audit -------
  listAudit: (filters: AuditFilters = {}) => {
    const qs = new URLSearchParams();
    if (filters.actor) qs.set('actor', filters.actor);
    if (filters.action) qs.set('action', filters.action);
    if (filters.resource_kind) qs.set('resource_kind', filters.resource_kind);
    if (filters.from) qs.set('from', filters.from);
    if (filters.to) qs.set('to', filters.to);
    const q = qs.toString();
    return request<{ items: AuditEvent[] }>(`/api/v1/audit-log${q ? `?${q}` : ''}`);
  },
};

// ------- Types for new domains -------

export interface MVHealth {
  status: string;
  lag_seconds?: number | null;
  checked_at: string;
  error?: string;
}

export interface MVRefreshStatus {
  status: string;
  last_success_time?: string | null;
  last_success_duration_ms?: number | null;
  last_refresh_time?: string | null;
  next_refresh_time?: string | null;
  last_refresh_replica?: string;
  exception?: string;
  retry?: number;
  progress?: number | null;
  read_rows?: number | null;
  read_bytes?: number | null;
  total_rows?: number | null;
  written_rows?: number | null;
  written_bytes?: number | null;
}

export interface MVItem {
  database: string;
  name: string;
  kind: 'incremental' | 'refreshable';
  target_table?: string;
  source_tables?: string[];
  select_query?: string;
  create_query?: string;
  total_rows: number;
  total_bytes: number;
  owner_email?: string;
  criticality?: string;
  tags?: unknown;
  refresh?: MVRefreshStatus | null;
  health?: MVHealth | null;
}

export interface MVBackfillRun {
  ID: string;
  Database: string;
  MVName: string;
  Status: string;
  RowsProcessed: number;
  StartedAt?: string | null;
  CompletedAt?: string | null;
  TriggeredBy?: string;
  CreatedAt: string;
}

export interface MVDetail {
  mv: MVItem;
  health_history: unknown[];
  backfill_runs: MVBackfillRun[];
}

export interface CreateMVBody {
  database: string;
  name: string;
  target_table: string;
  target_engine?: string;
  order_by?: string;
  partition_expr?: string;
  select: string;
  create_target?: boolean;
}

export interface LineageEdge {
  from_database: string;
  from_table: string;
  to_database: string;
  to_table: string;
}

export interface Workflow {
  ID: string;
  Name: string;
  Description: string;
  YAMLDefinition: string;
  CronSchedule: string;
  Timezone: string;
  IsPaused: boolean;
  CreatedBy: string;
  LastTriggeredAt?: string | null;
  CreatedAt: string;
  UpdatedAt: string;
}

export interface WorkflowBody {
  name: string;
  description?: string;
  yaml_definition: string;
  cron_schedule?: string;
  timezone?: string;
  is_paused?: boolean;
}

export interface WorkflowRun {
  ID: string;
  WorkflowID: string;
  TriggeredBy: string;
  StartedAt: string;
  CompletedAt?: string | null;
  Status: string;
  TotalSteps: number;
  SucceededSteps: number;
  FailedSteps: number;
  Error?: string;
}

export interface WorkflowStepRun {
  ID: string;
  RunID: string;
  StepID: string;
  Status: string;
  AttemptNumber: number;
  StartedAt?: string | null;
  CompletedAt?: string | null;
  Error?: string;
  ClickhouseQueryID?: string;
}

export interface StepLogLine {
  Seq: number;
  LoggedAt: string;
  Level: string;
  Message: string;
}

export interface Pipeline {
  id: string;
  name: string;
  source_kind: string;
  source_config: unknown;
  target_database: string;
  target_table: string;
  kafka_engine_table?: string;
  mv_name?: string;
  mode: string;
  is_paused: boolean;
  created_by?: string;
}

export interface PipelineHealth {
  status: 'healthy' | 'lagging' | 'paused' | 'stalled' | 'unknown' | 'error';
  checked_at: string;
  target_rows?: number;
  target_bytes?: number;
  messages_read?: number;
  consumer_active?: boolean;
  last_activity_at?: string;
  last_synced_at?: string;
  error?: string;
  details?: Record<string, unknown>;
}

export interface PipelineDLQRow {
  event_time: string;
  topic: string;
  partition: number;
  offset: number;
  error: string;
  raw_message: string;
}

export interface PipelineDriftEvent {
  id: string;
  detected_at: string;
  change_kind: string;
  field_path: string;
  old_type?: string;
  new_type?: string;
  resolution: string;
}

export interface PipelineS3File {
  id: string;
  s3_key: string;
  s3_etag?: string;
  last_modified?: string;
  size_bytes: number;
  ingested_at?: string;
  rows_ingested: number;
}

export interface DiscoveredKafkaPipeline {
  name: string;
  kafka_engine_db: string;
  kafka_engine_table: string;
  mv_database: string;
  mv_name: string;
  mv_qualified: string;
  target_database: string;
  target_table: string;
  topic?: string;
  bootstrap_servers?: string;
  consumer_group?: string;
  already_registered: boolean;
  registered_pipeline_id?: string;
}

export interface KafkaImportItem {
  name: string;
  kafka_engine_db: string;
  kafka_engine_table: string;
  mv_database: string;
  mv_name: string;
  target_database: string;
  target_table: string;
  topic?: string;
  bootstrap_servers?: string;
  consumer_group?: string;
}

export interface PipelineCHObject {
  database: string;
  name: string;
  engine: string;
  rows: number;
  bytes: number;
  order_by?: string;
  partition_by?: string;
  primary_key?: string;
  create_query?: string;
  columns: { name: string; type: string; default?: string; comment?: string; nullable: boolean }[];
}

export interface PipelineObjectsResponse {
  kafka_engine?: PipelineCHObject;
  materialized_view?: PipelineCHObject;
  target_table?: PipelineCHObject;
}

export interface KafkaInferredField {
  name: string;
  type: string;
  nullable: boolean;
  sample?: unknown;
}

export interface KafkaSampleResult {
  topic: string;
  messages: Record<string, unknown>[];
  schema: KafkaInferredField[];
  json_mode: boolean;
}

export interface KafkaPipelineBody {
  pipeline_name: string;
  bootstrap_servers: string;
  topic: string;
  consumer_group?: string;
  kafka_engine_db?: string;
  mv_db?: string;
  target_database: string;
  target_table: string;
  schema: KafkaInferredField[];
  json_mode: boolean;
  order_by?: string;
  event_time_column?: string;
  event_time_default?: string;
  use_replacing?: boolean;
  partition_by?: string;
  engine_settings?: Record<string, string>;
}

export interface KafkaDDLPlan {
  kafka_engine_sql: string;
  target_table_sql: string;
  materialized_view_sql: string;
  kafka_engine_table: string;
  mv_name: string;
  target_table: string;
}

export interface KafkaBroker {
  id: string;
  name: string;
  bootstrap_servers: string;
  tls_enabled?: boolean;
}

export interface S3Bucket {
  id: string;
  name: string;
  endpoint: string;
  region: string;
  bucket: string;
  has_key: boolean;
}

export interface CreateS3BucketBody {
  name: string;
  endpoint?: string;
  region?: string;
  bucket: string;
  access_key_id?: string;
  secret_access_key?: string;
}

export interface S3PreviewBody {
  path: string;
  format?: string;
  access_key_id?: string;
  secret_access_key?: string;
  structure_hint?: string;
  with_sample?: boolean;
}

export interface S3InferredColumn {
  Name: string;
  Type: string;
  DefaultKind: string;
  DefaultExpr: string;
  Comment: string;
}

export interface S3PreviewResult {
  format: string;
  columns: S3InferredColumn[];
  preview?: Record<string, unknown>[];
  path: string;
  is_view: boolean;
  json_mode: boolean;
}

export interface S3PipelineBody {
  pipeline_name: string;
  path: string;
  access_key_id?: string;
  secret_access_key?: string;
  format?: string;
  structure_hint?: string;
  mode: 'view' | 'sink';
  view_db?: string;
  sink_db?: string;
  target_table?: string;
  order_by?: string;
  partition_expr?: string;
  schema?: S3InferredColumn[];
  json_mode?: boolean;
  upsert_strategy?: 'append-only' | 'replace-by-pk' | 'replace-by-date-range';
  refresh_interval_min?: number;
}

export interface S3DDLPlan {
  view_sql?: string;
  target_table_sql?: string;
  insert_sql?: string;
  is_view: boolean;
  view_name?: string;
  target_table?: string;
}

export interface GoogleSheetsConnection {
  id: string;
  name: string;
  service_account_email: string;
  has_credentials: boolean;
}

export interface GSheetPreviewResult {
  spreadsheet_id: string;
  sheet_name: string;
  range: string;
  columns: S3InferredColumn[];
  preview: Record<string, string>[];
  row_count: number;
}

export interface GSheetPipelineBody {
  pipeline_name: string;
  connection_id: string;
  spreadsheet_id: string;
  sheet_name: string;
  range?: string;
  target_database: string;
  target_table: string;
  stage_database?: string;
  order_by?: string;
  schema: S3InferredColumn[];
  refresh_interval_min?: number;
}

export interface GSheetDDLPlan {
  target_table_sql: string;
  stage_table_sql: string;
  target_table: string;
  stage_table: string;
}

export interface SlowQueryRow {
  query_pattern: string;
  executions: number;
  avg_seconds: number;
  max_seconds: number;
  read_rows: number;
  read_bytes: number;
  user: string;
  last_seen: string;
}

export interface HotQueryRow {
  query_hash: string;
  query_pattern: string;
  example_query: string;
  executions: number;
  avg_memory: number;
  max_memory: number;
  avg_duration_ms: number;
  max_duration_ms: number;
  read_rows: number;
  read_bytes: number;
  avg_cpu_micros: number;
  max_cpu_micros: number;
  last_seen: string;
  user: string;
  severity: string;
}

export interface TableRef {
  database: string;
  table: string;
}

export interface ColumnProfile {
  name: string;
  type: string;
  nullable: boolean;
  null_percent?: number;
  distinct_count?: number;
  sampled_row_count?: number;
  low_cardinality_candidate: boolean;
  nullable_unused: boolean;
  compressed_bytes?: number;
}

export interface TableProfile {
  database: string;
  table: string;
  engine?: string;
  row_count: number;
  bytes_on_disk: number;
  last_modified?: string;
  metadata_modified?: string;
  queries_per_day: number;
  columns: ColumnProfile[];
  error?: string;
}

export interface OptimizerFinding {
  ID: string;
  ScanID: string;
  Database: string;
  Table: string;
  Column: string;
  CheckName: string;
  Severity: string;
  Description: string;
  SuggestedAlterSQL: string;
  Status: string;
  DismissedBy?: string;
  AppliedBy?: string;
  CreatedAt: string;
}

export interface OptimizerScan {
  ID: string;
  StartedAt: string;
  CompletedAt?: string | null;
  Status: string;
  FindingsCount: number;
  Error?: string;
  TriggeredBy?: string;
}

export interface DiskTableUsage {
  database: string;
  table: string;
  bytes_on_disk: number;
  rows: number;
  read_bytes_24h: number;
}

export interface DiskSnapshot {
  ID: string;
  CapturedAt: string;
  DiskName: string;
  DiskType: string;
  DiskPath: string;
  IsRemote: boolean;
  TotalSpace: number;
  FreeSpace: number;
  UsedBytes: number;
  ReadBytes24h: number;
  Tables: DiskTableUsage[];
  TriggeredBy: string;
  ScanKind: string;
}

export interface AuditFilters {
  actor?: string;
  action?: string;
  resource_kind?: string;
  from?: string;
  to?: string;
}

export interface AuditEvent {
  ID: string;
  ActorEmail: string;
  ActorKind: string;
  Action: string;
  ResourceKind: string;
  ResourceID: string;
  BeforeState?: unknown;
  AfterState?: unknown;
  RequestID?: string;
  OccurredAt: string;
}
