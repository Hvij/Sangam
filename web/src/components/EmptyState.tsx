import type { ReactNode } from 'react';
import { Btn } from './sangam/Btn';

interface EmptyStateProps {
  title: string;
  description: string;
  action?: { label: string; onClick?: () => void; to?: string };
  illustration?: ReactNode;
}

export function EmptyState({ title, description, action, illustration }: EmptyStateProps) {
  return (
    <div className="sg-empty">
      {illustration || (
        <svg width={120} height={120} viewBox="0 0 120 120" fill="none">
          <circle cx="60" cy="60" r="48" stroke="var(--accent-primary)" strokeWidth="1.5" opacity={0.3} />
          <path
            d="M40 70 L60 45 L80 70"
            stroke="var(--accent-primary)"
            strokeWidth="1.5"
            fill="none"
          />
        </svg>
      )}
      <h3>{title}</h3>
      <p>{description}</p>
      {action && (
        <Btn variant="primary" onClick={action.onClick}>
          {action.label}
        </Btn>
      )}
    </div>
  );
}
