type PillKind = 'success' | 'warning' | 'danger' | 'info' | 'neutral';

interface PillProps {
  kind?: PillKind;
  label: string;
  pulse?: boolean;
}

export function Pill({ kind = 'neutral', label, pulse }: PillProps) {
  return (
    <span className={`sg-pill sg-pill-${kind} ${pulse ? 'sg-pill-running' : ''}`}>
      <span className="sg-pill-dot" />
      {label}
    </span>
  );
}
