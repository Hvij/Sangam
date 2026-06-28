import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { api, type DiskSnapshot, type HotQueryRow, type OptimizerFinding, type TableProfile } from '@/api/client';
import { PageHead } from '@/components/sangam/PageHead';
import { Btn } from '@/components/sangam/Btn';
import { Pill } from '@/components/sangam/Pill';
import { EmptyState } from '@/components/EmptyState';
import { ErrorState } from '@/components/ErrorState';

type Tab = 'findings' | 'hot' | 'tables' | 'disks';

export function OptimizerPage() {
  const qc = useQueryClient();
  const [tab, setTab] = useState<Tab>('findings');
  const [status, setStatus] = useState('open');
  const [tableInput, setTableInput] = useState('');
  const [tableProfiles, setTableProfiles] = useState<TableProfile[] | null>(null);
  const [tableFindings, setTableFindings] = useState<OptimizerFinding[]>([]);
  const findings = useQuery({
    queryKey: ['findings', status],
    queryFn: () => api.listFindings(status),
    enabled: tab === 'findings',
  });
  const hotQueries = useQuery({
    queryKey: ['hot-queries'],
    queryFn: () => api.hotQueries(),
    enabled: tab === 'hot',
  });
  const diskSnapshots = useQuery({
    queryKey: ['disk-snapshots'],
    queryFn: () => api.listDiskSnapshots(),
    enabled: tab === 'disks',
  });
  const scans = useQuery({ queryKey: ['scans'], queryFn: () => api.listOptimizerScans() });

  const start = useMutation({
    mutationFn: () => api.startOptimizerScan(),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['scans'] });
      qc.invalidateQueries({ queryKey: ['findings'] });
      qc.invalidateQueries({ queryKey: ['hot-queries'] });
    },
  });
  const diskScan = useMutation({
    mutationFn: () => api.startDiskScan(),
    onSuccess: () => {
      setTimeout(() => qc.invalidateQueries({ queryKey: ['disk-snapshots'] }), 2000);
    },
  });
  const analyzeTables = useMutation({
    mutationFn: (tables: { database: string; table: string }[]) => api.analyzeTables(tables),
    onSuccess: (data) => {
      setTableProfiles(data.profiles);
      setTableFindings(data.findings ?? []);
    },
  });
  const apply = useMutation({
    mutationFn: (id: string) => api.applyFinding(id),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['findings'] }),
  });
  const dismiss = useMutation({
    mutationFn: (id: string) => api.dismissFinding(id),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['findings'] }),
  });

  return (
    <div>
      <PageHead
        title="Optimizer"
        desc="Deterministic probes over system.parts, system.columns, and query_log. Apply suggested ALTERs in one click."
        actions={
          tab === 'disks' ? (
            <Btn variant="primary" onClick={() => diskScan.mutate()} disabled={diskScan.isPending}>
              {diskScan.isPending ? 'Scanning…' : 'Scan disks'}
            </Btn>
          ) : tab === 'tables' ? null : (
            <Btn variant="primary" onClick={() => start.mutate()}>Run scan</Btn>
          )
        }
      />

      {tab === 'findings' && (
        <div className="sg-card" style={{ padding: 14, marginBottom: 16 }}>
          <h3>Recent scans</h3>
          {!scans.data?.items?.length ? (
            <p style={{ color: 'var(--text-muted)' }}>No scans yet.</p>
          ) : (
            <div style={{ display: 'flex', gap: 12, flexWrap: 'wrap' }}>
              {scans.data.items.map((s) => (
                <div key={s.ID} className="sg-card" style={{ padding: 10, minWidth: 200 }}>
                  <Pill kind={s.Status === 'succeeded' ? 'success' : s.Status === 'failed' ? 'danger' : 'info'} label={s.Status} />
                  <div style={{ marginTop: 6, fontSize: 13 }}>
                    <div>{s.StartedAt}</div>
                    <div style={{ color: 'var(--text-muted)' }}>{s.FindingsCount} findings · by {s.TriggeredBy}</div>
                  </div>
                </div>
              ))}
            </div>
          )}
        </div>
      )}

      <div style={{ display: 'flex', gap: 8, marginBottom: 12 }}>
        {([
          ['findings', 'Findings'],
          ['hot', 'Hot Queries'],
          ['tables', 'Table Analysis'],
          ['disks', 'Disk Monitor'],
        ] as const).map(([t, label]) => (
          <button key={t} onClick={() => setTab(t)}
            style={{
              padding: '6px 12px', borderRadius: 999, border: '1px solid var(--border-subtle)',
              background: tab === t ? 'var(--accent-primary)' : 'var(--bg-surface)',
              color: tab === t ? 'white' : 'var(--text-default)', cursor: 'pointer', fontSize: 13,
            }}>{label}</button>
        ))}
      </div>

      {tab === 'findings' ? (
        <>
          <div style={{ display: 'flex', gap: 8, marginBottom: 12 }}>
            {(['open', 'applied', 'dismissed'] as const).map((s) => (
              <button key={s} onClick={() => setStatus(s)}
                style={{
                  padding: '6px 12px', borderRadius: 999, border: '1px solid var(--border-subtle)',
                  background: status === s ? 'var(--accent-primary)' : 'var(--bg-surface)',
                  color: status === s ? 'white' : 'var(--text-default)', cursor: 'pointer', fontSize: 13,
                }}>{s}</button>
            ))}
          </div>

          {findings.isLoading ? null : findings.error ? (
            <ErrorState title="Failed to load findings" detail={(findings.error as Error).message} />
          ) : !findings.data?.items?.length ? (
            <EmptyState title="No findings" description={`No ${status} findings yet. Run a scan to populate.`} />
          ) : (
            <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
              {findings.data.items.map((f) => (
                <FindingCard key={f.ID} f={f} onApply={() => apply.mutate(f.ID)} onDismiss={() => dismiss.mutate(f.ID)} />
              ))}
            </div>
          )}
        </>
      ) : tab === 'hot' ? (
        hotQueries.isLoading ? null : hotQueries.error ? (
          <ErrorState title="Failed to load hot queries" detail={(hotQueries.error as Error).message} />
        ) : !hotQueries.data?.items?.length ? (
          <EmptyState title="No hot queries" description="No high-resource queries in the last 24 hours." />
        ) : (
          <HotQueriesTable items={hotQueries.data.items} />
        )
      ) : tab === 'tables' ? (
        <TableAnalysisPanel
          input={tableInput}
          onInputChange={setTableInput}
          onAnalyze={() => {
            const tables = parseTableRefs(tableInput);
            if (tables.length > 0) analyzeTables.mutate(tables);
          }}
          loading={analyzeTables.isPending}
          error={analyzeTables.error as Error | null}
          profiles={tableProfiles}
          findings={tableFindings}
        />
      ) : diskSnapshots.isLoading ? null : diskSnapshots.error ? (
        <ErrorState title="Failed to load disk snapshots" detail={(diskSnapshots.error as Error).message} />
      ) : !diskSnapshots.data?.items?.length ? (
        <EmptyState title="No disk snapshots" description="Run a disk scan to capture capacity and read activity." />
      ) : (
        <DiskMonitorPanel items={diskSnapshots.data.items} />
      )}
    </div>
  );
}

