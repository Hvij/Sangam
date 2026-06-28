import { useRef, useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { api } from '@/api/client';
import { Btn } from '@/components/sangam/Btn';
import { EmptyState } from '@/components/EmptyState';

export function GoogleSheetsCredentialsPanel() {
  const qc = useQueryClient();
  const fileRef = useRef<HTMLInputElement>(null);
  const { data, isLoading } = useQuery({
    queryKey: ['google-sheets-connections'],
    queryFn: () => api.listGoogleSheetsConnections(),
  });

  const [name, setName] = useState('');
  const [jsonText, setJsonText] = useState('');
  const [error, setError] = useState<string | null>(null);

  const create = useMutation({
    mutationFn: () => api.createGoogleSheetsConnection({ name, service_account_json: jsonText }),
    onSuccess: () => {
      setName('');
      setJsonText('');
      if (fileRef.current) fileRef.current.value = '';
      setError(null);
      qc.invalidateQueries({ queryKey: ['google-sheets-connections'] });
    },
    onError: (e) => setError((e as Error).message),
  });
  const del = useMutation({
    mutationFn: (id: string) => api.deleteGoogleSheetsConnection(id),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['google-sheets-connections'] }),
  });

  function handleFile(file: File | undefined) {
    if (!file) return;
    setError(null);
    const reader = new FileReader();
    reader.onload = () => {
      const text = String(reader.result ?? '');
      try {
        JSON.parse(text);
        setJsonText(text);
      } catch {
        setError('Uploaded file is not valid JSON');
        setJsonText('');
      }
    };
    reader.readAsText(file);
  }

  const canSave = !!name && !!jsonText;

  return (
    <section style={{ marginTop: 32, paddingTop: 32, borderTop: '1px solid var(--border-default)' }}>
      <h2 style={{ fontSize: 18, fontWeight: 500, margin: '0 0 6px' }}>Google Sheets</h2>
      <p style={{ fontSize: 13, color: 'var(--text-secondary)', margin: '0 0 16px', maxWidth: 560 }}>
        Service-account JSON profiles used by Google Sheets pipelines. Share each spreadsheet with the service account
        email before previewing or syncing.
      </p>
      <div className="sg-card" style={{ padding: 16, marginBottom: 16 }}>
        <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 12 }}>
          <Field label="Profile name" value={name} onChange={setName} placeholder="analytics-reader" />
          <div>
            <label style={{ fontSize: 12.5, color: 'var(--text-secondary)', display: 'block', marginBottom: 6 }}>
              Service account JSON
            </label>
            <input
              ref={fileRef}
              className="sg-input"
              type="file"
              accept=".json,application/json"
              onChange={(e) => handleFile(e.target.files?.[0])}
            />
            {jsonText && (
              <p style={{ fontSize: 12, color: 'var(--text-muted)', marginTop: 6 }}>JSON loaded ({jsonText.length} bytes)</p>
            )}
          </div>
        </div>
        <div style={{ marginTop: 12 }}>
          <Btn variant="primary" disabled={!canSave || create.isPending} onClick={() => create.mutate()}>
            Save connection
          </Btn>
        </div>
        {error && <p style={{ color: 'var(--status-danger)', marginTop: 8, fontSize: 13 }}>{error}</p>}
      </div>
      {isLoading ? null : !data?.items?.length ? (
        <EmptyState
          title="No Google Sheets connections"
          description="Upload a Google Cloud service-account JSON key. The service account must have read access to target spreadsheets."
        />
      ) : (
        <table className="sg-table">
          <thead>
            <tr>
              <th>Profile</th>
              <th>Service account</th>
              <th />
            </tr>
          </thead>
          <tbody>
            {data.items.map((c) => (
              <tr key={c.id}>
                <td>
                  <strong>{c.name}</strong>
                </td>
                <td>
                  <code style={{ fontSize: 12 }}>{c.service_account_email}</code>
                </td>
                <td>
                  <Btn
                    variant="ghost"
                    size="sm"
                    onClick={() => {
                      if (confirm(`Delete connection ${c.name}?`)) del.mutate(c.id);
                    }}
                  >
                    Delete
                  </Btn>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </section>
  );
}

function Field({
  label,
  value,
  onChange,
  placeholder,
}: {
  label: string;
  value: string;
  onChange: (v: string) => void;
  placeholder?: string;
}) {
  return (
    <div>
      <label style={{ fontSize: 12.5, color: 'var(--text-secondary)', display: 'block', marginBottom: 6 }}>{label}</label>
      <input
        className="sg-input"
        type="text"
        value={value}
        onChange={(e) => onChange(e.target.value)}
        placeholder={placeholder}
      />
    </div>
  );
}
