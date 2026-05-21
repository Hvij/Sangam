import { IconSettings } from '@tabler/icons-react';
import { NavLink } from 'react-router-dom';
import { NAV_PHASE1 } from './nav';

interface AppSidebarProps {
  activeId?: string;
}

export function AppSidebar({ activeId }: AppSidebarProps) {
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
