import type { ReactNode } from 'react';

interface PageHeadProps {
  title: ReactNode;
  desc?: ReactNode;
  actions?: ReactNode;
  children?: ReactNode;
}

export function PageHead({ title, desc, actions, children }: PageHeadProps) {
  return (
    <div className="sg-page-head">
      <div className="sg-page-head-row">
        <div className="sg-grow">
          <h1>{title}</h1>
          {desc && <p className="sg-page-desc">{desc}</p>}
        </div>
        {actions && <div className="sg-page-actions">{actions}</div>}
      </div>
      {children}
    </div>
  );
}
