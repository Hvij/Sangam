import { EmptyState } from '@/components/EmptyState';

const PLACEHOLDERS: Record<string, { title: string; description: string }> = {
  'materialized-views': {
    title: 'No materialized views yet',
    description: 'Materialized view management arrives in Milestone 2. Connect ClickHouse and explore tables for now.',
  },
  workflows: {
    title: 'No workflows yet',
    description: 'Create your first workflow to run scheduled SQL pipelines. Available in Milestone 3.',
  },
  queries: {
    title: 'No slow queries yet',
    description: 'Query introspection and EXPLAIN runner ship in Milestone 5.',
  },
  optimizer: {
    title: 'No findings yet',
    description: 'Run an optimizer scan to get suggestions for table layout and compression. Coming in Milestone 5.',
  },
  'audit-log': {
    title: 'Audit log',
    description: 'State-changing API calls are already recorded in the database. The audit log UI ships in Milestone 5.',
  },
};

interface PlaceholderPageProps {
  section: keyof typeof PLACEHOLDERS;
}

export function PlaceholderPage({ section }: PlaceholderPageProps) {
  const p = PLACEHOLDERS[section] ?? { title: 'Coming soon', description: 'This feature is not available in M1.' };
  return <EmptyState title={p.title} description={p.description} />;
}
