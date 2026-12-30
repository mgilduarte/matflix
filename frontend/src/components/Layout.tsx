import { useEffect, useRef, useState } from 'react';
import type { FormEvent } from 'react';
import { Link, NavLink, Outlet, useLocation, useNavigate } from 'react-router-dom';
import { useClickOutside } from '../hooks';
import { useApp } from '../state/AppContext';
import { cn, libraryTypeIcon, profileInitial } from '../utils';
import { Icon } from './Icon';
import type { IconName } from './Icon';

function BrandMark() {
  return (
    <span className="brand-mark" aria-hidden="true">
      <svg viewBox="0 0 24 24" width="22" height="22">
        <path d="M8 5.5v13a1 1 0 0 0 1.55.83l10-6.5a1 1 0 0 0 0-1.66l-10-6.5A1 1 0 0 0 8 5.5Z" fill="currentColor" />
      </svg>
    </span>
  );
}

interface SidebarLinkProps {
  to: string;
  icon: IconName;
  label: string;
  end?: boolean;
  badge?: number;
}

function SidebarLink({ to, icon, label, end = false, badge }: SidebarLinkProps) {
  return (
    <NavLink to={to} end={end} className={({ isActive }) => cn('nav-link', isActive && 'active')}>
      <Icon name={icon} size={18} className="nav-icon" />
      <span className="nav-text">{label}</span>
      {typeof badge === 'number' && badge > 0 ? <span className="nav-badge">{badge}</span> : null}
    </NavLink>
  );
}

function ProfileMenu() {
  const { profiles, activeProfile, switchProfile } = useApp();
  const [open, setOpen] = useState(false);
  const rootRef = useRef<HTMLDivElement>(null);
  const location = useLocation();
  const navigate = useNavigate();
  useClickOutside(rootRef, () => setOpen(false), open);
  useEffect(() => {
    setOpen(false);
  }, [location.pathname]);

  if (!activeProfile) return null;

  return (
    <div className="profile-menu" ref={rootRef}>
      {open ? (
        <div className="profile-popover" role="menu" aria-label="Perfiles">
          <p className="popover-label">Cambiar de perfil</p>
          <div className="popover-profiles">
            {profiles.map((p) => {
              const active = p.id === activeProfile.id;
              return (
                <button
                  key={p.id}
                  type="button"
                  role="menuitemradio"
                  aria-checked={active}
                  className={cn('popover-profile', active && 'active')}
                  onClick={() => {
                    switchProfile(p.id);
                    setOpen(false);
                  }}
                >
                  <span className="avatar avatar-sm" style={{ background: p.avatar_color }}>
                    {profileInitial(p.name)}
                  </span>
                  <span className="popover-profile-name">{p.name}</span>
                  {active ? <Icon name="check" size={16} /> : null}
                </button>
              );
            })}
          </div>
          <div className="popover-sep" />
          <button
            type="button"
            role="menuitem"
            className="popover-action"
            onClick={() => {
              setOpen(false);
              navigate('/settings?tab=perfiles');
            }}
          >
            <Icon name="users" size={17} />
            Gestionar perfiles
          </button>
        </div>
      ) : null}
      <button
        type="button"
        className="profile-trigger"
        onClick={() => setOpen((o) => !o)}
        aria-haspopup="menu"
        aria-expanded={open}
      >
        <span className="avatar" style={{ background: activeProfile.avatar_color }}>
          {profileInitial(activeProfile.name)}
        </span>
        <span className="profile-trigger-text">
          <span className="profile-trigger-name">{activeProfile.name}</span>
          <span className="profile-trigger-sub">Perfil activo</span>
        </span>
        <Icon name={open ? 'chevronDown' : 'chevronUp'} size={16} />
      </button>
    </div>
  );
}

