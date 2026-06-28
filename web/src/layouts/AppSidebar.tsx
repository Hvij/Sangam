import { IconShield } from '@tabler/icons-react';
import { NavLink, useLocation } from 'react-router-dom';
import { NAV_PHASE1 } from './nav';
import type { User } from '@/api/client';
import { defaultAdminTab } from '@/features/admin/adminTabs';

interface AppSidebarProps {
  activeId?: string;
  user?: User;
}

export function AppSidebar({ activeId, user }: AppSidebarProps) {
  const location = useLocation();
  const adminDefault = user ? defaultAdminTab(user.role) : 'credentials';

  return (
    <nav className="sg-sidebar">
      {NAV_PHASE1.map((it) => {
        const Icon = it.icon;
        return (
          <NavLink
            key={it.id}
            to={it.path}
            className={({ isActive }) =>
              `sg-nav-item ${isActive || activeId === it.id ? 'active' : ''}`
            }
            style={{ textDecoration: 'none' }}
          >
            <Icon size={17} className="sg-nav-icon" />
            <span>{it.label}</span>
          </NavLink>
        );
      })}
      <div className="sg-nav-divider" />
      <NavLink
        to={`/admin/${adminDefault}`}
        className={({ isActive }) =>
          `sg-nav-item ${isActive || location.pathname.startsWith('/admin') ? 'active' : ''}`
        }
        style={{ textDecoration: 'none' }}
      >
        <IconShield size={17} className="sg-nav-icon" />
        <span>{user?.role === 'admin' ? 'Administration' : 'Account'}</span>
      </NavLink>
    </nav>
  );
}
