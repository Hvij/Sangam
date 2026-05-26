import { IconKey } from '@tabler/icons-react';
import { Link } from 'react-router-dom';
import { PageHead } from '@/components/sangam/PageHead';
import { Btn } from '@/components/sangam/Btn';
import { EmptyState } from '@/components/EmptyState';

interface SettingsApiTokensPageProps {
  embedded?: boolean;
}

export function SettingsApiTokensPage({ embedded = false }: SettingsApiTokensPageProps = {}) {
  return (
    <>
      {!embedded ? (
        <PageHead
          title="API tokens"
          desc="Personal access tokens for automation. Tokens are shown once at creation."
          actions={
            <Btn variant="primary" disabled title="Coming soon">
              + Issue token
            </Btn>
          }
        />
      ) : (
        <div style={{ display: 'flex', justifyContent: 'flex-end', marginBottom: 16 }}>
          <Btn variant="primary" disabled title="Coming soon">
            + Issue token
          </Btn>
        </div>
      )}
      <EmptyState
        illustration={<IconKey size={48} stroke={1.25} style={{ color: 'var(--text-muted)' }} />}
        title="No API tokens yet"
        description="Token management is on the roadmap. Use session cookies for now, or automation via a service user. Team access: Settings → Users & access."
      />
      <p style={{ fontSize: 13, color: 'var(--text-muted)', textAlign: 'center', marginTop: 12 }}>
        <Link to="/settings/users" style={{ color: 'var(--accent-primary)' }}>
          Users & access
        </Link>
      </p>
    </>
  );
}
