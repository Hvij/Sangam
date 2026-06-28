import { Outlet } from 'react-router-dom';
import { AppSidebar } from './AppSidebar';
import { AppTopbar } from './AppTopbar';
import type { User } from '@/api/client';

interface AppShellProps {
  user: User;
  onLogout: () => void;
}

export function AppShell({ user, onLogout }: AppShellProps) {
  return (
    <div className="sg-frame">
      <AppTopbar user={user} onLogout={onLogout} />
      <div className="sg-body">
        <AppSidebar user={user} />
        <main className="sg-main">
          <Outlet />
        </main>
      </div>
    </div>
  );
}
