import { IconPlus, IconStar, IconStarFilled, IconTrash } from '@tabler/icons-react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useEffect, useState } from 'react';
import { ApiError, api, type Cluster } from '@/api/client';
import { ConnectionActions } from '@/components/clickhouse/ConnectionActions';
import { ConnectionFormFields } from '@/components/clickhouse/ConnectionFormFields';
import { ConnectionStatusBanner } from '@/components/clickhouse/ConnectionStatusBanner';
import { Btn } from '@/components/sangam/Btn';
import { Pill } from '@/components/sangam/Pill';
import { useClusterConnectionForm } from '@/hooks/useClusterConnectionForm';

export function ClickHouseConnectionsPanel() {
  const qc = useQueryClient();
  const { data, isLoading } = useQuery({
    queryKey: ['clusters'],
    queryFn: () => api.listClusters(),
  });

  const clusters = data?.items ?? [];
  const [selectedName, setSelectedName] = useState<string | null>(null);
  const [showAdd, setShowAdd] = useState(false);
  const [newName, setNewName] = useState('');

  const selected = clusters.find((c) => c.name === selectedName) ?? clusters[0] ?? null;

  useEffect(() => {
    if (!selectedName && clusters[0]) setSelectedName(clusters[0].name);
  }, [clusters, selectedName]);

  const { data: detail } = useQuery({
    queryKey: ['cluster', selected?.name],
    queryFn: () => api.getCluster(selected!.name),
    enabled: !!selected?.name,
  });

  const testClusterName = showAdd ? newName.trim().toLowerCase() || 'default' : (selected?.name ?? 'default');
  const form = useClusterConnectionForm(testClusterName, showAdd ? null : (detail ?? selected));

  useEffect(() => {
    if (!showAdd) form.syncFromCluster(detail ?? selected);
  }, [detail?.name, detail?.host, selected?.name, showAdd]);

  const saveMut = useMutation({
    mutationFn: () => {
      const err = form.validateForm();
      if (err) throw new Error(err);
      if (!selected) throw new Error('Select a cluster');
      return api.patchCluster(selected.name, form.formBody());
    },
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['clusters'] });
      qc.invalidateQueries({ queryKey: ['cluster'] });
      form.setMessage('Connection saved.');
    },
    onError: (err) => {
      if (err instanceof ApiError) form.setMessage(err.problem.detail || err.message);
      else if (err instanceof Error) form.setMessage(err.message);
    },
  });

  const createMut = useMutation({
    mutationFn: () => {
      const err = form.validateForm();
      if (err) throw new Error(err);
      const name = newName.trim().toLowerCase();
      if (!/^[a-z][a-z0-9_-]{0,62}$/.test(name)) {
        throw new Error('Name must start with a letter and use lowercase letters, digits, hyphens only');
      }
      return api.createCluster({ name, ...form.formBody() });
    },
    onSuccess: (c) => {
      qc.invalidateQueries({ queryKey: ['clusters'] });
      setShowAdd(false);
      setNewName('');
      setSelectedName(c.name);
      form.setMessage(`Cluster "${c.name}" created.`);
    },
    onError: (err) => {
      if (err instanceof ApiError) form.setMessage(err.problem.detail || err.message);
      else if (err instanceof Error) form.setMessage(err.message);
    },
  });

  const activateMut = useMutation({
    mutationFn: (name: string) => api.activateCluster(name),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['clusters'] });
      qc.invalidateQueries({ queryKey: ['cluster'] });
      form.setMessage('Active cluster updated.');
    },
  });

  const deleteMut = useMutation({
    mutationFn: (name: string) => api.deleteCluster(name),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['clusters'] });
      setSelectedName(null);
      form.setMessage('Cluster removed.');
    },
    onError: (err) => {
      if (err instanceof ApiError) form.setMessage(err.problem.detail || err.message);
    },
  });

  const connected = form.testResult?.connected ?? detail?.connected ?? false;
  const version = form.testResult?.version ?? detail?.version;

  return (
    <section>
      <div style={{ display: 'flex', alignItems: 'flex-start', justifyContent: 'space-between', marginBottom: 16, gap: 12 }}>
        <div>
          <h2 style={{ fontSize: 18, fontWeight: 500, margin: 0 }}>ClickHouse</h2>
          <p style={{ fontSize: 13, color: 'var(--text-secondary)', margin: '6px 0 0', maxWidth: 560 }}>
            Multiple clusters supported. One is active for introspection and jobs. Remote production: port{' '}
            <span className="sg-mono">9440</span> with TLS on, or <span className="sg-mono">9000</span> without TLS.
            In Docker, use <span className="sg-mono">host.docker.internal</span> for ClickHouse on your laptop.
          </p>
        </div>
        <Btn variant="primary" size="sm" icon={<IconPlus size={14} />} onClick={() => setShowAdd(true)}>
          Add connection
        </Btn>
      </div>

      {form.message && (
        <p
          style={{
            fontSize: 13,
            marginBottom: 12,
            color:
              form.message.includes('saved') || form.message.includes('created') || form.message.includes('updated')
                ? 'var(--status-success)'
                : 'var(--status-danger)',
          }}
        >
          {form.message}
        </p>
      )}

      <div style={{ display: 'grid', gridTemplateColumns: 'minmax(260px, 300px) 1fr', gap: 16, alignItems: 'start' }}>
        <div className="sg-card" style={{ overflow: 'hidden' }}>
          <div className="sg-card-head">
            <h3 style={{ margin: 0, fontSize: 14 }}>Clusters</h3>
          </div>
          {isLoading ? (
            <p style={{ padding: 14, fontSize: 13, color: 'var(--text-muted)' }}>Loading…</p>
          ) : clusters.length === 0 ? (
            <p style={{ padding: 14, fontSize: 13, color: 'var(--text-muted)' }}>No connections yet.</p>
          ) : (
            <ul style={{ margin: 0, padding: 0, listStyle: 'none' }}>
              {clusters.map((c) => (
                <ClusterListItem
                  key={c.name}
                  cluster={c}
                  active={selectedName === c.name}
                  onSelect={() => {
                    setShowAdd(false);
                    setSelectedName(c.name);
                  }}
                  onActivate={() => activateMut.mutate(c.name)}
                  activatePending={activateMut.isPending}
                />
              ))}
            </ul>
          )}
        </div>

        <div>
          {showAdd ? (
            <div className="sg-card">
              <div className="sg-card-head">
                <h3 style={{ margin: 0, fontSize: 14 }}>New connection</h3>
              </div>
              <div style={{ padding: 16 }}>
                <label style={{ fontSize: 12.5, color: 'var(--text-secondary)', display: 'block', marginBottom: 6 }}>
                  Cluster name
                </label>
                <input
                  className="sg-input sg-mono"
                  value={newName}
                  onChange={(e) => setNewName(e.target.value)}
                  placeholder="production"
                  style={{ marginBottom: 16 }}
                />
                <ConnectionFormFields values={form.values} onChange={form.patchValues} hasStoredPassword={false} />
                <ConnectionActions
                  onTest={() => form.testMut.mutate()}
                  onSave={() => createMut.mutate()}
                  testPending={form.testMut.isPending}
                  savePending={createMut.isPending}
                  saveLabel="Create connection"
                />
                <Btn variant="ghost" size="sm" style={{ marginTop: 8 }} onClick={() => setShowAdd(false)}>
                  Cancel
                </Btn>
              </div>
            </div>
          ) : selected ? (
            <>
              <ConnectionStatusBanner
                connected={connected}
                version={version}
                host={`${form.values.host}:${form.values.port}`}
                errorMessage={form.testResult && !form.testResult.connected ? form.message : undefined}
                onTestAgain={() => form.testMut.mutate()}
                testPending={form.testMut.isPending}
              />
              <div className="sg-card">
                <div className="sg-card-head">
                  <h3 style={{ margin: 0, fontSize: 14 }}>{selected.name}</h3>
                  {selected.is_default ? (
                    <Pill kind="success" label="Active" />
                  ) : (
                    <Btn size="sm" icon={<IconStar size={12} />} onClick={() => activateMut.mutate(selected.name)}>
                      Set active
                    </Btn>
                  )}
                  {!selected.is_default && clusters.length > 1 && (
                    <Btn
                      size="sm"
                      variant="danger"
                      icon={<IconTrash size={12} />}
                      style={{ marginLeft: 'auto' }}
                      onClick={() => {
                        if (confirm(`Delete cluster "${selected.name}"?`)) deleteMut.mutate(selected.name);
                      }}
                    >
                      Delete
                    </Btn>
                  )}
                </div>
                <div style={{ padding: 16 }}>
                  <ConnectionFormFields
                    values={form.values}
                    onChange={form.patchValues}
                    hasStoredPassword={selected.has_password}
                  />
                  <ConnectionActions
                    onTest={() => form.testMut.mutate()}
                    onSave={() => saveMut.mutate()}
                    testPending={form.testMut.isPending}
                    savePending={saveMut.isPending}
                  />
                </div>
              </div>
            </>
          ) : (
            <div className="sg-card" style={{ padding: 20 }}>
              <p style={{ margin: 0, color: 'var(--text-secondary)', fontSize: 13 }}>Add a ClickHouse connection.</p>
            </div>
          )}
        </div>
      </div>
    </section>
  );
}

