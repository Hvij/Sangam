import { NavLink, Outlet } from 'react-router-dom';
import type { User } from '@/api/client';

interface SettingsLayoutProps {
  user: User;
}

export function SettingsLayout({ user }: SettingsLayoutProps) {
  const isAdmin = user.role === 'admin';

  return (
    <div>
      <nav
        style={{
          display: 'flex',
          gap: 4,
          marginBottom: 24,
          borderBottom: '1px solid var(--border-subtle)',
          paddingBottom: 0,
        }}
      >
        <NavLink
          to="/settings/clickhouse"
          className={({ isActive }) =>
            `sg-nav-item ${isActive ? 'active' : ''}`
          }
          style={({ isActive }) => ({
            textDecoration: 'none',
            borderRadius: 'var(--radius-md) var(--radius-md) 0 0',
            borderBottom: isActive ? '2px solid var(--accent)' : '2px solid transparent',
            marginBottom: -1,
          })}
        >
          ClickHouse
        </NavLink>
        {isAdmin && (
          <>
            <NavLink
              to="/settings/users"
              className={({ isActive }) => `sg-nav-item ${isActive ? 'active' : ''}`}
              style={({ isActive }) => ({
                textDecoration: 'none',
                borderRadius: 'var(--radius-md) var(--radius-md) 0 0',
                borderBottom: isActive ? '2px solid var(--accent)' : '2px solid transparent',
                marginBottom: -1,
              })}
            >
              Users & access
            </NavLink>
            <NavLink
              to="/settings/kafka-brokers"
              className={({ isActive }) => `sg-nav-item ${isActive ? 'active' : ''}`}
              style={({ isActive }) => ({
                textDecoration: 'none',
                borderRadius: 'var(--radius-md) var(--radius-md) 0 0',
                borderBottom: isActive ? '2px solid var(--accent)' : '2px solid transparent',
                marginBottom: -1,
              })}
            >
              Kafka brokers
            </NavLink>
            <NavLink
              to="/settings/s3-buckets"
              className={({ isActive }) => `sg-nav-item ${isActive ? 'active' : ''}`}
              style={({ isActive }) => ({
                textDecoration: 'none',
                borderRadius: 'var(--radius-md) var(--radius-md) 0 0',
                borderBottom: isActive ? '2px solid var(--accent)' : '2px solid transparent',
                marginBottom: -1,
              })}
            >
              S3 buckets
            </NavLink>
          </>
        )}
      </nav>
      <Outlet />
    </div>
  );
}
