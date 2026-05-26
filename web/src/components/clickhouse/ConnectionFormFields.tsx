import { IconEye } from '@tabler/icons-react';

export interface ConnectionFormValues {
  host: string;
  port: number;
  database: string;
  username: string;
  password: string;
  secure: boolean;
}

interface ConnectionFormFieldsProps {
  values: ConnectionFormValues;
  onChange: (patch: Partial<ConnectionFormValues>) => void;
  disabled?: boolean;
  hasStoredPassword?: boolean;
}

export function ConnectionFormFields({
  values,
  onChange,
  disabled,
  hasStoredPassword,
}: ConnectionFormFieldsProps) {
  return (
    <div style={{ display: 'grid', gridTemplateColumns: '2fr 1fr', gap: 16 }}>
      <div>
        <label style={{ fontSize: 12.5, color: 'var(--text-secondary)', display: 'block', marginBottom: 6 }}>
          Host
        </label>
        <input
          className="sg-input sg-mono"
          value={values.host}
          onChange={(e) => onChange({ host: e.target.value })}
          disabled={disabled}
          placeholder="ch-1.internal.example.com"
        />
      </div>
      <div>
        <label style={{ fontSize: 12.5, color: 'var(--text-secondary)', display: 'block', marginBottom: 6 }}>
          Port
        </label>
        <input
          className="sg-input sg-mono"
          type="number"
          value={values.port}
          onChange={(e) => onChange({ port: Number(e.target.value) || 9000 })}
          disabled={disabled}
        />
        <p style={{ fontSize: 11.5, color: 'var(--text-muted)', margin: '6px 0 0' }}>
          Native protocol (9000), not HTTP 8123
        </p>
      </div>
      <div style={{ gridColumn: 'span 2' }}>
        <label style={{ fontSize: 12.5, color: 'var(--text-secondary)', display: 'block', marginBottom: 6 }}>
          Default database
        </label>
        <input
          className="sg-input sg-mono"
          value={values.database}
          onChange={(e) => onChange({ database: e.target.value })}
          disabled={disabled}
        />
      </div>
      <div>
        <label style={{ fontSize: 12.5, color: 'var(--text-secondary)', display: 'block', marginBottom: 6 }}>
          Username
        </label>
        <input
          className="sg-input sg-mono"
          value={values.username}
          onChange={(e) => onChange({ username: e.target.value })}
          disabled={disabled}
        />
      </div>
      <div>
        <label style={{ fontSize: 12.5, color: 'var(--text-secondary)', display: 'block', marginBottom: 6 }}>
          Password
        </label>
        <div style={{ position: 'relative' }}>
          <input
            className="sg-input sg-mono"
            type="password"
            value={values.password}
            onChange={(e) => onChange({ password: e.target.value })}
            placeholder={hasStoredPassword ? 'Leave blank to keep' : ''}
            disabled={disabled}
          />
          <IconEye
            size={14}
            style={{
              position: 'absolute',
              right: 10,
              top: '50%',
              transform: 'translateY(-50%)',
              color: 'var(--text-muted)',
              pointerEvents: 'none',
            }}
          />
        </div>
      </div>
      <div style={{ gridColumn: '1 / -1' }}>
        <label style={{ fontSize: 13, display: 'flex', alignItems: 'center', gap: 8, color: 'var(--text-secondary)' }}>
          <input
            type="checkbox"
            checked={values.secure}
            onChange={(e) => onChange({ secure: e.target.checked, port: e.target.checked && values.port === 9000 ? 9440 : values.port })}
            disabled={disabled}
          />
          Use TLS (native port 9440 for remote production)
        </label>
        {values.secure && (
          <p style={{ fontSize: 11.5, color: 'var(--text-muted)', margin: '6px 0 0 24px' }}>
            Encrypted native protocol. Disable for local dev on port 9000.
          </p>
        )}
      </div>
    </div>
  );
}
