import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { IconKey } from '@tabler/icons-react';
import { useState } from 'react';
import { ApiError, api, type APITokenItem } from '@/api/client';
import { Btn } from '@/components/sangam/Btn';
import { EmptyState } from '@/components/EmptyState';
import { PageHead } from '@/components/sangam/PageHead';
import { Pill } from '@/components/sangam/Pill';

interface AdminTokensTabProps {
  embedded?: boolean;
}

function formatWhen(iso?: string) {
  if (!iso) return '—';
  return new Date(iso).toLocaleString();
}

export function AdminTokensTab({ embedded = false }: AdminTokensTabProps = {}) {
  const qc = useQueryClient();
  const { data, isLoading } = useQuery({
    queryKey: ['api-tokens'],
    queryFn: () => api.listAPITokens(),
  });

  const [message, setMessage] = useState('');
  const [showCreate, setShowCreate] = useState(false);
  const [name, setName] = useState('');
  const [scope, setScope] = useState<'read_only' | 'read_write'>('read_write');
  const [expiresInDays, setExpiresInDays] = useState('');
  const [issuedToken, setIssuedToken] = useState<string | null>(null);
  const [revokeTarget, setRevokeTarget] = useState<APITokenItem | null>(null);

  const createMut = useMutation({
    mutationFn: () =>
      api.createAPIToken({
        name,
        scope,
        expires_in_days: expiresInDays ? Number(expiresInDays) : undefined,
      }),
    onSuccess: (res) => {
      qc.invalidateQueries({ queryKey: ['api-tokens'] });
      setShowCreate(false);
      setName('');
      setExpiresInDays('');
      setIssuedToken(res.token);
      setMessage('');
    },
    onError: (err) => {
      if (err instanceof ApiError) setMessage(err.problem.detail || err.message);
    },
  });

  const revokeMut = useMutation({
    mutationFn: (id: string) => api.revokeAPIToken(id),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['api-tokens'] });
      setRevokeTarget(null);
      setMessage('Token revoked.');
    },
    onError: (err) => {
      if (err instanceof ApiError) setMessage(err.problem.detail || err.message);
    },
  });

  const copyToken = async () => {
    if (!issuedToken) return;
    try {
      await navigator.clipboard.writeText(issuedToken);
      setMessage('Token copied to clipboard.');
    } catch {
      setMessage('Copy failed — select and copy the token manually.');
    }
  };

  return (
    <>
      {!embedded ? (
        <PageHead
          title="API tokens"
          desc="Personal access tokens for automation. Tokens are shown once at creation."
          actions={
            <Btn variant="primary" onClick={() => setShowCreate(true)}>
              + Issue token
            </Btn>
          }
        />
      ) : (
        <div style={{ display: 'flex', justifyContent: 'flex-end', marginBottom: 16 }}>
          <Btn variant="primary" onClick={() => setShowCreate(true)}>
            + Issue token
          </Btn>
        </div>
      )}

      {message && (
        <p style={{ fontSize: 13, color: 'var(--text-secondary)', marginBottom: 16 }}>{message}</p>
      )}

      {!isLoading && (data?.items.length ?? 0) === 0 ? (
        <EmptyState
          illustration={<IconKey size={48} stroke={1.25} style={{ color: 'var(--text-muted)' }} />}
          title="No API tokens yet"
          description="Issue a token for scripts, CI, or other non-browser clients. Use read_only when you only need to fetch data."
        />
      ) : (
        <div className="sg-card" style={{ overflow: 'hidden' }}>
          <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 13 }}>
            <thead>
              <tr style={{ borderBottom: '1px solid var(--border-subtle)', textAlign: 'left' }}>
                <th style={{ padding: '12px 16px', fontWeight: 500, color: 'var(--text-secondary)' }}>Name</th>
                <th style={{ padding: '12px 16px', fontWeight: 500, color: 'var(--text-secondary)' }}>Scope</th>
                <th style={{ padding: '12px 16px', fontWeight: 500, color: 'var(--text-secondary)' }}>Last used</th>
                <th style={{ padding: '12px 16px', fontWeight: 500, color: 'var(--text-secondary)' }}>Expires</th>
                <th style={{ padding: '12px 16px', fontWeight: 500, color: 'var(--text-secondary)' }}>Created</th>
                <th style={{ padding: '12px 16px', width: 100 }} />
              </tr>
            </thead>
            <tbody>
              {isLoading && (
                <tr>
                  <td colSpan={6} style={{ padding: 24, color: 'var(--text-muted)' }}>
                    Loading…
                  </td>
                </tr>
              )}
              {data?.items.map((token) => (
                <tr key={token.id} style={{ borderBottom: '1px solid var(--border-subtle)' }}>
                  <td style={{ padding: '12px 16px' }}>{token.name}</td>
                  <td style={{ padding: '12px 16px' }}>
                    <Pill
                      kind={token.scope === 'read_write' ? 'success' : 'neutral'}
                      label={token.scope === 'read_write' ? 'Read & write' : 'Read only'}
                    />
                  </td>
                  <td style={{ padding: '12px 16px', color: 'var(--text-secondary)' }}>
                    {formatWhen(token.last_used_at)}
                  </td>
                  <td style={{ padding: '12px 16px', color: 'var(--text-secondary)' }}>
                    {formatWhen(token.expires_at)}
                  </td>
                  <td style={{ padding: '12px 16px', color: 'var(--text-secondary)' }}>
                    {formatWhen(token.created_at)}
                  </td>
                  <td style={{ padding: '12px 16px', textAlign: 'right' }}>
                    <Btn variant="ghost" onClick={() => setRevokeTarget(token)}>
                      Revoke
                    </Btn>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      {showCreate && (
        <div className="sg-modal-backdrop" role="presentation" onClick={() => setShowCreate(false)}>
          <div
            className="sg-card sg-modal"
            role="dialog"
            aria-labelledby="issue-token-title"
            onClick={(e) => e.stopPropagation()}
            style={{ maxWidth: 440, padding: 24 }}
          >
            <h2 id="issue-token-title" style={{ margin: '0 0 8px', fontSize: 18 }}>
              Issue API token
            </h2>
            <p style={{ margin: '0 0 20px', fontSize: 13, color: 'var(--text-secondary)' }}>
              The secret is shown once. Store it securely — it cannot be retrieved later.
            </p>
            <label style={{ display: 'block', marginBottom: 12, fontSize: 13 }}>
              Name
              <input
                className="sg-input"
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder="ci-deploy"
                style={{ display: 'block', width: '100%', marginTop: 6 }}
              />
            </label>
            <label style={{ display: 'block', marginBottom: 12, fontSize: 13 }}>
              Scope
              <select
                className="sg-input"
                value={scope}
                onChange={(e) => setScope(e.target.value as 'read_only' | 'read_write')}
                style={{ display: 'block', width: '100%', marginTop: 6 }}
              >
                <option value="read_write">Read & write (respects your role)</option>
                <option value="read_only">Read only</option>
              </select>
            </label>
            <label style={{ display: 'block', marginBottom: 20, fontSize: 13 }}>
              Expires in days (optional)
              <input
                className="sg-input"
                type="number"
                min={1}
                value={expiresInDays}
                onChange={(e) => setExpiresInDays(e.target.value)}
                placeholder="Never"
                style={{ display: 'block', width: '100%', marginTop: 6 }}
              />
            </label>
            <div style={{ display: 'flex', gap: 8, justifyContent: 'flex-end' }}>
              <Btn variant="ghost" onClick={() => setShowCreate(false)}>
                Cancel
              </Btn>
              <Btn
                variant="primary"
                disabled={!name.trim() || createMut.isPending}
                onClick={() => createMut.mutate()}
              >
                Issue token
              </Btn>
            </div>
          </div>
        </div>
      )}

      {issuedToken && (
        <div className="sg-modal-backdrop" role="presentation">
          <div
            className="sg-card sg-modal"
            role="dialog"
            aria-labelledby="token-once-title"
            style={{ maxWidth: 520, padding: 24 }}
          >
            <h2 id="token-once-title" style={{ margin: '0 0 8px', fontSize: 18 }}>
              Copy your token now
            </h2>
            <p style={{ margin: '0 0 16px', fontSize: 13, color: 'var(--text-secondary)' }}>
              This is the only time the full token will be displayed.
            </p>
            <code
              style={{
                display: 'block',
                padding: 12,
                background: 'var(--surface-muted)',
                borderRadius: 'var(--radius-md)',
                fontSize: 12,
                wordBreak: 'break-all',
                marginBottom: 16,
              }}
            >
              {issuedToken}
            </code>
            <div style={{ display: 'flex', gap: 8, justifyContent: 'flex-end' }}>
              <Btn variant="ghost" onClick={copyToken}>
                Copy
              </Btn>
              <Btn variant="primary" onClick={() => setIssuedToken(null)}>
                Done
              </Btn>
            </div>
          </div>
        </div>
      )}

      {revokeTarget && (
        <div className="sg-modal-backdrop" role="presentation" onClick={() => setRevokeTarget(null)}>
          <div
            className="sg-card sg-modal"
            role="dialog"
            aria-labelledby="revoke-token-title"
            onClick={(e) => e.stopPropagation()}
            style={{ maxWidth: 420, padding: 24 }}
          >
            <h2 id="revoke-token-title" style={{ margin: '0 0 8px', fontSize: 18 }}>
              Revoke token?
            </h2>
            <p style={{ margin: '0 0 20px', fontSize: 13, color: 'var(--text-secondary)' }}>
              <strong>{revokeTarget.name}</strong> will stop working immediately.
            </p>
            <div style={{ display: 'flex', gap: 8, justifyContent: 'flex-end' }}>
              <Btn variant="ghost" onClick={() => setRevokeTarget(null)}>
                Cancel
              </Btn>
              <Btn
                variant="primary"
                disabled={revokeMut.isPending}
                onClick={() => revokeMut.mutate(revokeTarget.id)}
              >
                Revoke
              </Btn>
            </div>
          </div>
        </div>
      )}
    </>
  );
}
