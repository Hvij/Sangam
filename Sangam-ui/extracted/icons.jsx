// icons.jsx — Tabler-style outline icons as inline SVG
// All 1.5 stroke, currentColor, 24x24 viewBox.

const SgIcon = ({ d, size = 16, stroke = 1.5, className = '', style = {}, children }) => (
  <svg
    className={`sg-icon ${className}`}
    width={size} height={size}
    viewBox="0 0 24 24"
    fill="none"
    stroke="currentColor"
    strokeWidth={stroke}
    strokeLinecap="round"
    strokeLinejoin="round"
    style={style}
    aria-hidden="true"
  >
    {d ? <path d={d} /> : children}
  </svg>
);

const I = {
  Database: (p) => <SgIcon {...p}><ellipse cx="12" cy="5" rx="8" ry="3"/><path d="M4 5v6c0 1.7 3.6 3 8 3s8-1.3 8-3V5"/><path d="M4 11v6c0 1.7 3.6 3 8 3s8-1.3 8-3v-6"/></SgIcon>,
  Layers:   (p) => <SgIcon {...p}><path d="M12 3l9 5-9 5-9-5 9-5z"/><path d="M3 13l9 5 9-5"/><path d="M3 18l9 5 9-5"/></SgIcon>,
  GitBranch:(p) => <SgIcon {...p}><circle cx="6" cy="5" r="2"/><circle cx="6" cy="19" r="2"/><circle cx="18" cy="7" r="2"/><path d="M6 7v10"/><path d="M18 9c0 5-6 4-6 8"/></SgIcon>,
  Terminal: (p) => <SgIcon {...p}><path d="M5 7l4 5-4 5"/><path d="M12 19h7"/><rect x="3" y="4" width="18" height="16" rx="2"/></SgIcon>,
  Wand:     (p) => <SgIcon {...p}><path d="M6 21l15-15-3-3L3 18l3 3z"/><path d="M15 6l3 3"/><path d="M9 3v2M5 5l1.5 1.5M3 9h2"/></SgIcon>,
  History:  (p) => <SgIcon {...p}><path d="M3 12a9 9 0 1 0 3-6.7L3 8"/><path d="M3 3v5h5"/><path d="M12 8v4l3 2"/></SgIcon>,
  Settings: (p) => <SgIcon {...p}><circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.7 1.7 0 0 0 .3 1.8l.1.1a2 2 0 1 1-2.8 2.8l-.1-.1a1.7 1.7 0 0 0-1.8-.3 1.7 1.7 0 0 0-1 1.5V21a2 2 0 1 1-4 0v-.1a1.7 1.7 0 0 0-1.1-1.5 1.7 1.7 0 0 0-1.8.3l-.1.1a2 2 0 1 1-2.8-2.8l.1-.1a1.7 1.7 0 0 0 .3-1.8 1.7 1.7 0 0 0-1.5-1H3a2 2 0 1 1 0-4h.1a1.7 1.7 0 0 0 1.5-1.1 1.7 1.7 0 0 0-.3-1.8l-.1-.1a2 2 0 1 1 2.8-2.8l.1.1a1.7 1.7 0 0 0 1.8.3H9a1.7 1.7 0 0 0 1-1.5V3a2 2 0 1 1 4 0v.1a1.7 1.7 0 0 0 1 1.5 1.7 1.7 0 0 0 1.8-.3l.1-.1a2 2 0 1 1 2.8 2.8l-.1.1a1.7 1.7 0 0 0-.3 1.8V9a1.7 1.7 0 0 0 1.5 1H21a2 2 0 1 1 0 4h-.1a1.7 1.7 0 0 0-1.5 1z"/></SgIcon>,
  Plus:     (p) => <SgIcon {...p}><path d="M12 5v14M5 12h14"/></SgIcon>,
  Search:   (p) => <SgIcon {...p}><circle cx="11" cy="11" r="7"/><path d="M21 21l-4.3-4.3"/></SgIcon>,
  Play:     (p) => <SgIcon {...p}><path d="M7 4v16l13-8z"/></SgIcon>,
  Pause:    (p) => <SgIcon {...p}><rect x="6" y="4" width="4" height="16"/><rect x="14" y="4" width="4" height="16"/></SgIcon>,
  Refresh:  (p) => <SgIcon {...p}><path d="M21 12a9 9 0 1 1-3-6.7L21 8"/><path d="M21 3v5h-5"/></SgIcon>,
  Copy:     (p) => <SgIcon {...p}><rect x="8" y="8" width="12" height="12" rx="2"/><path d="M16 8V6a2 2 0 0 0-2-2H6a2 2 0 0 0-2 2v8a2 2 0 0 0 2 2h2"/></SgIcon>,
  Filter:   (p) => <SgIcon {...p}><path d="M3 6h18l-7 8v6l-4-2v-4z"/></SgIcon>,
  ChevronDown: (p) => <SgIcon {...p}><path d="M6 9l6 6 6-6"/></SgIcon>,
  ChevronRight:(p) => <SgIcon {...p}><path d="M9 6l6 6-6 6"/></SgIcon>,
  External: (p) => <SgIcon {...p}><path d="M14 4h6v6"/><path d="M10 14L20 4"/><path d="M20 14v6a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6"/></SgIcon>,
  Info:     (p) => <SgIcon {...p}><circle cx="12" cy="12" r="9"/><path d="M12 8h.01"/><path d="M11 12h1v4h1"/></SgIcon>,
  Warning:  (p) => <SgIcon {...p}><path d="M12 3l10 18H2z"/><path d="M12 10v4"/><path d="M12 18h.01"/></SgIcon>,
  Error:    (p) => <SgIcon {...p}><path d="M12 3l8 4.5v9L12 21l-8-4.5v-9z"/><path d="M12 8v5"/><path d="M12 16h.01"/></SgIcon>,
  Check:    (p) => <SgIcon {...p}><path d="M4 12l5 5L20 6"/></SgIcon>,
  X:        (p) => <SgIcon {...p}><path d="M6 6l12 12M18 6L6 18"/></SgIcon>,
  Dots:     (p) => <SgIcon {...p}><circle cx="5" cy="12" r="1"/><circle cx="12" cy="12" r="1"/><circle cx="19" cy="12" r="1"/></SgIcon>,
  ArrowSort:(p) => <SgIcon {...p}><path d="M8 4v16M8 4l-3 3M8 4l3 3"/><path d="M16 20V4M16 20l-3-3M16 20l3-3"/></SgIcon>,
  Trash:    (p) => <SgIcon {...p}><path d="M4 7h16"/><path d="M9 7V4h6v3"/><path d="M6 7l1 13h10l1-13"/><path d="M10 11v6M14 11v6"/></SgIcon>,
  Pencil:   (p) => <SgIcon {...p}><path d="M4 20h4l10-10-4-4L4 16z"/><path d="M13.5 6.5l4 4"/></SgIcon>,
  Connection:(p) => <SgIcon {...p}><circle cx="6" cy="12" r="3"/><circle cx="18" cy="12" r="3"/><path d="M9 12h6"/></SgIcon>,
  River:    (p) => <SgIcon {...p}><path d="M3 7c3 0 3 3 6 3s3-3 6-3 3 3 6 3"/><path d="M3 12c3 0 3 3 6 3s3-3 6-3 3 3 6 3"/><path d="M3 17c3 0 3 3 6 3s3-3 6-3 3 3 6 3"/></SgIcon>,
  Kafka:    (p) => <SgIcon {...p}><circle cx="12" cy="5" r="2"/><circle cx="6" cy="12" r="2"/><circle cx="18" cy="12" r="2"/><circle cx="9" cy="19" r="2"/><circle cx="15" cy="19" r="2"/><path d="M12 7v3M8 12h8M12 14v3"/></SgIcon>,
  S3:       (p) => <SgIcon {...p}><path d="M4 7l8-4 8 4-8 4z"/><path d="M4 12l8 4 8-4"/><path d="M4 17l8 4 8-4"/></SgIcon>,
  Lineage:  (p) => <SgIcon {...p}><rect x="3" y="4" width="6" height="5" rx="1"/><rect x="3" y="15" width="6" height="5" rx="1"/><rect x="15" y="9" width="6" height="6" rx="1"/><path d="M9 7l3 4M9 17l3-4"/></SgIcon>,
  Cluster:  (p) => <SgIcon {...p}><rect x="3" y="3" width="7" height="7" rx="1"/><rect x="14" y="3" width="7" height="7" rx="1"/><rect x="3" y="14" width="7" height="7" rx="1"/><rect x="14" y="14" width="7" height="7" rx="1"/></SgIcon>,
  Bell:     (p) => <SgIcon {...p}><path d="M6 8a6 6 0 0 1 12 0v5l2 3H4l2-3z"/><path d="M10 19a2 2 0 0 0 4 0"/></SgIcon>,
  Clock:    (p) => <SgIcon {...p}><circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/></SgIcon>,
  Lock:     (p) => <SgIcon {...p}><rect x="4" y="10" width="16" height="11" rx="2"/><path d="M8 10V7a4 4 0 0 1 8 0v3"/></SgIcon>,
  User:     (p) => <SgIcon {...p}><circle cx="12" cy="8" r="4"/><path d="M4 21c1-4 4-6 8-6s7 2 8 6"/></SgIcon>,
  Eye:      (p) => <SgIcon {...p}><path d="M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7S2 12 2 12z"/><circle cx="12" cy="12" r="3"/></SgIcon>,
  EyeOff:   (p) => <SgIcon {...p}><path d="M3 3l18 18"/><path d="M10.6 6.1A9 9 0 0 1 12 6c6.5 0 10 6 10 6a18 18 0 0 1-2.2 3"/><path d="M6.6 6.6A18 18 0 0 0 2 12s3.5 6 10 6a9 9 0 0 0 4.5-1.2"/><circle cx="12" cy="12" r="3"/></SgIcon>,
  Drag:     (p) => <SgIcon {...p}><circle cx="9" cy="6" r="1"/><circle cx="9" cy="12" r="1"/><circle cx="9" cy="18" r="1"/><circle cx="15" cy="6" r="1"/><circle cx="15" cy="12" r="1"/><circle cx="15" cy="18" r="1"/></SgIcon>,
  Sparkles: (p) => <SgIcon {...p}><path d="M12 3l2 5 5 2-5 2-2 5-2-5-5-2 5-2z"/><path d="M19 14l1 3 3 1-3 1-1 3"/></SgIcon>,
  Tag:      (p) => <SgIcon {...p}><path d="M3 12V4h8l10 10-8 8z"/><circle cx="7.5" cy="7.5" r="1"/></SgIcon>,
  Owner:    (p) => <SgIcon {...p}><circle cx="9" cy="8" r="3"/><circle cx="17" cy="8" r="3"/><path d="M3 21c0-3 2.5-5 6-5s6 2 6 5"/><path d="M14 16c1-1 3-2 5-2s5 2 5 5"/></SgIcon>,
  Cycle:    (p) => <SgIcon {...p}><path d="M4 8h12a4 4 0 0 1 0 8H8"/><path d="M8 12l-4 4 4 4"/></SgIcon>,
  Calendar: (p) => <SgIcon {...p}><rect x="3" y="5" width="18" height="16" rx="2"/><path d="M3 10h18"/><path d="M8 3v4M16 3v4"/></SgIcon>,
  Shield:   (p) => <SgIcon {...p}><path d="M12 3l8 3v6c0 5-3.5 8-8 9-4.5-1-8-4-8-9V6z"/></SgIcon>,
  ArrowRight:(p)=> <SgIcon {...p}><path d="M5 12h14M13 6l6 6-6 6"/></SgIcon>,
  Bolt:     (p) => <SgIcon {...p}><path d="M13 2L4 14h7l-1 8 9-12h-7z"/></SgIcon>,
  Spinner:  (p) => <SgIcon {...p} className="sg-spin"><path d="M21 12a9 9 0 1 1-9-9" opacity="0.9"/><path d="M21 12a9 9 0 0 0-9-9" opacity="0.2"/></SgIcon>,
  ChartLine:(p) => <SgIcon {...p}><path d="M3 3v18h18"/><path d="M7 16l4-5 4 3 5-7"/></SgIcon>,
  Run:      (p) => <SgIcon {...p}><polygon points="6 4 20 12 6 20" fill="currentColor" stroke="none"/></SgIcon>,
  Key:      (p) => <SgIcon {...p}><circle cx="8" cy="15" r="4"/><path d="M10.8 12.2L21 2"/><path d="M17 6l4 4"/><path d="M14 9l3 3"/></SgIcon>,
  Vault:    (p) => <SgIcon {...p}><rect x="3" y="4" width="18" height="16" rx="2"/><circle cx="12" cy="12" r="4"/><path d="M12 8v1M12 15v1M8 12h1M15 12h1"/></SgIcon>,
  Postgres: (p) => <SgIcon {...p}><ellipse cx="12" cy="6" rx="7" ry="2.5"/><path d="M5 6v12c0 1.4 3.1 2.5 7 2.5s7-1.1 7-2.5V6"/><path d="M9 10c0 2 0 4 .5 6"/><path d="M15 10c0 2 0 4-.5 6"/></SgIcon>,
  Go:       (p) => <SgIcon {...p}><circle cx="12" cy="12" r="9"/><path d="M3 10h5M3 14h5"/><path d="M11 9a3 3 0 1 0 0 6h3v-3h-2"/></SgIcon>,
  ReactLogo:(p) => <SgIcon {...p}><circle cx="12" cy="12" r="1.5"/><ellipse cx="12" cy="12" rx="10" ry="4"/><ellipse cx="12" cy="12" rx="10" ry="4" transform="rotate(60 12 12)"/><ellipse cx="12" cy="12" rx="10" ry="4" transform="rotate(120 12 12)"/></SgIcon>,
  Server:   (p) => <SgIcon {...p}><rect x="3" y="4" width="18" height="7" rx="1.5"/><rect x="3" y="13" width="18" height="7" rx="1.5"/><circle cx="7" cy="7.5" r="0.6" fill="currentColor"/><circle cx="7" cy="16.5" r="0.6" fill="currentColor"/></SgIcon>,
  Mail:     (p) => <SgIcon {...p}><rect x="3" y="5" width="18" height="14" rx="2"/><path d="M3 7l9 6 9-6"/></SgIcon>,
  Users:    (p) => <SgIcon {...p}><circle cx="9" cy="8" r="3"/><path d="M3 20c0-3 2-5 6-5s6 2 6 5"/><circle cx="17" cy="9" r="2.5"/><path d="M15 20c0-2.5 1.5-4 4-4s4 1.5 4 4"/></SgIcon>,
  Bucket:   (p) => <SgIcon {...p}><path d="M4 7l1.5 13a2 2 0 0 0 2 1.7h9a2 2 0 0 0 2-1.7L20 7"/><path d="M3 7h18"/><path d="M9 7l1-3h4l1 3"/></SgIcon>,
  Link:     (p) => <SgIcon {...p}><path d="M10 14a4 4 0 0 0 5.6 0l3-3a4 4 0 0 0-5.6-5.6L11 7"/><path d="M14 10a4 4 0 0 0-5.6 0l-3 3a4 4 0 0 0 5.6 5.6L13 17"/></SgIcon>,
  Power:    (p) => <SgIcon {...p}><path d="M12 3v9"/><path d="M6.4 7.6a8 8 0 1 0 11.2 0"/></SgIcon>,
  Toggle:   (p) => <SgIcon {...p}><rect x="2" y="7" width="20" height="10" rx="5"/><circle cx="17" cy="12" r="3" fill="currentColor" stroke="none"/></SgIcon>,
  Code:     (p) => <SgIcon {...p}><path d="M8 6l-5 6 5 6M16 6l5 6-5 6M14 4l-4 16"/></SgIcon>,
};

window.SgI = I;
