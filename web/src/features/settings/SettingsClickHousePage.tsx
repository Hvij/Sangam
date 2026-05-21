import { IconCheck, IconChevronRight, IconConnection, IconEye, IconLock, IconRefresh } from '@tabler/icons-react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useEffect, useState } from 'react';
import { ApiError, api } from '@/api/client';
import { Btn } from '@/components/sangam/Btn';
import { PageHead } from '@/components/sangam/PageHead';
import type { User } from '@/api/client';

interface SettingsClickHousePageProps {
  user: User;
}

export function SettingsClickHousePage({ user }: SettingsClickHousePageProps) {
  const qc = useQueryClient();
  const { data: cluster } = useQuery({
    queryKey: ['cluster'],
    queryFn: () => api.getCluster(),
  });

  const [host, setHost] = useState('');
  const [port, setPort] = useState(9000);
  const [database, setDatabase] = useState('default');
  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');
  const [secure, setSecure] = useState(false);
  const [message, setMessage] = useState('');
  const [testResult, setTestResult] = useState<{ connected: boolean; version?: string } | null>(null);

  useEffect(() => {
    if (cluster?.host) {
      setHost(cluster.host);
      setPort(cluster.port || 9000);
      setDatabase(cluster.database || 'default');
      setUsername(cluster.username || '');
      setSecure(cluster.secure);
    }
  }, [cluster]);

  const isAdmin = user.role === 'admin';

  const formBody = () => ({
    host,
    port,
    database,
    username,
    password: password || undefined,
    secure,
  });

  const testMut = useMutation({
    mutationFn: () => {
      if (!host.trim()) throw new Error('Host is required');
      if (!username.trim()) throw new Error('Username is required');
      if (port === 8123 || port === 8443) {
        throw new Error('Port 8123/8443 is the HTTP interface — use native port 9000 (or 9440 with TLS)');
      }
      return api.testCluster(formBody());
    },
    onSuccess: (res) => {
      setTestResult(res);
      if (res.connected) {
        setMessage('');
      } else {
        setMessage(res.message || 'Connection failed');
      }
    },
    onError: (err) => {
      setTestResult({ connected: false });
      if (err instanceof ApiError) {
        setMessage(err.problem.detail || err.message);
      } else if (err instanceof Error) {
        setMessage(err.message);
      } else {
        setMessage('Connection test failed');
      }
    },
  });

  const saveMut = useMutation({
    mutationFn: () => api.patchCluster(formBody()),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['cluster'] });
      setMessage('Connection updated. All connections reset.');
      setPassword('');
    },
    onError: (err) => {
      if (err instanceof ApiError) setMessage(err.problem.detail || err.message);
    },
  });

  return (
    <>
      <PageHead
        title="ClickHouse connection"
        desc="Sangam connects to one standalone ClickHouse in Phase 1. Multi-cluster support arrives in Phase 4."
      />
      <div style={{ maxWidth: 720 }}>
        {testResult && !testResult.connected && message && (
          <div
            className="sg-card"
            style={{
              marginBottom: 16,
              padding: 16,
              background: 'var(--status-danger-bg)',
              borderColor: 'var(--status-danger)',
            }}
          >
            <p style={{ margin: 0, fontSize: 13.5, color: 'var(--status-danger)' }}>{message}</p>
          </div>
        )}
        {(cluster?.connected || testResult?.connected) && (
          <div
            className="sg-card"
            style={{
              marginBottom: 16,
              padding: 16,
              background: 'var(--status-success-bg)',
              borderColor: 'var(--status-success)',
            }}
          >
            <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
              <IconCheck size={18} style={{ color: 'var(--status-success)' }} />
              <div style={{ flex: 1, fontSize: 13.5, fontWeight: 500, color: 'var(--status-success)' }}>
                Connected to ClickHouse {testResult?.version || cluster?.version || ''}
              </div>
              <Btn size="sm" icon={<IconRefresh size={12} />} onClick={() => testMut.mutate()}>
                Test again
              </Btn>
            </div>
          </div>
        )}
        {message && !(testResult && !testResult.connected) && (
          <p
            style={{
              fontSize: 13,
              color: message.includes('updated') ? 'var(--status-success)' : 'var(--status-danger)',
              marginBottom: 12,
            }}
          >
            {message}
          </p>
        )}
        <div className="sg-card">
          <div className="sg-card-head">
            <h2>Connection details</h2>
            <span style={{ marginLeft: 'auto', fontSize: 12, color: 'var(--text-muted)' }}>cluster: default</span>
          </div>
          <div style={{ padding: 20, display: 'grid', gridTemplateColumns: '2fr 1fr', gap: 16 }}>
            <div>
              <label style={{ fontSize: 12.5, color: 'var(--text-secondary)', display: 'block', marginBottom: 6 }}>Host</label>
              <input className="sg-input sg-mono" value={host} onChange={(e) => setHost(e.target.value)} disabled={!isAdmin} />
            </div>
            <div>
              <label style={{ fontSize: 12.5, color: 'var(--text-secondary)', display: 'block', marginBottom: 6 }}>
                Port
              </label>
              <input
                className="sg-input sg-mono"
                type="number"
                value={port}
                onChange={(e) => setPort(Number(e.target.value) || 9000)}
                disabled={!isAdmin}
              />
              <p style={{ fontSize: 11.5, color: 'var(--text-muted)', margin: '6px 0 0' }}>
                Native protocol (default 9000), not HTTP 8123
              </p>
            </div>
            <div style={{ gridColumn: 'span 2' }}>
              <label style={{ fontSize: 12.5, color: 'var(--text-secondary)', display: 'block', marginBottom: 6 }}>Default database</label>
              <input className="sg-input sg-mono" value={database} onChange={(e) => setDatabase(e.target.value)} disabled={!isAdmin} />
            </div>
            <div>
              <label style={{ fontSize: 12.5, color: 'var(--text-secondary)', display: 'block', marginBottom: 6 }}>Username</label>
              <input className="sg-input sg-mono" value={username} onChange={(e) => setUsername(e.target.value)} disabled={!isAdmin} />
            </div>
            <div>
              <label style={{ fontSize: 12.5, color: 'var(--text-secondary)', display: 'block', marginBottom: 6 }}>Password</label>
              <div style={{ position: 'relative' }}>
                <input
                  className="sg-input sg-mono"
                  type="password"
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  placeholder={cluster?.has_password ? 'Leave blank to keep' : ''}
                  disabled={!isAdmin}
                />
                <IconEye size={14} style={{ position: 'absolute', right: 10, top: '50%', transform: 'translateY(-50%)', color: 'var(--text-muted)' }} />
              </div>
            </div>
            <div style={{ gridColumn: '1 / -1' }}>
              <label style={{ fontSize: 13, display: 'flex', alignItems: 'center', gap: 8, color: 'var(--text-secondary)' }}>
                <input type="checkbox" checked={secure} onChange={(e) => setSecure(e.target.checked)} disabled={!isAdmin} />
                Verify TLS certificate (recommended)
              </label>
            </div>
            <div style={{ gridColumn: '1 / -1', fontSize: 12.5, color: 'var(--text-secondary)', display: 'flex', gap: 6 }}>
              <IconChevronRight size={12} /> Advanced settings
            </div>
            <div style={{ gridColumn: '1 / -1', display: 'flex', gap: 8, flexWrap: 'wrap' }}>
              <Btn icon={<IconConnection size={14} />} onClick={() => testMut.mutate()} disabled={testMut.isPending}>
                Test connection
              </Btn>
              {isAdmin && (
                <Btn variant="primary" onClick={() => saveMut.mutate()} disabled={saveMut.isPending}>
                  Save changes
                </Btn>
              )}
              <span style={{ marginLeft: 'auto', fontSize: 12, color: 'var(--text-muted)', display: 'flex', alignItems: 'center' }}>
                <IconLock size={11} style={{ marginRight: 4 }} />
                {isAdmin ? 'Admin only' : 'View only'}
              </span>
            </div>
          </div>
        </div>
      </div>
    </>
  );
}
