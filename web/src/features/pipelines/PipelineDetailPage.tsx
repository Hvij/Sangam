import { useEffect, useMemo, useState } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import {
  api,
  type PipelineDriftEvent,
  type PipelineDLQRow,
  type PipelineHealth,
  type PipelineS3File,
} from '@/api/client';
import { PageHead } from '@/components/sangam/PageHead';
import { Btn } from '@/components/sangam/Btn';
import { Pill } from '@/components/sangam/Pill';
import { Tabs } from '@/components/sangam/Tabs';
import { KeyValueGrid } from '@/components/sangam/KeyValueGrid';
import { MetricChart } from '@/components/sangam/MetricChart';
import { DataTable, type ColumnDef } from '@/components/sangam/DataTable';
import { ConfirmDialog } from '@/components/sangam/ConfirmDialog';
import { ErrorState } from '@/components/ErrorState';
import { KafkaPipelineConfiguration } from './KafkaPipelineConfiguration';
import { formatBytes } from '@/lib/format';

type PipelineTab = 'overview' | 'dlq' | 'drift' | 'files' | 'schedule' | 'configuration';

function healthPillKind(status: PipelineHealth['status']): 'success' | 'warning' | 'danger' | 'neutral' {
  switch (status) {
    case 'healthy':
      return 'success';
    case 'error':
      return 'danger';
    case 'lagging':
    case 'stalled':
    case 'paused':
      return 'warning';
    default:
      return 'neutral';
  }
}

function driftPillKind(resolution: string): 'success' | 'warning' | 'danger' | 'neutral' {
  switch (resolution) {
    case 'auto_applied':
    case 'approved':
      return 'success';
    case 'pending':
      return 'warning';
    case 'rejected':
      return 'danger';
    default:
      return 'neutral';
  }
}

function formatTime(iso?: string): string {
  if (!iso) return '—';
  return new Date(iso).toLocaleString();
}

function configIntervalMin(sourceConfig: unknown, key: string, fallback: number): number {
  if (!sourceConfig || typeof sourceConfig !== 'object') return fallback;
  const v = (sourceConfig as Record<string, unknown>)[key];
  return typeof v === 'number' && v > 0 ? v : fallback;
}

const dlqColumns: ColumnDef<PipelineDLQRow>[] = [
  { header: 'When', accessorKey: 'event_time', cell: ({ row }) => formatTime(row.original.event_time) },
  { header: 'Partition', accessorKey: 'partition' },
  { header: 'Offset', accessorKey: 'offset', cell: ({ row }) => row.original.offset.toLocaleString() },
  { header: 'Error', accessorKey: 'error', cell: ({ row }) => <Pill kind="danger" label={row.original.error} /> },
  {
    header: 'Raw message',
    accessorKey: 'raw_message',
    cell: ({ row }) => (
      <code style={{ fontSize: 11, whiteSpace: 'nowrap', overflow: 'hidden', textOverflow: 'ellipsis', display: 'block', maxWidth: 360 }}>
        {row.original.raw_message}
      </code>
    ),
  },
];

const driftColumns: ColumnDef<PipelineDriftEvent>[] = [
  { header: 'Detected', accessorKey: 'detected_at', cell: ({ row }) => formatTime(row.original.detected_at) },
  { header: 'Kind', accessorKey: 'change_kind' },
  { header: 'Field', accessorKey: 'field_path', cell: ({ row }) => <code>{row.original.field_path}</code> },
  {
    header: 'Types',
    id: 'types',
    cell: ({ row }) => (
      <span style={{ fontSize: 12 }}>
        {row.original.old_type ? `${row.original.old_type} → ` : ''}{row.original.new_type || '—'}
      </span>
    ),
  },
  {
    header: 'Resolution',
    accessorKey: 'resolution',
    cell: ({ row }) => <Pill kind={driftPillKind(row.original.resolution)} label={row.original.resolution} />,
  },
];

