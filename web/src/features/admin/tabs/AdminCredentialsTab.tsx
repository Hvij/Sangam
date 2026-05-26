import { ClickHouseConnectionsPanel } from '@/components/admin/ClickHouseConnectionsPanel';
import { KafkaBrokersPanel } from '@/components/admin/KafkaBrokersPanel';
import { S3CredentialsPanel } from '@/components/admin/S3CredentialsPanel';

export function AdminCredentialsTab() {
  return (
    <div>
      <ClickHouseConnectionsPanel />
      <KafkaBrokersPanel />
      <S3CredentialsPanel />
    </div>
  );
}
