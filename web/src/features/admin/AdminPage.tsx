import { NavLink, Navigate, useParams } from 'react-router-dom';
import { PageHead } from '@/components/sangam/PageHead';
import type { User } from '@/api/client';
import {
  ADMIN_TABS,
  defaultAdminTab,
  isAdminTabId,
  type AdminTabId,
  visibleAdminTabs,
} from './adminTabs';
import { AdminCredentialsTab } from './tabs/AdminCredentialsTab';
import { AdminRoadmapTab } from './tabs/AdminRoadmapTab';
import { AdminSystemTab } from './tabs/AdminSystemTab';
import { AdminClickHouseTab } from './tabs/AdminClickHouseTab';
import { AdminUsersTab } from './tabs/AdminUsersTab';
import { AdminTokensTab } from './tabs/AdminTokensTab';

interface AdminPageProps {
  user: User;
}

export function AdminPage({ user }: AdminPageProps) {
  const { tab: tabParam } = useParams<{ tab?: string }>();
  const tabs = visibleAdminTabs(user.role);
  const fallback = defaultAdminTab(user.role);
  const tab: AdminTabId = isAdminTabId(tabParam) ? tabParam : fallback;

  const current = ADMIN_TABS.find((t) => t.id === tab);
  if (!current || (current.adminOnly && user.role !== 'admin')) {
    return <Navigate to={`/admin/${fallback}`} replace />;
  }

  const isAdmin = user.role === 'admin';

  return (
    <div>
      <PageHead
        title="Administration"
        desc={
          isAdmin
            ? 'Credentials, team access, and system configuration. Phase 1 features are live; later phases appear under Roadmap.'
            : 'View the active ClickHouse connection and manage your API tokens.'
        }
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
        {tabs.map((t) => (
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
      {tab === 'clickhouse' && <AdminClickHouseTab user={user} embedded />}
      {tab === 'users' && <AdminUsersTab user={user} embedded />}
      {tab === 'tokens' && <AdminTokensTab embedded />}
      {tab === 'system' && <AdminSystemTab />}
      {tab === 'roadmap' && <AdminRoadmapTab />}
    </div>
  );
}
