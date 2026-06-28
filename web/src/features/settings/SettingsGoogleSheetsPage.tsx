import { useRef, useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { api } from '@/api/client';
import { PageHead } from '@/components/sangam/PageHead';
import { Btn } from '@/components/sangam/Btn';
import { EmptyState } from '@/components/EmptyState';

interface SettingsGoogleSheetsPageProps {
  embedded?: boolean;
}

export function SettingsGoogleSheetsPage({ embedded = false }: SettingsGoogleSheetsPageProps = {}) {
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

  return (
    <div>
      {!embedded && (
        <PageHead
          title="Google Sheets"
          desc="Service-account profiles for Google Sheets ingestion. Share spreadsheets with the service account email."
        />
      )}
      {embedded && <h2 style={{ fontSize: 18, fontWeight: 500, marginBottom: 12 }}>Google Sheets</h2>}
      <div className="sg-card" style={{ padding: 18, marginBottom: 16 }}>
        <h3>Add connection</h3>
        <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 12 }}>
          <Field label="Name" value={name} onChange={setName} placeholder="analytics-reader" />
          <div>
            <label style={{ fontSize: 13, color: 'var(--text-muted)' }}>Service account JSON</label>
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
          <Btn variant="primary" disabled={!name || !jsonText} onClick={() => create.mutate()}>
            Add
          </Btn>
        </div>
        {error && <p style={{ color: 'var(--status-danger)', marginTop: 8 }}>{error}</p>}
      </div>

      {isLoading ? null : !data?.items?.length ? (
        <EmptyState
          title="No connections registered"
          description="Upload a Google Cloud service-account JSON key to connect spreadsheets."
        />
      ) : (
        <table className="sg-table">
          <thead>
            <tr>
              <th>Name</th>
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
                  <code>{c.service_account_email}</code>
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
    </div>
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
      <label style={{ fontSize: 13, color: 'var(--text-muted)' }}>{label}</label>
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
