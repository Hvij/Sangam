interface MotifProps {
  width?: number;
}

export function Motif({ width = 220 }: MotifProps) {
  const count = Math.floor(width / 16);
  return (
    <svg width={width} height={10} viewBox={`0 0 ${width} 10`} style={{ display: 'block', opacity: 0.5 }}>
      {Array.from({ length: count }).map((_, i) => (
        <g
          key={i}
          transform={`translate(${i * 16},0)`}
          fill="none"
          stroke="var(--border-strong)"
          strokeWidth="1"
          opacity={0.6}
        >
          <path d="M4 5 L8 1 L12 5 L8 9 Z" />
          <circle cx="0.5" cy="5" r="0.8" fill="var(--border-strong)" stroke="none" />
        </g>
      ))}
    </svg>
  );
}
