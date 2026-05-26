import { NavLink, Navigate, useParams } from 'react-router-dom';
import { PageHead } from '@/components/sangam/PageHead';
import type { User } from '@/api/client';
import { ADMIN_TABS, isAdminTabId, type AdminTabId } from './adminTabs';
import { AdminCredentialsTab } from './tabs/AdminCredentialsTab';
import { AdminRoadmapTab } from './tabs/AdminRoadmapTab';
import { SettingsUsersPage } from '@/features/settings/SettingsUsersPage';
import { SettingsApiTokensPage } from '@/features/settings/SettingsApiTokensPage';
import { AdminEnvironmentPage } from './AdminEnvironmentPage';

interface AdminPageProps {
  user: User;
}

export function AdminPage({ user }: AdminPageProps) {
  const { tab: tabParam } = useParams<{ tab?: string }>();
  const tab: AdminTabId = isAdminTabId(tabParam) ? tabParam : 'credentials';

  const current = ADMIN_TABS.find((t) => t.id === tab)!;
  if (current.adminOnly && user.role !== 'admin') {
    return <Navigate to="/admin/credentials" replace />;
  }

  return (
    <div>
      <PageHead
        title="Administration"
        desc="Credentials, team access, and system configuration. Phase 1 features are live; later phases appear under Roadmap."
      />

      <nav
        style={{
          display: 'flex',
          gap: 4,
          marginBottom: 24,
          borderBottom: '1px solid var(--border-default)',
          flexWrap: 'wrap',
        }}
      >
        {ADMIN_TABS.filter((t) => !t.adminOnly || user.role === 'admin').map((t) => (
          <NavLink
            key={t.id}
            to={`/admin/${t.id}`}
            className={({ isActive }) => `sg-nav-item ${isActive ? 'active' : ''}`}
            style={({ isActive }) => ({
              textDecoration: 'none',
              borderRadius: 'var(--radius-md) var(--radius-md) 0 0',
              borderBottom: isActive ? '2px solid var(--accent-primary)' : '2px solid transparent',
              marginBottom: -1,
              padding: '8px 14px',
            })}
          >
            {t.label}
          </NavLink>
        ))}
      </nav>

      {tab === 'credentials' && <AdminCredentialsTab />}
      {tab === 'users' && <SettingsUsersPage user={user} embedded />}
      {tab === 'tokens' && <SettingsApiTokensPage embedded />}
      {tab === 'environment' && <AdminEnvironmentPage />}
      {tab === 'roadmap' && <AdminRoadmapTab />}
    </div>
  );
}
