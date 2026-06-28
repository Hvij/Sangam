import { Btn } from '@/components/sangam/Btn';
import { Pill } from '@/components/sangam/Pill';

interface RoadmapItem {
  phase: string;
  title: string;
  features: string[];
}

const ROADMAP: RoadmapItem[] = [
  {
    phase: '1.5',
    title: 'Post-Phase-1 polish',
    features: [
      'Multi-SQL DBT-style models',
      'Memory & parts live dashboard',
      'EXPLAIN visual UI',
      'Workflow templates library',
      'Run & findings exports',
      'River job queue admin UI',
    ],
  },
  {
    phase: '2',
    title: 'Lineage and catalog',
    features: [
      'Data catalog (tags, owners, search)',
      'Column-level lineage',
      'Migrations manager',
      'Refreshable MV scheduler UI',
    ],
  },
  {
    phase: '3',
    title: 'Advanced workflows & alerting',
    features: [
      'Python workflow steps',
      'Git-sync workflows',
      'Alerting (Slack, email, PagerDuty)',
      'Avro / Protobuf + Schema Registry',
    ],
  },
  {
    phase: '4',
    title: 'Cluster & multi-tenant',
    features: [
      'ON CLUSTER DDL awareness',
      'Replication & replica health',
      'Per-cluster RBAC',
      'Helm chart & Sangam HA',
      'OIDC / SSO',
    ],
  },
  {
    phase: '5',
    title: 'AI, MCP, and Skills',
    features: [
      'MCP server for agents',
      'AI Skills framework',
      'AI-assisted pipeline wizards',
      'Agent audit attribution',
    ],
  },
];

export function AdminRoadmapTab() {
  return (
    <div>
      <p style={{ fontSize: 13, color: 'var(--text-secondary)', marginBottom: 20, maxWidth: 640 }}>
        Upcoming capabilities from the product roadmap. Buttons are placeholders until each phase ships.
      </p>
      <div style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>
        {ROADMAP.map((block) => (
          <div key={block.phase} className="sg-card" style={{ padding: 18 }}>
            <div style={{ display: 'flex', alignItems: 'center', gap: 10, marginBottom: 12 }}>
              <Pill kind="info" label={`Phase ${block.phase}`} />
              <h3 style={{ margin: 0, fontSize: 16, fontWeight: 500 }}>{block.title}</h3>
            </div>
            <ul style={{ margin: '0 0 14px', paddingLeft: 18, fontSize: 13.5, color: 'var(--text-secondary)', lineHeight: 1.6 }}>
              {block.features.map((f) => (
                <li key={f}>{f}</li>
              ))}
            </ul>
            <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap' }}>
              <Btn disabled title={`Planned for Phase ${block.phase}`}>
                Open {block.title}
              </Btn>
              <Btn variant="ghost" disabled>
                View spec
              </Btn>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}