function parseTableRefs(input: string): { database: string; table: string }[] {
  return input
    .split(/[\n,;]+/)
    .map((s) => s.trim())
    .filter(Boolean)
    .map((entry) => {
      const dot = entry.indexOf('.');
      if (dot <= 0 || dot === entry.length - 1) return null;
      return { database: entry.slice(0, dot), table: entry.slice(dot + 1) };
    })
    .filter((t): t is { database: string; table: string } => t !== null);
}

function TableAnalysisPanel({
  input,
  onInputChange,
  onAnalyze,
  loading,
  error,
  profiles,
  findings,
}: {
  input: string;
  onInputChange: (v: string) => void;
  onAnalyze: () => void;
  loading: boolean;
  error: Error | null;
  profiles: TableProfile[] | null;
  findings: OptimizerFinding[];
}) {
  const refs = parseTableRefs(input);

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
      <div className="sg-card" style={{ padding: 14 }}>
        <p style={{ margin: '0 0 8px', color: 'var(--text-muted)', fontSize: 13 }}>
          Enter one or more tables as <code>database.table</code> (comma or newline separated).
        </p>
        <textarea
          value={input}
          onChange={(e) => onInputChange(e.target.value)}
          placeholder="default.orders&#10;analytics.events"
          rows={3}
          style={{
            width: '100%', padding: 10, borderRadius: 6, border: '1px solid var(--border-subtle)',
            background: 'var(--bg-surface)', color: 'var(--text-default)', fontFamily: 'inherit', fontSize: 13,
          }}
        />
        <div style={{ marginTop: 10, display: 'flex', alignItems: 'center', gap: 10 }}>
          <Btn variant="primary" onClick={onAnalyze} disabled={loading || refs.length === 0}>
            {loading ? 'Analyzing…' : `Analyze${refs.length ? ` (${refs.length})` : ''}`}
          </Btn>
          {refs.length === 0 && input.trim() && (
            <span style={{ fontSize: 12, color: 'var(--danger)' }}>Use database.table format</span>
          )}
        </div>
      </div>

      {error && <ErrorState title="Analysis failed" detail={error.message} />}

      {profiles && profiles.length === 0 && !error && (
        <EmptyState title="No results" description="No tables were analyzed." />
      )}

      {profiles?.map((p) => (
        <TableProfileCard key={`${p.database}.${p.table}`} profile={p} />
      ))}

      {findings.length > 0 && (
        <div className="sg-card" style={{ padding: 14 }}>
          <h3 style={{ marginTop: 0 }}>Suggested findings</h3>
          <p style={{ color: 'var(--text-muted)', fontSize: 13, marginTop: 0 }}>
            These are returned for review — run a full scan to persist them.
          </p>
          <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
            {findings.map((f, i) => (
              <div key={`${f.CheckName}-${f.Database}-${f.Table}-${f.Column}-${i}`} className="sg-card" style={{ padding: 10 }}>
                <Pill kind="info" label={f.CheckName} />{' '}
                <code>{f.Database}.{f.Table}{f.Column ? `.${f.Column}` : ''}</code>
                <p style={{ margin: '6px 0 0', fontSize: 13 }}>{f.Description}</p>
                {f.SuggestedAlterSQL && (
                  <pre style={{ background: 'var(--bg-subtle)', padding: 8, borderRadius: 6, fontSize: 12, overflow: 'auto', marginTop: 6 }}>
                    {f.SuggestedAlterSQL}
                  </pre>
                )}
              </div>
            ))}
          </div>
        </div>
      )}
    </div>
  );
}