function ClusterListItem({
  cluster,
  active,
  onSelect,
  onActivate,
  activatePending,
}: {
  cluster: Cluster;
  active: boolean;
  onSelect: () => void;
  onActivate: () => void;
  activatePending: boolean;
}) {
  return (
    <li style={{ borderBottom: '1px solid var(--border-default)', background: active ? 'var(--accent-primary-subtle)' : undefined }}>
      <button
        type="button"
        onClick={onSelect}
        style={{
          width: '100%',
          textAlign: 'left',
          padding: '10px 12px',
          border: 'none',
          background: 'transparent',
          cursor: 'pointer',
          display: 'flex',
          alignItems: 'center',
          gap: 8,
        }}
      >
        {cluster.is_default ? (
          <IconStarFilled size={14} style={{ color: 'var(--accent-primary)', flexShrink: 0 }} />
        ) : (
          <IconStar size={14} style={{ color: 'var(--text-muted)', flexShrink: 0 }} />
        )}
        <div style={{ flex: 1, minWidth: 0 }}>
          <div className="sg-mono" style={{ fontSize: 13, fontWeight: 500 }}>
            {cluster.name}
          </div>
          <div style={{ fontSize: 11.5, color: 'var(--text-muted)' }}>
            {cluster.host}:{cluster.port}
          </div>
        </div>
        {cluster.connected && <Pill kind="success" label="Live" />}
      </button>
      {!cluster.is_default && active && (
        <div style={{ padding: '0 12px 10px' }}>
          <Btn size="sm" onClick={onActivate} disabled={activatePending}>
            Make active
          </Btn>
        </div>
      )}
    </li>
  );
}