const fileColumns: ColumnDef<PipelineS3File>[] = [
  { header: 'Key', accessorKey: 's3_key', cell: ({ row }) => <code style={{ fontSize: 12 }}>{row.original.s3_key}</code> },
  { header: 'ETag', accessorKey: 's3_etag', cell: ({ row }) => row.original.s3_etag || '—' },
  { header: 'Last modified', accessorKey: 'last_modified', cell: ({ row }) => formatTime(row.original.last_modified) },
  { header: 'Ingested', accessorKey: 'ingested_at', cell: ({ row }) => formatTime(row.original.ingested_at) },
  { header: 'Rows', accessorKey: 'rows_ingested', cell: ({ row }) => row.original.rows_ingested.toLocaleString() },
  { header: 'Size', accessorKey: 'size_bytes', cell: ({ row }) => formatBytes(row.original.size_bytes) },
];

export function PipelineDetailPage() {
  const { id = '' } = useParams();
  const navigate = useNavigate();
  const qc = useQueryClient();
  const [tab, setTab] = useState<PipelineTab>('overview');
  const [deleteOpen, setDeleteOpen] = useState(false);

  const { data, isLoading, error } = useQuery({
    queryKey: ['pipeline', id],
    queryFn: () => api.getPipeline(id),
    enabled: !!id,
  });

  const tabs = useMemo((): { id: PipelineTab; label: string; count?: number }[] => {
    if (!data) return [{ id: 'overview', label: 'Overview' }];
    const base: { id: PipelineTab; label: string; count?: number }[] = [
      { id: 'overview', label: 'Overview' },
    ];
    if (data.source_kind === 'kafka') {
      base.push({ id: 'dlq', label: 'DLQ' }, { id: 'drift', label: 'Drift' });
    }
    if (data.source_kind === 's3') {
      base.push({ id: 'files', label: 'Files' });
    }
    base.push({ id: 'schedule', label: 'Schedule' }, { id: 'configuration', label: 'Configuration' });
    return base;
  }, [data]);

  useEffect(() => {
    setTab('overview');
  }, [id]);

  useEffect(() => {
    if (data && !tabs.some((t) => t.id === tab)) {
      setTab('overview');
    }
  }, [data, tab, tabs]);

  const { data: health, isLoading: healthLoading, error: healthError } = useQuery({
    queryKey: ['pipeline-health', id],
    queryFn: () => api.getPipelineHealth(id),
    enabled: !!id,
    refetchInterval: 30_000,
  });

  const { data: dlqData, isLoading: dlqLoading } = useQuery({
    queryKey: ['pipeline-dlq', id],
    queryFn: () => api.getPipelineDLQ(id, { limit: 50 }),
    enabled: !!id && tab === 'dlq' && data?.source_kind === 'kafka',
  });

  const { data: driftData, isLoading: driftLoading } = useQuery({
    queryKey: ['pipeline-drift', id],
    queryFn: () => api.getPipelineDrift(id, { limit: 50 }),
    enabled: !!id && tab === 'drift' && data?.source_kind === 'kafka',
  });

  const { data: filesData, isLoading: filesLoading } = useQuery({
    queryKey: ['pipeline-files', id],
    queryFn: () => api.getPipelineFiles(id, { limit: 50 }),
    enabled: !!id && tab === 'files' && data?.source_kind === 's3',
  });

  const pauseMut = useMutation({
    mutationFn: () => (data?.is_paused ? api.resumePipeline(id) : api.pausePipeline(id)),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['pipeline', id] });
      qc.invalidateQueries({ queryKey: ['pipeline-health', id] });
    },
  });
  const deleteMut = useMutation({
    mutationFn: () => api.deletePipeline(id),
    onSuccess: () => navigate('/pipelines'),
  });
  const resampleMut = useMutation({
    mutationFn: () => api.resampleKafkaPipeline(id),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['pipeline-drift', id] });
      qc.invalidateQueries({ queryKey: ['pipeline-health', id] });
      qc.invalidateQueries({ queryKey: ['pipeline', id] });
    },
  });
  const refreshMut = useMutation({
    mutationFn: () => api.refreshPipeline(id),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['pipeline-health', id] });
      qc.invalidateQueries({ queryKey: ['pipeline', id] });
      qc.invalidateQueries({ queryKey: ['pipeline-files', id] });
    },
  });

  if (isLoading) return <p style={{ color: 'var(--text-muted)' }}>Loading…</p>;
  if (error) return <ErrorState title="Failed to load pipeline" detail={(error as Error).message} />;
  if (!data) return null;

  const sampleMin = configIntervalMin(data.source_config, 'sample_interval_min', 5);
  const refreshMin = configIntervalMin(data.source_config, 'refresh_interval_min', 60);

  const overviewMetrics = health
    ? [
        { key: 'Status', value: <Pill kind={healthPillKind(health.status)} label={health.status} /> },
        { key: 'Target rows', value: health.target_rows?.toLocaleString() ?? '—' },
        { key: 'Target size', value: health.target_bytes != null ? formatBytes(health.target_bytes) : '—' },
        ...(data.source_kind === 'kafka'
          ? [
              { key: 'Messages read', value: health.messages_read?.toLocaleString() ?? '—' },
              {
                key: 'Consumer active',
                value: health.consumer_active == null ? '—' : health.consumer_active ? 'yes' : 'no',
              },
            ]
          : []),
        ...(data.source_kind === 's3' || data.source_kind === 'gsheet'
          ? [{ key: 'Last synced', value: formatTime(health.last_synced_at) }]
          : []),
        { key: 'Last activity', value: formatTime(health.last_activity_at) },
        { key: 'Checked at', value: formatTime(health.checked_at) },
      ]
    : [];

  return (
    <div>
      <PageHead
        title={data.name}
        desc={`${data.source_kind.toUpperCase()} → ${data.target_database}.${data.target_table || '—'}`}
        actions={
          <div style={{ display: 'flex', gap: 8 }}>
            <Btn variant="ghost" onClick={() => pauseMut.mutate()}>{data.is_paused ? 'Resume' : 'Pause'}</Btn>
            <Btn variant="danger" onClick={() => setDeleteOpen(true)}>Delete</Btn>
          </div>
        }
      />

      <div style={{ display: 'flex', gap: 8, marginBottom: 16, flexWrap: 'wrap' }}>
        <Pill kind={data.source_kind === 'kafka' || data.source_kind === 'gsheet' ? 'info' : 'neutral'} label={data.source_kind} />
        {data.is_paused ? <Pill kind="warning" label="paused" /> : <Pill kind="success" label="active" />}
        <Pill kind="neutral" label={data.mode} />
        {health && <Pill kind={healthPillKind(health.status)} label={health.status} />}
      </div>

      <Tabs tabs={tabs} value={tab} onChange={setTab} className="sg-tabs-bar" />

      {tab === 'overview' && (
        <div className="sg-card" style={{ padding: 18 }}>
          <h3 style={{ marginTop: 0 }}>Health overview</h3>
          {healthLoading && <p style={{ color: 'var(--text-muted)' }}>Checking health…</p>}
          {healthError && <ErrorState title="Failed to load health" detail={(healthError as Error).message} />}
          {health && !healthError && (
            <>
              <KeyValueGrid items={overviewMetrics} />
              {health.error && (
                <p style={{ marginTop: 16, color: 'var(--danger)' }}>
                  <strong>Error:</strong> {health.error}
                </p>
              )}
              <div style={{ marginTop: 20 }}>
                <h4 style={{ margin: '0 0 8px', fontSize: 13, color: 'var(--text-muted)' }}>Throughput history</h4>
                <MetricChart
                  data={[]}
                  height={180}
                />
                <p style={{ margin: '8px 0 0', fontSize: 12, color: 'var(--text-muted)' }}>
                  Historical metrics API not available yet — live snapshot above refreshes every 30s.
                </p>
              </div>
              <div style={{ marginTop: 20, paddingTop: 16, borderTop: '1px solid var(--border-subtle)' }}>
                <p style={{ margin: '0 0 8px', fontSize: 13, color: 'var(--text-muted)' }}>ClickHouse objects</p>
                <p style={{ margin: '4px 0' }}>
                  Target: <code>{data.target_database}.{data.target_table || '—'}</code>
                </p>
                {data.kafka_engine_table && (
                  <p style={{ margin: '4px 0' }}>
                    Kafka engine: <code>{data.kafka_engine_table}</code>
                  </p>
                )}
                {data.mv_name && (
                  <p style={{ margin: '4px 0' }}>
                    Materialized view: <code>{data.mv_name}</code>
                  </p>
                )}
                {data.source_kind === 'kafka' && (
                  <p style={{ margin: '4px 0' }}>
                    DLQ table: <code>{data.target_database}.{data.target_table}_dlq</code>
                  </p>
                )}
              </div>
            </>
          )}
        </div>
      )}

      {tab === 'dlq' && (
        <div className="sg-card" style={{ padding: 18 }}>
          <h3 style={{ marginTop: 0 }}>Dead-letter queue</h3>
          {dlqLoading && <p style={{ color: 'var(--text-muted)' }}>Loading DLQ rows…</p>}
          {!dlqLoading && (
            <DataTable columns={dlqColumns} data={dlqData?.items ?? []} emptyMessage="No DLQ rows — parse failures will appear here." />
          )}
        </div>
      )}

      {tab === 'drift' && (
        <div className="sg-card" style={{ padding: 18 }}>
          <h3 style={{ marginTop: 0 }}>Schema drift</h3>
          {driftLoading && <p style={{ color: 'var(--text-muted)' }}>Loading drift events…</p>}
          {!driftLoading && (
            <DataTable columns={driftColumns} data={driftData?.items ?? []} emptyMessage="No drift events recorded yet." />
          )}
        </div>
      )}

      {tab === 'files' && (
        <div className="sg-card" style={{ padding: 18 }}>
          <h3 style={{ marginTop: 0 }}>Ingested files</h3>
          {filesLoading && <p style={{ color: 'var(--text-muted)' }}>Loading files…</p>}
          {!filesLoading && (
            <DataTable columns={fileColumns} data={filesData?.items ?? []} emptyMessage="No files ingested yet." />
          )}
        </div>
      )}

      {tab === 'schedule' && (
        <div className="sg-card" style={{ padding: 18 }}>
          <h3 style={{ marginTop: 0 }}>Schedule</h3>
          {data.source_kind === 'kafka' && (
            <>
              <KeyValueGrid
                items={[
                  { key: 'Schema sample interval', value: `${sampleMin} minutes` },
                  { key: 'Last sampled', value: formatTime(health?.last_synced_at) },
                ]}
              />
              <div style={{ marginTop: 16 }}>
                <Btn variant="primary" disabled={resampleMut.isPending} onClick={() => resampleMut.mutate()}>
                  {resampleMut.isPending ? 'Enqueueing…' : 'Resample now'}
                </Btn>
              </div>
            </>
          )}
          {(data.source_kind === 's3' || data.source_kind === 'gsheet') && (
            <>
              <KeyValueGrid
                items={[
                  { key: 'Refresh interval', value: `${refreshMin} minutes` },
                  { key: 'Last synced', value: formatTime(health?.last_synced_at) },
                ]}
              />
              <div style={{ marginTop: 16 }}>
                <Btn variant="primary" disabled={refreshMut.isPending} onClick={() => refreshMut.mutate()}>
                  {refreshMut.isPending ? 'Enqueueing…' : 'Refresh now'}
                </Btn>
              </div>
            </>
          )}
        </div>
      )}

      {tab === 'configuration' && (
        <div>
          {data.source_kind === 'kafka' ? (
            <KafkaPipelineConfiguration pipelineId={id} />
          ) : (
            <div className="sg-card" style={{ padding: 18 }}>
              <h3 style={{ marginTop: 0 }}>Configuration</h3>
              <pre style={{ background: 'var(--bg-subtle)', padding: 12, borderRadius: 8, fontSize: 12, overflow: 'auto' }}>
                {JSON.stringify(data.source_config ?? {}, null, 2)}
              </pre>
            </div>
          )}
        </div>
      )}

      <ConfirmDialog
        open={deleteOpen}
        title="Delete pipeline?"
        message="This removes the pipeline record and drops associated ClickHouse objects when possible."
        confirmLabel="Delete"
        variant="danger"
        loading={deleteMut.isPending}
        onConfirm={() => deleteMut.mutate()}
        onCancel={() => setDeleteOpen(false)}
      />
    </div>
  );
}
