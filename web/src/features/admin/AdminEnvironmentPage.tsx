import { Pill } from '@/components/sangam/Pill';

const ENV_ROWS: [string, string, 'set' | 'unset'][] = [
  ['SANGAM_DB_URL', 'postgres://… (from .env)', 'set'],
  ['SANGAM_ENCRYPTION_KEY', '32-byte key loaded at boot', 'set'],
  ['SANGAM_BOOTSTRAP_ADMIN_EMAIL', 'Bootstrap admin email', 'set'],
  ['SANGAM_BOOTSTRAP_ADMIN_PASSWORD', 'Synced on every backend restart', 'set'],
  ['SANGAM_SESSION_SECRET', 'Session signing key', 'set'],
  ['SANGAM_DOCKER_HOST_ALIAS', 'Rewrites localhost → host from Docker', 'set'],
  ['SANGAM_OTLP_ENDPOINT', 'Optional telemetry', 'unset'],
  ['LINEAGE_EXTERNAL_URL', 'Optional deep links', 'unset'],
];

export function AdminEnvironmentPage() {
  return (
    <div className="sg-card" style={{ overflow: 'hidden' }}>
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
  );
}