function Topbar({ onOpenMenu }: { onOpenMenu: () => void }) {
  const navigate = useNavigate();
  const location = useLocation();
  const [query, setQuery] = useState('');
  const inputRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    if (location.pathname === '/search') {
      setQuery(new URLSearchParams(location.search).get('q') ?? '');
    } else {
      setQuery('');
    }
  }, [location.pathname, location.search]);

  useEffect(() => {
    const onKey = (event: KeyboardEvent) => {
      if (event.key !== '/' || event.ctrlKey || event.metaKey || event.altKey) return;
      const target = event.target as HTMLElement | null;
      if (
        target &&
        (target.tagName === 'INPUT' || target.tagName === 'TEXTAREA' || target.tagName === 'SELECT' || target.isContentEditable)
      ) {
        return;
      }
      if (document.querySelector('.modal-overlay')) return;
      event.preventDefault();
      inputRef.current?.focus();
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, []);

  const submit = (event: FormEvent) => {
    event.preventDefault();
    const q = query.trim();
    if (!q) {
      inputRef.current?.focus();
      return;
    }
    navigate(`/search?q=${encodeURIComponent(q)}`);
    inputRef.current?.blur();
  };

  return (
    <header className="topbar">
      <button type="button" className="icon-btn topbar-menu" onClick={onOpenMenu} aria-label="Abrir menú de navegación">
        <Icon name="menu" size={22} />
      </button>
      <form className="topbar-search" role="search" onSubmit={submit}>
        <Icon name="search" size={18} className="search-icon" />
        <input
          ref={inputRef}
          type="search"
          placeholder="Buscar películas, series, episodios…"
          value={query}
          onChange={(event) => setQuery(event.target.value)}
          aria-label="Buscar en la biblioteca"
          enterKeyHint="search"
          autoComplete="off"
          spellCheck={false}
        />
        <kbd className="search-kbd" aria-hidden="true">
          /
        </kbd>
      </form>
      <div className="topbar-status" title="Los archivos se sirven sin transcodificar, con soporte de Range">
        <span className="status-dot" aria-hidden="true" />
        <span>Direct Play</span>
      </div>
    </header>
  );
}

export function Layout() {
  const { libraries } = useApp();
  const [drawerOpen, setDrawerOpen] = useState(false);
  const location = useLocation();

  useEffect(() => {
    setDrawerOpen(false);
  }, [location.pathname]);

  useEffect(() => {
    if (!drawerOpen) return;
    const onKey = (event: KeyboardEvent) => {
      if (event.key === 'Escape') setDrawerOpen(false);
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [drawerOpen]);

  return (
    <div className="app-shell">
      <aside className={cn('sidebar', drawerOpen && 'sidebar-open')} aria-label="Navegación principal">
        <div className="sidebar-head">
          <Link to="/" className="brand" aria-label="Matflix, ir al inicio">
            <BrandMark />
            <span className="brand-text">
              <span className="brand-name">Matflix</span>
              <span className="brand-tag">Tu cine, en casa</span>
            </span>
          </Link>
          <button type="button" className="icon-btn sidebar-close" onClick={() => setDrawerOpen(false)} aria-label="Cerrar menú">
            <Icon name="x" size={20} />
          </button>
        </div>

        <nav className="sidebar-nav" aria-label="Secciones">
          <div className="nav-group">
            <p className="nav-label">Explorar</p>
            <SidebarLink to="/" end icon="home" label="Inicio" />
            <SidebarLink to="/search" icon="search" label="Buscar" />
            <SidebarLink to="/collections" icon="layers" label="Colecciones" />
          </div>

          <div className="nav-group">
            <p className="nav-label">Bibliotecas</p>
            {libraries.length === 0 ? (
              <Link to="/admin/libraries" className="nav-link nav-link-muted">
                <Icon name="plus" size={18} className="nav-icon" />
                <span className="nav-text">Añadir biblioteca</span>
              </Link>
            ) : (
              libraries.map((lib) => (
                <SidebarLink
                  key={lib.id}
                  to={`/library/${lib.id}`}
                  icon={libraryTypeIcon(lib.type)}
                  label={lib.name}
                  badge={lib.type === 'series' ? lib.series_count : lib.item_count}
                />
              ))
            )}
          </div>

          <div className="nav-group">
            <p className="nav-label">Administrar</p>
            <SidebarLink to="/admin/libraries" icon="library" label="Bibliotecas" />
            <SidebarLink to="/settings" icon="settings" label="Ajustes" />
          </div>
        </nav>

        <div className="sidebar-foot">
          <ProfileMenu />
        </div>
      </aside>

      {drawerOpen ? <div className="sidebar-overlay" onClick={() => setDrawerOpen(false)} aria-hidden="true" /> : null}

      <div className="main-area">
        <Topbar onOpenMenu={() => setDrawerOpen(true)} />
        <main className="page-container">
          <Outlet />
        </main>
        <footer className="app-footer">
          <span>Matflix · MVP</span>
          <span className="footer-dot" aria-hidden="true">
            ·
          </span>
          <span>Direct Play con soporte de Range</span>
        </footer>
      </div>
    </div>
  );
}
