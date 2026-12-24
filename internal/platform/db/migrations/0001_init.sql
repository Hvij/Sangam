create table users (
    id uuid primary key default uuidv7(),
    email text not null,
    name text not null default '',
    password_hash text not null,
    created_at timestamptz not null default now(),
    last_login_at timestamptz
);
create unique index users_email on users (lower(email));

create table sessions (
    token_hash bytea primary key,
    user_id uuid not null references users on delete cascade,
    created_at timestamptz not null default now(),
    expires_at timestamptz not null
);
create index sessions_user on sessions (user_id);

create table workspaces (
    id uuid primary key default uuidv7(),
    name text not null,
    check_interval_seconds int not null default 60 check (check_interval_seconds between 15 and 3600),
    history_days int not null default 30 check (history_days between 1 and 365),
    created_at timestamptz not null default now()
);

create table members (
    workspace_id uuid not null references workspaces on delete cascade,
    user_id uuid not null references users on delete cascade,
    role text not null check (role in ('owner', 'admin', 'editor', 'viewer')),
    created_at timestamptz not null default now(),
    primary key (workspace_id, user_id)
);
create index members_user on members (user_id);

create table invites (
    id uuid primary key default uuidv7(),
    workspace_id uuid not null references workspaces on delete cascade,
    email text not null,
    role text not null check (role in ('owner', 'admin', 'editor', 'viewer')),
    token_hash bytea not null unique,
    invited_by text not null,
    inviter_id uuid not null references users on delete cascade,
    created_at timestamptz not null default now(),
    expires_at timestamptz not null
);
create unique index invites_email on invites (workspace_id, lower(email));

create table api_tokens (
    id uuid primary key default uuidv7(),
    workspace_id uuid not null references workspaces on delete cascade,
    name text not null,
    role text not null check (role in ('admin', 'editor', 'viewer')),
    allow_sql boolean not null default false,
    token_hash bytea not null unique,
    hint text not null,
    created_by text not null,
    creator_id uuid not null references users on delete cascade,
    created_at timestamptz not null default now(),
    expires_at timestamptz,
    last_used_at timestamptz
);
create index api_tokens_workspace on api_tokens (workspace_id);

create table audit_log (
    id bigint generated always as identity primary key,
    workspace_id uuid not null references workspaces on delete cascade,
    at timestamptz not null default now(),
    actor text not null,
    via text not null,
    action text not null,
    target text not null default '',
    ip text not null default ''
);
create index audit_log_workspace on audit_log (workspace_id, id desc);

create table clusters (
    id uuid primary key default uuidv7(),
    workspace_id uuid not null references workspaces on delete cascade,
    name text not null,
    host text not null,
    port int not null check (port between 1 and 65535),
    protocol text not null check (protocol in ('native', 'http')),
    tls boolean not null default false,
    tls_skip_verify boolean not null default false,
    username text not null,
    password bytea not null,
    cluster_name text not null default '',
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),
    unique (workspace_id, name)
);

create table sources (
    id uuid primary key default uuidv7(),
    workspace_id uuid not null references workspaces on delete cascade,
    name text not null,
    kind text not null,
    config jsonb not null default '{}',
    secrets bytea not null,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),
    unique (workspace_id, name)
);

-- ClickHouse tables that pull data in by themselves, found by discovery.
create table pipelines (
    id uuid primary key default uuidv7(),
    workspace_id uuid not null references workspaces on delete cascade,
    cluster_id uuid not null references clusters on delete cascade,
    database text not null,
    name text not null,
    engine text not null,
    created_at timestamptz not null default now(),
    last_seen_at timestamptz not null default now(),
    unique (cluster_id, database, name)
);

create table health_latest (
    subject_id uuid primary key,
    subject_kind text not null,
    workspace_id uuid not null references workspaces on delete cascade,
    at timestamptz not null,
    status text not null,
    score int not null,
    checks jsonb not null,
    tables jsonb not null default '[]'
);
create index health_latest_workspace on health_latest (workspace_id);

create table health_history (
    subject_id uuid not null,
    workspace_id uuid not null references workspaces on delete cascade,
    at timestamptz not null,
    status text not null,
    score int not null,
    primary key (subject_id, at)
);

create table issues (
    id uuid primary key default uuidv7(),
    workspace_id uuid not null references workspaces on delete cascade,
    subject_id uuid not null,
    subject_kind text not null,
    subject_name text not null,
    check_key text not null,
    severity text not null check (severity in ('warn', 'crit')),
    title text not null,
    detail text not null,
    hint text not null default '',
    seen int not null default 1,
    opened_at timestamptz not null default now(),
    last_seen_at timestamptz not null default now(),
    notified_at timestamptz,
    notified_severity text, -- the worst severity people were told about
    resolved_at timestamptz
);
create unique index issues_open on issues (subject_id, check_key) where resolved_at is null;
create index issues_workspace on issues (workspace_id, opened_at desc);

create table channels (
    id uuid primary key default uuidv7(),
    workspace_id uuid not null references workspaces on delete cascade,
    name text not null,
    kind text not null check (kind in ('slack', 'webhook')),
    url bytea not null,
    min_severity text not null default 'warn' check (min_severity in ('warn', 'crit')),
    enabled boolean not null default true,
    last_sent_at timestamptz,
    last_error text not null default '',
    created_at timestamptz not null default now(),
    unique (workspace_id, name)
);

-- Alerts waiting to be sent. Written with the issue, so none is lost.
create table deliveries (
    id uuid primary key default uuidv7(),
    channel_id uuid not null references channels on delete cascade,
    issue jsonb not null,
    attempts int not null default 0,
    next_at timestamptz not null default now()
);
create index deliveries_next on deliveries (next_at);
