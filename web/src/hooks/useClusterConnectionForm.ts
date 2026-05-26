import { useMutation } from '@tanstack/react-query';
import { useCallback, useState } from 'react';
import { ApiError, api, type Cluster, type ClusterTestResult } from '@/api/client';
import type { ConnectionFormValues } from '@/components/clickhouse/ConnectionFormFields';

const DEFAULT_PORT = 9000;

export function clusterToFormValues(cluster?: Cluster | null): ConnectionFormValues {
  return {
    host: cluster?.host ?? '',
    port: cluster?.port || DEFAULT_PORT,
    database: cluster?.database || 'default',
    username: cluster?.username ?? '',
    password: '',
    secure: cluster?.secure ?? false,
  };
}

export function formToApiBody(values: ConnectionFormValues) {
  return {
    host: values.host.trim(),
    port: values.port,
    database: values.database.trim() || 'default',
    username: values.username.trim(),
    password: values.password || undefined,
    secure: values.secure,
  };
}

function validateForm(values: ConnectionFormValues): string | null {
  if (!values.host.trim()) return 'Host is required';
  if (!values.username.trim()) return 'Username is required';
  if (values.port === 8123 || values.port === 8443) {
    return 'Port 8123/8443 is the HTTP interface — use native port 9000 (or 9440 with TLS)';
  }
  return null;
}

export function useClusterConnectionForm(clusterName: string, cluster?: Cluster | null) {
  const [values, setValues] = useState<ConnectionFormValues>(() => clusterToFormValues(cluster));
  const [testResult, setTestResult] = useState<ClusterTestResult | null>(null);
  const [message, setMessage] = useState('');

  const patchValues = useCallback((patch: Partial<ConnectionFormValues>) => {
    setValues((prev) => ({ ...prev, ...patch }));
    setTestResult(null);
  }, []);

  const syncFromCluster = useCallback((c?: Cluster | null) => {
    setValues(clusterToFormValues(c));
    setTestResult(null);
    setMessage('');
  }, []);

  const testMut = useMutation({
    mutationFn: () => {
      const err = validateForm(values);
      if (err) throw new Error(err);
      const name = clusterName.trim() || 'default';
      return api.testCluster(name, formToApiBody(values));
    },
    onSuccess: (res) => {
      setTestResult(res);
      if (res.connected) setMessage('');
      else setMessage(res.message || 'Connection failed');
    },
    onError: (err) => {
      setTestResult({ connected: false });
      if (err instanceof ApiError) setMessage(err.problem.detail || err.message);
      else if (err instanceof Error) setMessage(err.message);
      else setMessage('Connection test failed');
    },
  });

  return {
    values,
    patchValues,
    syncFromCluster,
    testResult,
    message,
    setMessage,
    testMut,
    validateForm: () => validateForm(values),
    formBody: () => formToApiBody(values),
  };
}
