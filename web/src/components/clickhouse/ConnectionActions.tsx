import { IconCheck, IconConnection, IconLock } from '@tabler/icons-react';
import { Btn } from '@/components/sangam/Btn';

interface ConnectionActionsProps {
  onTest: () => void;
  onSave?: () => void;
  testPending?: boolean;
  savePending?: boolean;
  canSave?: boolean;
  saveLabel?: string;
  adminOnlyHint?: boolean;
}

export function ConnectionActions({
  onTest,
  onSave,
  testPending,
  savePending,
  canSave = true,
  saveLabel = 'Save changes',
  adminOnlyHint,
}: ConnectionActionsProps) {
  return (
    <div
      style={{
        gridColumn: '1 / -1',
        display: 'flex',
        gap: 8,
        flexWrap: 'wrap',
        marginTop: 4,
        borderTop: '1px solid var(--border-default)',
        paddingTop: 16,
      }}
    >
      <Btn icon={<IconConnection size={14} />} onClick={onTest} disabled={testPending}>
        {testPending ? 'Testing…' : 'Test connection'}
      </Btn>
      {onSave && canSave && (
        <Btn variant="primary" icon={<IconCheck size={14} />} onClick={onSave} disabled={savePending}>
          {savePending ? 'Saving…' : saveLabel}
        </Btn>
      )}
      {adminOnlyHint && (
        <span
          style={{
            marginLeft: 'auto',
            fontSize: 12,
            color: 'var(--text-muted)',
            display: 'flex',
            alignItems: 'center',
            gap: 4,
          }}
        >
          <IconLock size={11} />
          View only
        </span>
      )}
    </div>
  );
}
