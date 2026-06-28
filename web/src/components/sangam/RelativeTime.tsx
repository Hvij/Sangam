import { formatRelativeTime } from '@/lib/format';

interface RelativeTimeProps {
  iso: string;
  className?: string;
}

export function RelativeTime({ iso, className }: RelativeTimeProps) {
  const absolute = new Date(iso).toLocaleString();
  return (
    <time dateTime={iso} title={absolute} className={className}>
      {formatRelativeTime(iso)}
    </time>
  );
}
