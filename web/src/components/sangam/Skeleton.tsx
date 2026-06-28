import type { CSSProperties } from 'react';

interface SkeletonProps {
  width?: string | number;
  height?: string | number;
  className?: string;
  style?: CSSProperties;
}

export function Skeleton({
  width = '100%',
  height = 16,
  className = '',
  style,
}: SkeletonProps) {
  return (
    <span
      className={`sg-skeleton ${className}`.trim()}
      style={{ width, height, ...style }}
      aria-hidden
    />
  );
}
