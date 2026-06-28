import { IconDots, IconFilter, IconPlus, IconRefresh, IconSearch } from '@tabler/icons-react';
import { useQuery } from '@tanstack/react-query';
import { useMemo, useState } from 'react';
import { Link } from 'react-router-dom';
import { api } from '@/api/client';
import { ErrorState } from '@/components/ErrorState';
import { Btn } from '@/components/sangam/Btn';
import { PageHead } from '@/components/sangam/PageHead';
import { formatBytes, formatNum, formatRelativeTime } from '@/lib/format';

export function TablesListPage() {
  const [search, setSearch] = useState('');
  const [showSystem, setShowSystem] = useState(false);

  const { data, isLoading, error, refetch } = useQuery({
    queryKey: ['tables', showSystem],
    queryFn: () => api.listTables(showSystem),
    refetchInterval: 30_000,
  });

  const filtered = useMemo(() => {
    const items = data?.items ?? [];
    const q = search.toLowerCase().trim();
    if (!q) return items;
    return items.filter(
      (t) =>
        t.database.toLowerCase().includes(q) ||
        t.name.toLowerCase().includes(q),
    );
  }, [data, search]);

  if (error) {
    return (
      <ErrorState
        title="Couldn't load tables"
        detail={error instanceof Error ? error.message : undefined}
        onRetry={() => refetch()}
      />
    );
  }

  return (
    <>
      <PageHead
        title="Tables"
        desc="All tables in your ClickHouse, excluding system schemas."
        actions={
          <>
            <Btn icon={<IconRefresh size={14} />} onClick={() => refetch()}>
              Resync
            </Btn>
            <Btn variant="primary" icon={<IconPlus size={14} />} disabled>
              New table
            </Btn>
          </>
        }
      />
      <div style={{ display: 'flex', gap: 8, marginBottom: 16, alignItems: 'center', flexWrap: 'wrap' }}>
        <div className="sg-search">
          <IconSearch size={14} style={{ position: 'absolute', left: 10, top: '50%', transform: 'translateY(-50%)', color: 'var(--text-muted)' }} />
          <input
            className="sg-input"
            placeholder="Search by database or table…"
            value={search}
            onChange={(e) => setSearch(e.target.value)}
          />
        </div>
        <span className="sg-chip">
          <IconFilter size={12} /> Engine: <span className="sg-chip-val">all</span>
        </span>
        <label style={{ marginLeft: 'auto', display: 'flex', alignItems: 'center', gap: 8, fontSize: 12.5, color: 'var(--text-secondary)', cursor: 'pointer' }}>
          <span>Show system tables</span>
          <input type="checkbox" checked={showSystem} onChange={(e) => setShowSystem(e.target.checked)} />
          <span style={{ color: 'var(--text-muted)' }}>{filtered.length} tables</span>
        </label>
      </div>
      <div className="sg-card" style={{ overflow: 'hidden' }}>
        {isLoading ? (
          <p style={{ padding: 24, color: 'var(--text-muted)' }}>Loading tables…</p>
        ) : (
          <table className="sg-table">
            <thead>
              <tr>
                <th style={{ width: 160 }}>Database</th>
                <th>Table</th>
                <th>Engine</th>
                <th className="sg-td-num" style={{ width: 130 }}>
                  Rows
                </th>
                <th className="sg-td-num" style={{ width: 90 }}>
                  Size
                </th>
                <th style={{ width: 120 }}>Last modified</th>
                <th style={{ width: 40 }} />
              </tr>
            </thead>
            <tbody>
              {filtered.map((r) => (
                <tr key={`${r.database}.${r.name}`}>
                  <td>
                    <span className="sg-mono" style={{ color: 'var(--text-secondary)', fontSize: 12.5 }}>
                      {r.database}
                    </span>
                  </td>
                  <td>
                    <Link
                      to={`/tables/${encodeURIComponent(r.database)}/${encodeURIComponent(r.name)}`}
                      className="sg-mono"
                      style={{ color: 'var(--accent-primary)', fontSize: 13, textDecoration: 'none' }}
                    >
                      {r.name}
                    </Link>
                  </td>
                  <td>
                    <span style={{ fontSize: 12.5, color: 'var(--text-secondary)' }}>{r.engine}</span>
                  </td>
                  <td className="sg-td-num sg-tnum">{formatNum(r.rows)}</td>
                  <td className="sg-td-num sg-tnum">{formatBytes(r.bytes)}</td>
                  <td>
                    <span style={{ fontSize: 12.5, color: 'var(--text-muted)' }}>
                      {formatRelativeTime(r.last_modified)}
                    </span>
                  </td>
                  <td>
                    <Btn size="sm" variant="ghost" icon={<IconDots size={14} />} />
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>
    </>
  );
}
