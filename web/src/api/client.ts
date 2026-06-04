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

async function request<T>(
  path: string,
  init?: RequestInit,
): Promise<T> {
  const res = await fetch(path, {
    ...init,
    credentials: 'include',
    headers: {
      'Content-Type': 'application/json',
      ...(init?.headers || {}),
    },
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

export interface MVItem {
  database: string;
  name: string;
  target_table?: string;
  source_tables?: string[];
  create_query?: string;
  total_rows: number;
  total_bytes: number;
  owner_email?: string;
  criticality?: string;
  tags?: unknown;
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
}

export interface S3DDLPlan {
  view_sql?: string;
  target_table_sql?: string;
  insert_sql?: string;
  is_view: boolean;
  view_name?: string;
  target_table?: string;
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
