import { PageHead } from '@/components/sangam/PageHead';
import { Motif } from '@/components/sangam/Motif';
import { SettingsGoogleSheetsPage } from './SettingsGoogleSheetsPage';
import { SettingsKafkaBrokersPage } from './SettingsKafkaBrokersPage';
import { SettingsS3BucketsPage } from './SettingsS3BucketsPage';

export function SettingsSourcesPage() {
  return (
    <>
      <PageHead
        title="Sources"
        desc="Kafka brokers, S3 buckets, and Google Sheets connections used by ingestion pipelines. Admin can also manage these under Administration → Sources."
      />
      <Motif />
      <section style={{ marginBottom: 32 }}>
        <SettingsKafkaBrokersPage embedded />
      </section>
      <section style={{ marginBottom: 32 }}>
        <SettingsS3BucketsPage embedded />
      </section>
      <section>
        <SettingsGoogleSheetsPage embedded />
      </section>
    </>
  );
}
