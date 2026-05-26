import { PageHead } from '@/components/sangam/PageHead';
import { Motif } from '@/components/sangam/Motif';
import { SettingsKafkaBrokersPage } from './SettingsKafkaBrokersPage';
import { SettingsS3BucketsPage } from './SettingsS3BucketsPage';

export function SettingsSourcesPage() {
  return (
    <>
      <PageHead
        title="Sources"
        desc="Kafka brokers and S3 buckets used by ingestion pipelines. Admin can also manage these under Administration → Sources."
      />
      <Motif />
      <section style={{ marginBottom: 32 }}>
        <SettingsKafkaBrokersPage embedded />
      </section>
      <section>
        <SettingsS3BucketsPage embedded />
      </section>
    </>
  );
}