function TableProfileCard({ profile }: { profile: TableProfile }) {
  if (profile.error) {
    return (
      <div className="sg-card" style={{ padding: 14 }}>
        <code>{profile.database}.{profile.table}</code>
        <p style={{ color: 'var(--danger)', marginTop: 6 }}>{profile.error}</p>
      </div>
    );
  }

  return (
    <div className="sg-card" style={{ padding: 14 }}>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start', gap: 12 }}>
        <div>
          <strong><code>{profile.database}.{profile.table}</code></strong>
          {profile.engine && (
            <span style={{ marginLeft: 8, fontSize: 12, color: 'var(--text-muted)' }}>{profile.engine}</span>
          )}
        </div>
        <div style={{ textAlign: 'right', fontSize: 13 }}>
          <div>{profile.row_count.toLocaleString()} rows · {formatBytes(profile.bytes_on_disk)}</div>
          <div style={{ color: 'var(--text-muted)' }}>
            {profile.queries_per_day} queries/day
            {profile.last_modified && ` · modified ${profile.last_modified}`}
          </div>
        </div>
      </div>

      {profile.columns.length > 0 && (
        <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 13, marginTop: 12 }}>
          <thead>
            <tr style={{ textAlign: 'left', borderBottom: '1px solid var(--border-subtle)' }}>
              <th style={{ padding: '6px 8px' }}>Column</th>
              <th style={{ padding: '6px 8px' }}>Type</th>
              <th style={{ padding: '6px 8px' }}>Null %</th>
              <th style={{ padding: '6px 8px' }}>Cardinality</th>
              <th style={{ padding: '6px 8px' }}>Flags</th>
            </tr>
          </thead>
          <tbody>
            {profile.columns.map((c) => (
              <tr key={c.name} style={{ borderBottom: '1px solid var(--border-subtle)' }}>
                <td style={{ padding: '6px 8px' }}><code>{c.name}</code></td>
                <td style={{ padding: '6px 8px' }}>{c.type}</td>
                <td style={{ padding: '6px 8px' }}>
                  {c.null_percent != null ? `${(c.null_percent * 100).toFixed(2)}%` : '—'}
                </td>
                <td style={{ padding: '6px 8px' }}>
                  {c.distinct_count != null && c.sampled_row_count != null
                    ? `${c.distinct_count.toLocaleString()} / ${c.sampled_row_count.toLocaleString()}`
                    : '—'}
                </td>
                <td style={{ padding: '6px 8px', display: 'flex', gap: 4, flexWrap: 'wrap' }}>
                  {c.low_cardinality_candidate && <Pill kind="info" label="LowCardinality" />}
                  {c.nullable_unused && <Pill kind="info" label="nullable unused" />}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </div>
  );
}

function DiskMonitorPanel({ items }: { items: DiskSnapshot[] }) {
  const [expanded, setExpanded] = useState<string | null>(items[0]?.DiskName ?? null);

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
      {items.map((disk) => {
        const pct = disk.TotalSpace > 0 ? Math.min(100, (disk.UsedBytes / disk.TotalSpace) * 100) : 0;
        const isOpen = expanded === disk.DiskName;
        const sortedTables = [...(disk.Tables ?? [])].sort((a, b) => b.bytes_on_disk - a.bytes_on_disk);

        return (
          <div key={disk.ID} className="sg-card" style={{ padding: 14 }}>
            <button
              type="button"
              onClick={() => setExpanded(isOpen ? null : disk.DiskName)}
              style={{
                width: '100%', textAlign: 'left', background: 'none', border: 'none', padding: 0,
                cursor: 'pointer', color: 'inherit',
              }}
            >
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', gap: 12 }}>
                <div>
                  <strong>{disk.DiskName}</strong>
                  <div style={{ fontSize: 12, color: 'var(--text-muted)', marginTop: 2 }}>
                    {disk.DiskType}{disk.IsRemote ? ' · remote' : ''} · {disk.DiskPath}
                  </div>
                </div>
                <div style={{ textAlign: 'right', fontSize: 13 }}>
                  <div>{formatBytes(disk.UsedBytes)} / {formatBytes(disk.TotalSpace)}</div>
                  <div style={{ color: 'var(--text-muted)' }}>
                    {formatBytes(disk.ReadBytes24h)} read (24h) · {disk.CapturedAt}
                  </div>
                </div>
              </div>
              <div style={{
                marginTop: 10, height: 8, borderRadius: 4, background: 'var(--bg-subtle)', overflow: 'hidden',
              }}>
                <div style={{
                  width: `${pct}%`, height: '100%',
                  background: pct > 85 ? 'var(--danger)' : pct > 70 ? 'var(--warning)' : 'var(--accent-primary)',
                }} />
              </div>
            </button>

            {isOpen && (
              <div style={{ marginTop: 12 }}>
                {sortedTables.length === 0 ? (
                  <p style={{ color: 'var(--text-muted)', fontSize: 13 }}>No table data on this disk.</p>
                ) : (
                  <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 13 }}>
                    <thead>
                      <tr style={{ textAlign: 'left', borderBottom: '1px solid var(--border-subtle)' }}>
                        <th style={{ padding: '6px 8px' }}>Table</th>
                        <th style={{ padding: '6px 8px' }}>On disk</th>
                        <th style={{ padding: '6px 8px' }}>Rows</th>
                        <th style={{ padding: '6px 8px' }}>Read (24h)</th>
                      </tr>
                    </thead>
                    <tbody>
                      {sortedTables.map((t) => (
                        <tr key={`${t.database}.${t.table}`} style={{ borderBottom: '1px solid var(--border-subtle)' }}>
                          <td style={{ padding: '6px 8px' }}><code>{t.database}.{t.table}</code></td>
                          <td style={{ padding: '6px 8px' }}>{formatBytes(t.bytes_on_disk)}</td>
                          <td style={{ padding: '6px 8px' }}>{t.rows.toLocaleString()}</td>
                          <td style={{ padding: '6px 8px' }}>{formatBytes(t.read_bytes_24h)}</td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                )}
                <div style={{ marginTop: 8, fontSize: 12, color: 'var(--text-muted)' }}>
                  Last scan: {disk.ScanKind} by {disk.TriggeredBy || 'system'}
                </div>
              </div>
            )}
          </div>
        );
      })}
    </div>
  );
}

function HotQueriesTable({ items }: { items: HotQueryRow[] }) {
  return (
    <div className="sg-card" style={{ overflow: 'auto' }}>
      <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 13 }}>
        <thead>
          <tr style={{ textAlign: 'left', borderBottom: '1px solid var(--border-subtle)' }}>
            <th style={{ padding: '8px 10px' }}>Severity</th>
            <th style={{ padding: '8px 10px' }}>Executions</th>
            <th style={{ padding: '8px 10px' }}>Avg / max memory</th>
            <th style={{ padding: '8px 10px' }}>Avg / max duration</th>
            <th style={{ padding: '8px 10px' }}>Read</th>
            <th style={{ padding: '8px 10px' }}>Last seen</th>
            <th style={{ padding: '8px 10px' }}>Query</th>
          </tr>
        </thead>
        <tbody>
          {items.map((q) => (
            <tr key={q.query_hash} style={{ borderBottom: '1px solid var(--border-subtle)' }}>
              <td style={{ padding: '8px 10px' }}>
                <Pill kind={q.severity === 'error' ? 'danger' : 'warning'} label={q.severity} />
              </td>
              <td style={{ padding: '8px 10px' }}>{q.executions}</td>
              <td style={{ padding: '8px 10px' }}>{formatBytes(q.avg_memory)} / {formatBytes(q.max_memory)}</td>
              <td style={{ padding: '8px 10px' }}>{(q.avg_duration_ms / 1000).toFixed(1)}s / {(q.max_duration_ms / 1000).toFixed(1)}s</td>
              <td style={{ padding: '8px 10px' }}>{q.read_rows.toLocaleString()} rows · {formatBytes(q.read_bytes)}</td>
              <td style={{ padding: '8px 10px', whiteSpace: 'nowrap' }}>{q.last_seen}</td>
              <td style={{ padding: '8px 10px', maxWidth: 420 }}>
                <code style={{ fontSize: 11, whiteSpace: 'pre-wrap', wordBreak: 'break-word' }}>
                  {q.query_pattern || q.example_query}
                </code>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

function formatBytes(n: number): string {
  const units = ['B', 'KB', 'MB', 'GB', 'TB'];
  let v = n;
  let i = 0;
  while (v >= 1024 && i < units.length - 1) {
    v /= 1024;
    i++;
  }
  return `${v.toFixed(i === 0 ? 0 : 1)} ${units[i]}`;
}

function FindingCard({ f, onApply, onDismiss }: { f: OptimizerFinding; onApply: () => void; onDismiss: () => void }) {
  const target = f.CheckName === 'high_resource_query'
    ? `query:${f.Table}`
    : `${f.Database}.${f.Table}${f.Column ? `.${f.Column}` : ''}`;
  const canApply = f.Status === 'open' && f.SuggestedAlterSQL && !f.SuggestedAlterSQL.startsWith('Review query');
  return (
    <div className="sg-card" style={{ padding: 14 }}>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
        <div>
          <Pill kind={f.Severity === 'error' ? 'danger' : f.Severity === 'warn' ? 'warning' : 'info'} label={f.CheckName} />{' '}
          <code>{target}</code>
        </div>
        {f.Status === 'open' && (
          <div style={{ display: 'flex', gap: 6 }}>
            <Btn variant="ghost" size="sm" onClick={onDismiss}>Dismiss</Btn>
            {canApply && <Btn variant="primary" size="sm" onClick={onApply}>Apply ALTER</Btn>}
          </div>
        )}
      </div>
      <p style={{ marginTop: 6 }}>{f.Description}</p>
      {f.SuggestedAlterSQL && canApply && (
        <pre style={{ background: 'var(--bg-subtle)', padding: 8, borderRadius: 6, fontSize: 12, overflow: 'auto', marginTop: 6 }}>
          {f.SuggestedAlterSQL}
        </pre>
      )}
    </div>
  );
}
