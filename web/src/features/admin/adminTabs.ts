export type AdminTabId =
  | 'credentials'
  | 'clickhouse'
  | 'users'
  | 'tokens'
  | 'system'
  | 'roadmap';

export interface AdminTab {
  id: AdminTabId;
  label: string;
  adminOnly?: boolean;
}

export const ADMIN_TABS: AdminTab[] = [
  { id: 'credentials', label: 'Credentials', adminOnly: true },
  { id: 'clickhouse', label: 'ClickHouse' },
  { id: 'users', label: 'Users & access', adminOnly: true },
  { id: 'tokens', label: 'API tokens' },
  { id: 'system', label: 'System', adminOnly: true },
  { id: 'roadmap', label: 'Roadmap' },
];

export function isAdminTabId(v: string | undefined): v is AdminTabId {
  return ADMIN_TABS.some((t) => t.id === v);
}

export function defaultAdminTab(role: string): AdminTabId {
  return role === 'admin' ? 'credentials' : 'clickhouse';
}

export function visibleAdminTabs(role: string): AdminTab[] {
  return ADMIN_TABS.filter((t) => !t.adminOnly || role === 'admin');
}
