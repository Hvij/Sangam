import { IconSettings, IconShield } from '@tabler/icons-react';
import { NavLink, useLocation } from 'react-router-dom';
import { NAV_PHASE1 } from './nav';
import type { User } from '@/api/client';

interface AppSidebarProps {
  activeId?: string;
  user?: User;
}

export function AppSidebar({ activeId, user }: AppSidebarProps) {
  const location = useLocation();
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
      {user?.role === 'admin' && (
        <NavLink
          to="/admin/credentials"
          className={({ isActive }) => `sg-nav-item ${isActive || location.pathname.startsWith('/admin') ? 'active' : ''}`}
          style={{ textDecoration: 'none' }}
        >
          <IconShield size={17} className="sg-nav-icon" />
          <span>Administration</span>
        </NavLink>
      )}
      <NavLink
        to="/settings"
        className={({ isActive }) => `sg-nav-item ${isActive ? 'active' : ''}`}
        style={{ textDecoration: 'none' }}
      >
        <IconSettings size={17} className="sg-nav-icon" />
        <span>Settings</span>
      </NavLink>
    </nav>
  );
}
