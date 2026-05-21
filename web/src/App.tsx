import { useQuery, useQueryClient } from '@tanstack/react-query';
import { Navigate, Route, Routes, useLocation, useNavigate } from 'react-router-dom';
import { api } from '@/api/client';
import { ChangePasswordPage } from '@/features/auth/ChangePasswordPage';
import { LoginPage } from '@/features/auth/LoginPage';
import { ClusterNotConfiguredPage } from '@/features/auth/ClusterNotConfiguredPage';
import { PlaceholderPage } from '@/features/placeholder/PlaceholderPage';
import { SettingsClickHousePage } from '@/features/settings/SettingsClickHousePage';
import { SettingsUsersPage } from '@/features/settings/SettingsUsersPage';
import { SettingsLayout } from '@/layouts/SettingsLayout';
import { TableDetailPage } from '@/features/tables/TableDetailPage';
import { TablesListPage } from '@/features/tables/TablesListPage';
import { MVListPage } from '@/features/mv/MVListPage';
import { MVDetailPage } from '@/features/mv/MVDetailPage';
import { NewMVWizard } from '@/features/mv/NewMVWizard';
import { WorkflowListPage } from '@/features/workflows/WorkflowListPage';
import { WorkflowDetailPage } from '@/features/workflows/WorkflowDetailPage';
import { NewWorkflowPage } from '@/features/workflows/NewWorkflowPage';
import { RunDetailPage } from '@/features/workflows/RunDetailPage';
import { PipelineListPage } from '@/features/pipelines/PipelineListPage';
import { KafkaWizard } from '@/features/pipelines/KafkaWizard';
import { S3Wizard } from '@/features/pipelines/S3Wizard';
import { PipelineDetailPage } from '@/features/pipelines/PipelineDetailPage';
import { OptimizerPage } from '@/features/optimizer/OptimizerPage';
import { SlowQueriesPage } from '@/features/queries/SlowQueriesPage';
import { ExplainPage } from '@/features/queries/ExplainPage';
import { AuditLogPage } from '@/features/audit/AuditLogPage';
import { SettingsKafkaBrokersPage } from '@/features/settings/SettingsKafkaBrokersPage';
import { SettingsS3BucketsPage } from '@/features/settings/SettingsS3BucketsPage';
import { CommandPalette } from '@/components/CommandPalette';
import { AppShell } from '@/layouts/AppShell';

function ProtectedRoutes() {
  const navigate = useNavigate();
  const location = useLocation();
  const qc = useQueryClient();

  const { data: user, isLoading, error } = useQuery({
    queryKey: ['me'],
    queryFn: () => api.me(),
    retry: false,
  });

  const { data: cluster, isLoading: clusterLoading } = useQuery({
    queryKey: ['cluster', 'default'],
    queryFn: () => api.getCluster(),
    enabled: !!user && !user.must_change_password,
    retry: false,
  });

  async function handleLogout() {
    await api.logout();
    qc.clear();
    navigate('/login');
  }

  if (isLoading) {
    return (
      <div className="sg-frame" style={{ alignItems: 'center', justifyContent: 'center' }}>
        <p style={{ color: 'var(--text-muted)' }}>Loading…</p>
      </div>
    );
  }

  if (error || !user) {
    return <Navigate to="/login" replace />;
  }

  if (user.must_change_password) {
    return (
      <Routes>
        <Route path="/auth/change-password" element={<ChangePasswordPage />} />
        <Route path="*" element={<Navigate to="/auth/change-password" replace />} />
      </Routes>
    );
  }

  // ClickHouse-not-configured guard. Admins are pushed to Settings; others see a friendly stub.
  const isOnSettings = location.pathname.startsWith('/settings');
  if (!clusterLoading && cluster && !cluster.configured) {
    if (user.role === 'admin' && !isOnSettings) {
      return <Navigate to="/settings/clickhouse" replace />;
    }
    if (user.role !== 'admin' && !isOnSettings) {
      return (
        <Routes>
          <Route element={<AppShell user={user} onLogout={handleLogout} />}>
            <Route path="*" element={<ClusterNotConfiguredPage />} />
          </Route>
        </Routes>
      );
    }
  }

  return (
    <>
      <CommandPalette />
      <Routes>
        <Route element={<AppShell user={user} onLogout={handleLogout} />}>
          <Route index element={<Navigate to="/tables" replace />} />
          <Route path="/tables" element={<TablesListPage />} />
          <Route path="/tables/:database/:table" element={<TableDetailPage />} />

          <Route path="/materialized-views" element={<MVListPage />} />
          <Route path="/materialized-views/new" element={<NewMVWizard />} />
          <Route path="/materialized-views/:database/:name" element={<MVDetailPage />} />

          <Route path="/workflows" element={<WorkflowListPage />} />
          <Route path="/workflows/new" element={<NewWorkflowPage />} />
          <Route path="/workflows/:id" element={<WorkflowDetailPage />} />
          <Route path="/workflows/:id/runs/:runId" element={<RunDetailPage />} />

          <Route path="/pipelines" element={<PipelineListPage />} />
          <Route path="/pipelines/new/kafka" element={<KafkaWizard />} />
          <Route path="/pipelines/new/s3" element={<S3Wizard />} />
          <Route path="/pipelines/:id" element={<PipelineDetailPage />} />

          <Route path="/queries" element={<SlowQueriesPage />} />
          <Route path="/queries/explain" element={<ExplainPage />} />

          <Route path="/optimizer" element={<OptimizerPage />} />
          <Route path="/audit-log" element={<AuditLogPage />} />

          <Route path="/settings" element={<SettingsLayout user={user} />}>
            <Route index element={<Navigate to="/settings/clickhouse" replace />} />
            <Route path="clickhouse" element={<SettingsClickHousePage user={user} />} />
            <Route
              path="users"
              element={
                user.role === 'admin' ? (
                  <SettingsUsersPage user={user} />
                ) : (
                  <Navigate to="/settings/clickhouse" replace />
                )
              }
            />
            <Route
              path="kafka-brokers"
              element={
                user.role === 'admin' ? (
                  <SettingsKafkaBrokersPage />
                ) : (
                  <Navigate to="/settings/clickhouse" replace />
                )
              }
            />
            <Route
              path="s3-buckets"
              element={
                user.role === 'admin' ? (
                  <SettingsS3BucketsPage />
                ) : (
                  <Navigate to="/settings/clickhouse" replace />
                )
              }
            />
          </Route>

          <Route path="*" element={<PlaceholderPage section="404" />} />
        </Route>
        <Route path="/auth/change-password" element={<Navigate to="/tables" replace />} />
      </Routes>
    </>
  );
}

export function App() {
  const qc = useQueryClient();

  const { data: user, isLoading } = useQuery({
    queryKey: ['me'],
    queryFn: () => api.me(),
    retry: false,
  });

  return (
    <Routes>
      <Route
        path="/login"
        element={
          user && !isLoading ? (
            <Navigate to={user.must_change_password ? '/auth/change-password' : '/tables'} replace />
          ) : (
            <LoginPage
              onLogin={() => {
                qc.invalidateQueries({ queryKey: ['me'] });
              }}
            />
          )
        }
      />
      <Route
        path="/auth/change-password"
        element={
          isLoading ? null : user ? (
            <ChangePasswordPage />
          ) : (
            <Navigate to="/login" replace />
          )
        }
      />
      <Route path="/*" element={<ProtectedRoutes />} />
    </Routes>
  );
}
