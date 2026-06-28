import { IconCheck } from '@tabler/icons-react';
import { Btn } from '@/components/sangam/Btn';
import { IconRefresh } from '@tabler/icons-react';

interface ConnectionStatusBannerProps {
  connected: boolean;
  version?: string;
  host?: string;
  onTestAgain?: () => void;
  testPending?: boolean;
  errorMessage?: string;
}

export function ConnectionStatusBanner({
  connected,
  version,
  host,
  onTestAgain,
  testPending,
  errorMessage,
}: ConnectionStatusBannerProps) {
  if (errorMessage && !connected) {
    return (
      <div
        className="sg-card"
        style={{
          marginBottom: 16,
          padding: 16,
          background: 'var(--status-danger-bg)',
          borderColor: 'var(--status-danger)',
        }}
      >
        <p style={{ margin: 0, fontSize: 13.5, color: 'var(--status-danger)' }}>{errorMessage}</p>
      </div>
    );
  }

  if (!connected) return null;

  return (
    <div
      className="sg-card"
      style={{
        marginBottom: 16,
        padding: '14px 18px',
        background: 'var(--status-success-bg)',
        borderColor: 'var(--status-success)',
        display: 'flex',
        alignItems: 'center',
        gap: 14,
      }}
    >
      <IconCheck size={18} style={{ color: 'var(--status-success)' }} />
      <div style={{ flex: 1 }}>
        <div style={{ fontSize: 14, fontWeight: 500, color: 'var(--status-success)' }}>
          Connected to ClickHouse {version || ''}
        </div>
        {host && (
          <div style={{ fontSize: 12.5, color: 'var(--text-secondary)', marginTop: 2 }} className="sg-mono">
            {host}
          </div>
        )}
      </div>
      {onTestAgain && (
        <Btn size="sm" icon={<IconRefresh size={12} />} onClick={onTestAgain} disabled={testPending}>
          Test again
        </Btn>
      )}
    </div>
  );
}
