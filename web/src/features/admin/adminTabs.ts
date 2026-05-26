export type AdminTabId =
  | 'credentials'
  | 'users'
  | 'tokens'
  | 'environment'
  | 'roadmap';

export interface AdminTab {
  id: AdminTabId;
  label: string;
  adminOnly?: boolean;
}

export const ADMIN_TABS: AdminTab[] = [
  { id: 'credentials', label: 'Credentials' },
  { id: 'users', label: 'Users & access', adminOnly: true },
  { id: 'tokens', label: 'API tokens', adminOnly: true },
  { id: 'environment', label: 'Environment', adminOnly: true },
  { id: 'roadmap', label: 'Roadmap' },
];

export function isAdminTabId(v: string | undefined): v is AdminTabId {
  return ADMIN_TABS.some((t) => t.id === v);
}
