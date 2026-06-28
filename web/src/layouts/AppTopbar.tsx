import { IconChevronDown, IconSearch } from '@tabler/icons-react';
import { useQuery } from '@tanstack/react-query';
import { Link } from 'react-router-dom';
import { api } from '@/api/client';
import { initials } from '@/lib/format';
import type { User } from '@/api/client';

interface AppTopbarProps {
  user: User;
  onLogout: () => void;
}

export function AppTopbar({ user, onLogout }: AppTopbarProps) {
  const { data: cluster } = useQuery({
    queryKey: ['cluster'],
    queryFn: () => api.getActiveCluster(),
    refetchInterval: 10_000,
  });

  const connected = cluster?.connected ?? false;

  return (
    <header className="sg-topbar">
      <Link to="/tables" className="sg-wordmark" style={{ textDecoration: 'none', color: 'inherit' }}>
        Sangam
      </Link>
      <div className="sg-cluster-badge" title="ClickHouse cluster">
        <span
          className="sg-dot"
          style={connected ? {} : { background: 'var(--status-danger)' }}
        />
        <span className="sg-mono" style={{ fontSize: 12, color: 'var(--text-primary)' }}>
          {cluster?.name || 'default'}
        </span>
        <span style={{ color: 'var(--text-muted)' }}>·</span>
        <span>{connected ? 'Connected' : 'Disconnected'}</span>
      </div>
      <div className="sg-topbar-right">
        <div className="sg-cmdk" role="button" tabIndex={0}>
          <IconSearch size={13} />
          <span>Search or jump to…</span>
          <kbd>⌘K</kbd>
        </div>
        <div className="sg-user-pill">
          <div className="sg-avatar">{initials(user.name, user.email)}</div>
          <span style={{ fontSize: 13, color: 'var(--text-primary)' }}>{user.name || user.email}</span>
          <IconChevronDown size={13} style={{ color: 'var(--text-muted)' }} />
        </div>
        <button
          type="button"
          className="sg-btn sg-btn-ghost sm"
          onClick={onLogout}
          style={{ marginLeft: 4 }}
        >
          Log out
        </button>
      </div>
    </header>
  );
}
