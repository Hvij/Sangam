import { PageHead } from '@/components/sangam/PageHead';
import { EmptyState } from '@/components/EmptyState';

export function ClusterNotConfiguredPage() {
  return (
    <div>
      <PageHead title="ClickHouse not configured" desc="Sangam can't reach your cluster yet." />
      <EmptyState
        title="Waiting on an admin"
        description="An admin must configure the ClickHouse connection under Administration → Credentials before you can browse tables, materialized views, workflows, queries, or the optimizer."
      />
    </div>
  );
}
