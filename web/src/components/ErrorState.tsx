import { IconAlertTriangle } from '@tabler/icons-react';
import { Btn } from './sangam/Btn';

interface ErrorStateProps {
  title: string;
  detail?: string;
  requestId?: string;
  onRetry?: () => void;
}

export function ErrorState({ title, detail, requestId, onRetry }: ErrorStateProps) {
  return (
    <div className="sg-empty">
      <IconAlertTriangle size={48} color="var(--status-danger)" stroke={1.5} />
      <h3>{title}</h3>
      {detail && <p>{detail}</p>}
      {requestId && (
        <p className="sg-mono" style={{ fontSize: 12, color: 'var(--text-muted)' }}>
          Request ID: {requestId}
        </p>
      )}
      <div style={{ display: 'flex', gap: 8, justifyContent: 'center' }}>
        {onRetry && (
          <Btn variant="secondary" onClick={onRetry}>
            Retry
          </Btn>
        )}
      </div>
    </div>
  );
}
