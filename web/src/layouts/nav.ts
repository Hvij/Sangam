import {
  IconDatabase,
  IconGitBranch,
  IconHistory,
  IconPlug,
  IconStack2,
  IconTerminal,
  IconWand,
} from '@tabler/icons-react';
import type { TablerIcon } from '@tabler/icons-react';

export interface NavItem {
  id: string;
  label: string;
  path: string;
  icon: TablerIcon;
}

export const NAV_PHASE1: NavItem[] = [
  { id: 'tables', label: 'Tables', path: '/tables', icon: IconDatabase },
  { id: 'mvs', label: 'Materialized views', path: '/materialized-views', icon: IconStack2 },
  { id: 'workflows', label: 'Workflows', path: '/workflows', icon: IconGitBranch },
  { id: 'pipelines', label: 'Pipelines', path: '/pipelines', icon: IconPlug },
  { id: 'queries', label: 'Queries', path: '/queries', icon: IconTerminal },
  { id: 'optimizer', label: 'Optimizer', path: '/optimizer', icon: IconWand },
  { id: 'audit', label: 'Audit log', path: '/audit-log', icon: IconHistory },
];
