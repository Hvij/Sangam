import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Link } from 'react-router-dom';
import { api, type Pipeline } from '@/api/client';
import { PageHead } from '@/components/sangam/PageHead';
import { Btn } from '@/components/sangam/Btn';
import { Pill } from '@/components/sangam/Pill';
import { EmptyState } from '@/components/EmptyState';
import { ErrorState } from '@/components/ErrorState';
import { KafkaDiscoverPanel } from './KafkaDiscoverPanel';

export function PipelineListPage() {
  const [filter, setFilter] = useState<'' | 'kafka' | 's3' | 'gsheet'>('');
  const [showDiscover, setShowDiscover] = useState(false);
  const { data, isLoading, error } = useQuery({
    queryKey: ['pipelines', filter],
    queryFn: () => api.listPipelines(filter || undefined),
  });

  if (isLoading) {
    return <p style={{ color: 'var(--text-muted)' }}>Loading…</p>;
  }
  if (error) {
    return <ErrorState title="Failed to load pipelines" detail={(error as Error).message} />;
  }

  return (
    <div>
      <PageHead
        title="Pipelines"
        desc="Kafka topic → ClickHouse, S3 path → ClickHouse, and Google Sheets → ClickHouse ingestion."
        actions={
          <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap' }}>
            <Link to="/pipelines/new/kafka">
              <Btn variant="primary">+ Kafka pipeline</Btn>
            </Link>
            <Link to="/pipelines/new/s3">
              <Btn variant="secondary">+ S3 pipeline</Btn>
            </Link>
            <Link to="/pipelines/new/gsheet">
              <Btn variant="secondary">+ Google Sheets pipeline</Btn>
            </Link>
          </div>
        }
      />
      <div style={{ display: 'flex', gap: 8, marginBottom: 16, flexWrap: 'wrap' }}>
        <FilterChip active={filter === ''} onClick={() => setFilter('')}>All</FilterChip>
        <FilterChip active={filter === 'kafka'} onClick={() => setFilter('kafka')}>Kafka</FilterChip>
        <FilterChip active={filter === 's3'} onClick={() => setFilter('s3')}>S3</FilterChip>
        <FilterChip active={filter === 'gsheet'} onClick={() => setFilter('gsheet')}>Google Sheets</FilterChip>
        {(filter === '' || filter === 'kafka') && (
          <Btn variant="ghost" onClick={() => setShowDiscover((v) => !v)}>
            {showDiscover ? 'Hide discovery' : 'Discover Kafka pipelines'}
          </Btn>
        )}
      </div>
      {showDiscover && (filter === '' || filter === 'kafka') && <KafkaDiscoverPanel onClose={() => setShowDiscover(false)} />}
      {!data?.items?.length ? (
        <EmptyState
          title="No pipelines yet"
          description="Create your first ingestion pipeline from a Kafka topic, an S3 path, or a Google Sheet."
        />
      ) : (
        <table className="sg-table">
          <thead>
            <tr>
              <th>Name</th>
              <th>Source</th>
              <th>Target</th>
              <th>Mode</th>
              <th>State</th>
              <th></th>
            </tr>
          </thead>
          <tbody>
            {data.items.map((p: Pipeline) => (
              <tr key={p.id}>
                <td><Link to={`/pipelines/${p.id}`}>{p.name}</Link></td>
                <td><Pill kind={sourcePillKind(p.source_kind)} label={p.source_kind} /></td>
                <td><code>{p.target_database}.{p.target_table || '—'}</code></td>
                <td>{p.mode}</td>
                <td>{p.is_paused ? <Pill kind="warning" label="paused" /> : <Pill kind="success" label="active" />}</td>
                <td>
                  <Link to={`/pipelines/${p.id}`} style={{ fontSize: 13 }}>View →</Link>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </div>
  );
}

function sourcePillKind(kind: string): 'info' | 'neutral' {
  if (kind === 'kafka' || kind === 'gsheet') return 'info';
  return 'neutral';
}

function FilterChip({ active, children, onClick }: { active: boolean; children: React.ReactNode; onClick: () => void }) {
  return (
    <button
      onClick={onClick}
      style={{
        padding: '6px 12px',
        borderRadius: 999,
        border: '1px solid var(--border-subtle)',
        background: active ? 'var(--accent-primary)' : 'var(--bg-surface)',
        color: active ? 'white' : 'var(--text-default)',
        cursor: 'pointer',
        fontSize: 13,
      }}
    >
      {children}
    </button>
  );
}
