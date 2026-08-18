import { useState, type ReactNode } from 'react';
import { NavLink } from 'react-router-dom';
import styles from './NavRail.module.css';

const ICONS: Record<string, ReactNode> = {
  overview: (
    <>
      <rect x="2" y="2" width="7" height="7" rx="1.5" />
      <rect x="11" y="2" width="7" height="7" rx="1.5" />
      <rect x="2" y="11" width="7" height="7" rx="1.5" />
      <rect x="11" y="11" width="7" height="7" rx="1.5" />
    </>
  ),
  inbox: (
    <>
      <rect x="2" y="4" width="16" height="12" rx="2" />
      <path d="M2 10h4l2 3h4l2-3h4" />
    </>
  ),
  trends: <polyline points="2,16 7,10 11,13 18,4" />,
  reports: (
    <>
      <rect x="3" y="2" width="14" height="16" rx="1.5" />
      <line x1="6" y1="7" x2="14" y2="7" />
      <line x1="6" y1="10" x2="14" y2="10" />
      <line x1="6" y1="13" x2="11" y2="13" />
    </>
  ),
  sources: (
    <>
      <circle cx="10" cy="10" r="7" />
      <circle cx="10" cy="10" r="2" fill="currentColor" />
    </>
  ),
  settings: (
    <>
      <rect x="3" y="3" width="14" height="14" rx="3" />
      <circle cx="10" cy="10" r="2.4" fill="currentColor" />
    </>
  ),
};

const NAV_ITEMS = [
  { to: '/overview', key: 'overview', label: 'Overview', filled: true },
  { to: '/inbox', key: 'inbox', label: 'Inbox', filled: false },
  { to: '/trends', key: 'trends', label: 'Trends', filled: false },
  { to: '/reports', key: 'reports', label: 'Reports', filled: false },
  { to: '/sources', key: 'sources', label: 'Sources', filled: false },
];

function Icon({ name, filled }: { name: string; filled: boolean }) {
  return (
    <svg
      width="19"
      height="19"
      viewBox="0 0 20 20"
      fill={filled ? 'currentColor' : 'none'}
      stroke={filled ? undefined : 'currentColor'}
      strokeWidth={filled ? undefined : 1.6}
      style={{ flexShrink: 0 }}
      aria-hidden="true"
    >
      {ICONS[name]}
    </svg>
  );
}

export default function NavRail() {
  const [expanded, setExpanded] = useState(false);
  const labelClass = expanded ? styles.label : `${styles.label} ${styles.labelHidden}`;

  return (
    <nav className={expanded ? `${styles.rail} ${styles.railExpanded}` : styles.rail}>
      <div className={styles.logoRow}>
        <span className={styles.logoMark}>P</span>
        <span className={labelClass} style={{ fontWeight: 700 }}>
          Pulse
        </span>
      </div>

      {NAV_ITEMS.map((item) => (
        <NavLink
          key={item.key}
          to={item.to}
          title={item.label}
          className={({ isActive }) =>
            [styles.item, expanded ? styles.itemExpanded : '', isActive ? styles.itemActive : '']
              .filter(Boolean)
              .join(' ')
          }
        >
          <Icon name={item.key} filled={item.filled} />
          <span className={labelClass}>{item.label}</span>
        </NavLink>
      ))}

      {/* Settings is a static icon in this design - no screen was built for it. */}
      <div
        title="Settings"
        className={`${styles.item} ${expanded ? styles.itemExpanded : ''} ${styles.settings}`}
      >
        <Icon name="settings" filled={false} />
        <span className={labelClass}>Settings</span>
      </div>

      <button
        type="button"
        title={expanded ? 'Collapse' : 'Expand'}
        aria-label={expanded ? 'Collapse navigation' : 'Expand navigation'}
        onClick={() => setExpanded((v) => !v)}
        className={`${styles.toggle} ${expanded ? styles.toggleExpanded : ''}`}
      >
        <svg
          width="15"
          height="15"
          viewBox="0 0 20 20"
          fill="none"
          stroke="currentColor"
          strokeWidth={1.8}
          className={`${styles.chevron} ${expanded ? styles.chevronExpanded : ''}`}
        >
          <polyline points="7,4 13,10 7,16" />
        </svg>
      </button>
    </nav>
  );
}
