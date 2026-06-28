import { Fragment, type ReactNode } from 'react';

export interface KeyValueItem {
  key: ReactNode;
  value: ReactNode;
}

interface KeyValueGridProps {
  items: KeyValueItem[];
  className?: string;
}

export function KeyValueGrid({ items, className = '' }: KeyValueGridProps) {
  return (
    <dl className={`sg-kv ${className}`.trim()}>
      {items.map((item, i) => (
        <Fragment key={typeof item.key === 'string' || typeof item.key === 'number' ? item.key : i}>
          <dt>{item.key}</dt>
          <dd>{item.value}</dd>
        </Fragment>
      ))}
    </dl>
  );
}
