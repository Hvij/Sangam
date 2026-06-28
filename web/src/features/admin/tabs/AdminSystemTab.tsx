import { useQuery } from '@tanstack/react-query';
import { useState, type ReactNode } from 'react';
import { api } from '@/api/client';
import { Btn } from '@/components/sangam/Btn';
import { Pill } from '@/components/sangam/Pill';

const RUNBOOK_ROTATION_URL =
  'https://github.com/Hvij/Sangam/blob/main/docs/operator-runbook.md#4-encryption-key-rotation';

const ENV_ROWS: [string, string, 'set' | 'unset'][] = [
  ['SANGAM_DB_URL', 'postgres://… (from .env)', 'set'],
  ['SANGAM_ENCRYPTION_KEY', '32-byte key loaded at boot', 'set'],
  ['SANGAM_BOOTSTRAP_ADMIN_EMAIL', 'Bootstrap admin email', 'set'],
  ['SANGAM_BOOTSTRAP_ADMIN_PASSWORD', 'Synced on every backend restart', 'set'],
  ['SANGAM_SESSION_SECRET', 'Session signing key', 'set'],
  ['SANGAM_TELEMETRY_ENABLED', 'Opt-in anonymous telemetry (off by default)', 'unset'],
  ['SANGAM_DOCKER_HOST_ALIAS', 'Rewrites localhost → host from Docker', 'set'],
  ['SANGAM_OTLP_ENDPOINT', 'Optional OpenTelemetry export', 'unset'],
  ['LINEAGE_EXTERNAL_URL', 'Optional deep links', 'unset'],
];

function KeyValueRow({
  label,
  hint,
  children,
}: {
  label: string;
  hint?: string;
  children: ReactNode;
}) {
  return (
    <div
      style={{
        display: 'grid',
        gridTemplateColumns: '220px 1fr',
        gap: 16,
        padding: '14px 16px',
        borderBottom: '1px solid var(--border-subtle)',
        alignItems: 'start',
      }}
    >
      <div>
        <div style={{ fontSize: 13, fontWeight: 500, color: 'var(--text-secondary)' }}>{label}</div>
        {hint && (
          <div style={{ fontSize: 12, color: 'var(--text-muted)', marginTop: 4 }}>{hint}</div>
        )}
      </div>
      <div style={{ fontSize: 13.5, color: 'var(--text-primary)' }}>{children}</div>
    </div>
  );
}

export function AdminSystemTab() {
  const [copied, setCopied] = useState(false);

  const { data, isLoading, isError } = useQuery({
    queryKey: ['settings', 'system'],
    queryFn: () => api.getSystemInfo(),
  });

  async function copyBuildSha(sha: string) {
    try {
      await navigator.clipboard.writeText(sha);
      setCopied(true);
      window.setTimeout(() => setCopied(false), 2000);
    } catch {
      // Clipboard may be unavailable; ignore.
    }
  }

  return (
    <div>
      <h2 style={{ fontSize: 15, fontWeight: 600, margin: '0 0 8px' }}>Build info</h2>
      <p style={{ fontSize: 13, color: 'var(--text-muted)', margin: '0 0 12px' }}>
        Version and encryption key fingerprint. The encryption key itself is never shown here.
      </p>

      <div className="sg-card" style={{ overflow: 'hidden', marginBottom: 32 }}>
        {isLoading && (
          <p style={{ padding: 16, margin: 0, color: 'var(--text-muted)', fontSize: 13 }}>Loading…</p>
        )}
        {isError && (
          <p style={{ padding: 16, margin: 0, color: 'var(--status-danger)', fontSize: 13 }}>
            Failed to load system info.
          </p>
        )}
        {data && (
          <>
            <KeyValueRow label="Sangam version">{data.version}</KeyValueRow>
            <KeyValueRow label="Build SHA">
              <span style={{ display: 'inline-flex', alignItems: 'center', gap: 8, flexWrap: 'wrap' }}>
                <code className="sg-mono" style={{ fontSize: 13 }}>
                  {data.build_sha}
                </code>
                <Btn
                  variant="ghost"
                  size="sm"
                  aria-label="Copy build SHA"
                  onClick={() => copyBuildSha(data.build_sha)}
                >
                  {copied ? 'Copied' : 'Copy'}
                </Btn>
              </span>
            </KeyValueRow>
            <KeyValueRow label="Build date">
              <span className="sg-mono" style={{ fontSize: 13 }}>
                {data.build_date}
              </span>
            </KeyValueRow>
            <KeyValueRow
              label="Encryption key fingerprint"
              hint="SHA-256 of SANGAM_ENCRYPTION_KEY — not the key itself."
            >
              <code className="sg-mono" style={{ fontSize: 13, wordBreak: 'break-all' }}>
                {data.encryption_key_fingerprint}
              </code>
              <p style={{ margin: '8px 0 0', fontSize: 12.5, color: 'var(--text-muted)' }}>
                Used to verify backups and restores.{' '}
                <a href={RUNBOOK_ROTATION_URL} style={{ color: 'var(--accent-primary)' }}>
                  Encryption key rotation runbook
                </a>
              </p>
            </KeyValueRow>
          </>
        )}
      </div>

      <h2 style={{ fontSize: 15, fontWeight: 600, margin: '0 0 8px' }}>Environment variables</h2>
      <p style={{ fontSize: 13, color: 'var(--text-muted)', margin: '0 0 12px' }}>
        Runtime configuration loaded from <span className="sg-mono">.env</span> on the host.
      </p>

      <div className="sg-card" style={{ overflow: 'hidden', marginBottom: 32 }}>
        <table className="sg-table">
          <thead>
            <tr>
              <th>Variable</th>
              <th>Description</th>
              <th style={{ width: 80 }}>State</th>
            </tr>
          </thead>
          <tbody>
            {ENV_ROWS.map(([k, v, s]) => (
              <tr key={k}>
                <td>
                  <span className="sg-mono" style={{ fontSize: 12 }}>
                    {k}
                  </span>
                </td>
                <td>
                  <span style={{ fontSize: 12.5, color: 'var(--text-secondary)' }}>{v}</span>
                </td>
                <td>
                  {s === 'set' ? <Pill kind="success" label="set" /> : <Pill kind="neutral" label="unset" />}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
        <div
          style={{
            padding: '10px 14px',
            borderTop: '1px solid var(--border-default)',
            fontSize: 11.5,
            color: 'var(--text-muted)',
          }}
        >
          Edit <span className="sg-mono">.env</span> on the host, then run{' '}
          <span className="sg-mono">docker compose restart backend</span>.
        </div>
      </div>

      <section aria-label="Telemetry settings">
        <h2 style={{ fontSize: 15, fontWeight: 600, margin: '0 0 8px' }}>Telemetry</h2>
        <p style={{ fontSize: 13, color: 'var(--text-muted)', margin: '0 0 12px' }}>
          Opt-in anonymous usage telemetry. Controlled by <span className="sg-mono">SANGAM_TELEMETRY_ENABLED</span>{' '}
          in <span className="sg-mono">.env</span> (off by default).
        </p>
        <div
          className="sg-card"
          style={{
            padding: 16,
            fontSize: 13,
            color: 'var(--text-muted)',
            borderStyle: 'dashed',
          }}
        >
          Runtime toggle UI — coming soon. See{' '}
          <a href="https://github.com/Hvij/Sangam/blob/main/docs/features/19-opt-in-telemetry.md" style={{ color: 'var(--accent-primary)' }}>
            telemetry payload schema (#19)
          </a>
          .
        </div>
      </section>
    </div>
  );
}
