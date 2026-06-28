import { Link } from 'react-router-dom';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useEffect } from 'react';
import { ApiError, api, type User } from '@/api/client';
import { ConnectionActions } from '@/components/clickhouse/ConnectionActions';
import { ConnectionFormFields } from '@/components/clickhouse/ConnectionFormFields';
import { ConnectionStatusBanner } from '@/components/clickhouse/ConnectionStatusBanner';
import { PageHead } from '@/components/sangam/PageHead';
import { Btn } from '@/components/sangam/Btn';
import { useClusterConnectionForm } from '@/hooks/useClusterConnectionForm';

interface AdminClickHouseTabProps {
  user: User;
  embedded?: boolean;
}

export function AdminClickHouseTab({ user, embedded = false }: AdminClickHouseTabProps) {
  const qc = useQueryClient();
  const isAdmin = user.role === 'admin';

  const { data: cluster } = useQuery({
    queryKey: ['cluster', 'active'],
    queryFn: () => api.getActiveCluster(),
  });

  const clusterName = cluster?.name || 'default';
  const form = useClusterConnectionForm(clusterName, cluster);

  useEffect(() => {
    if (cluster?.host) form.syncFromCluster(cluster);
  }, [cluster]);

  const saveMut = useMutation({
    mutationFn: () => {
      const err = form.validateForm();
      if (err) throw new Error(err);
      return api.patchCluster(clusterName, form.formBody());
    },
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['cluster'] });
      qc.invalidateQueries({ queryKey: ['clusters'] });
      form.setMessage('Connection updated.');
    },
    onError: (err) => {
      if (err instanceof ApiError) form.setMessage(err.problem.detail || err.message);
    },
  });

  const connected = form.testResult?.connected ?? cluster?.connected ?? false;
  const version = form.testResult?.version ?? cluster?.version;

  return (
    <>
      {!embedded && (
        <PageHead
          title="ClickHouse connection"
          desc={
            isAdmin
              ? 'Active cluster used for tables, MVs, workflows, and pipelines. Manage multiple connections under Credentials.'
              : 'View the active ClickHouse connection. Contact an admin to change credentials.'
          }
          actions={
            isAdmin ? (
              <Link to="/admin/credentials">
                <Btn>Manage all connections</Btn>
              </Link>
            ) : undefined
          }
        />
      )}

      {isAdmin && (cluster?.configured === false || !cluster?.host) && (
        <div className="sg-card" style={{ padding: 16, marginBottom: 16, background: 'var(--status-warning-bg)' }}>
          <p style={{ margin: 0, fontSize: 13.5 }}>
            No ClickHouse cluster configured yet.{' '}
            <Link to="/admin/credentials" style={{ color: 'var(--accent-primary)' }}>
              Add a connection
            </Link>{' '}
            under Administration → Credentials.
          </p>
        </div>
      )}

      <div style={{ maxWidth: 720 }}>
        <ConnectionStatusBanner
          connected={connected}
          version={version}
          host={cluster?.host ? `${cluster.host}:${cluster.port}` : undefined}
          errorMessage={form.testResult && !form.testResult.connected ? form.message : undefined}
          onTestAgain={() => form.testMut.mutate()}
          testPending={form.testMut.isPending}
        />

        {form.message && connected && (
          <p style={{ fontSize: 13, color: 'var(--status-success)', marginBottom: 12 }}>{form.message}</p>
        )}

        <div className="sg-card">
          <div className="sg-card-head">
            <h2>Connection details</h2>
            <span style={{ marginLeft: 'auto', fontSize: 12, color: 'var(--text-muted)' }}>
              cluster: <span className="sg-mono">{clusterName}</span>
              {cluster?.is_default && ' · active'}
            </span>
          </div>
          <div style={{ padding: 20 }}>
            <ConnectionFormFields
              values={form.values}
              onChange={form.patchValues}
              disabled={!isAdmin}
              hasStoredPassword={cluster?.has_password}
            />
            <ConnectionActions
              onTest={() => form.testMut.mutate()}
              onSave={isAdmin ? () => saveMut.mutate() : undefined}
              testPending={form.testMut.isPending}
              savePending={saveMut.isPending}
              canSave={isAdmin}
              adminOnlyHint={!isAdmin}
            />
          </div>
        </div>
      </div>
    </>
  );
}
