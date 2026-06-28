import type { ReactNode } from 'react';
import { Btn } from './Btn';

interface ConfirmDialogProps {
  open: boolean;
  title: string;
  message: ReactNode;
  confirmLabel?: string;
  cancelLabel?: string;
  variant?: 'danger' | 'primary';
  loading?: boolean;
  onConfirm: () => void;
  onCancel: () => void;
}

export function ConfirmDialog({
  open,
  title,
  message,
  confirmLabel = 'Confirm',
  cancelLabel = 'Cancel',
  variant = 'primary',
  loading = false,
  onConfirm,
  onCancel,
}: ConfirmDialogProps) {
  if (!open) return null;

  const titleId = 'confirm-dialog-title';

  return (
    <div className="sg-modal-backdrop" role="presentation" onClick={onCancel}>
      <div
        className="sg-card sg-modal"
        role="alertdialog"
        aria-labelledby={titleId}
        aria-modal="true"
        onClick={(e) => e.stopPropagation()}
        style={{ maxWidth: 420, padding: 24 }}
      >
        <h2 id={titleId} style={{ margin: '0 0 8px', fontSize: 18 }}>
          {title}
        </h2>
        <div style={{ margin: '0 0 20px', fontSize: 13, color: 'var(--text-secondary)' }}>
          {message}
        </div>
        <div style={{ display: 'flex', gap: 8, justifyContent: 'flex-end' }}>
          <Btn variant="ghost" onClick={onCancel} disabled={loading}>
            {cancelLabel}
          </Btn>
          <Btn variant={variant} onClick={onConfirm} disabled={loading}>
            {loading ? 'Working…' : confirmLabel}
          </Btn>
        </div>
      </div>
    </div>
  );
}
