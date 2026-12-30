import { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState } from 'react';
import type { ReactNode } from 'react';
import { api } from '../api';
import { DEFAULT_PREFERENCES, FONT_STACKS, POSTER_WIDTHS, normalizePreferences } from '../defaults';
import type { Library, Preferences, Profile } from '../types';
import { errorMessage, hexToRgb } from '../utils';

const PROFILE_STORAGE_KEY = 'matflix.profileId';
const CUSTOM_CSS_ID = 'matflix-custom-css';
const PREFS_SAVE_DELAY = 450;

export interface Toast {
  id: number;
  kind: 'success' | 'error' | 'info';
  title: string;
  message?: string;
}

interface AppContextValue {
  profiles: Profile[];
  activeProfile: Profile | null;
  prefs: Preferences;
  libraries: Library[];
  librariesLoaded: boolean;
  refreshKey: number;
  refresh: () => void;
  switchProfile: (id: number) => void;
  createProfile: (name: string, color: string) => Promise<Profile>;
  updateProfileMeta: (id: number, patch: { name?: string; avatar_color?: string }) => Promise<Profile>;
  deleteProfile: (id: number) => Promise<void>;
  updatePrefs: (updater: (prev: Preferences) => Preferences) => void;
  flushPrefs: () => Promise<void>;
  mediaModalId: number | null;
  openMedia: (id: number) => void;
  closeMedia: () => void;
  toasts: Toast[];
  pushToast: (kind: Toast['kind'], title: string, message?: string) => void;
  dismissToast: (id: number) => void;
}

const AppContext = createContext<AppContextValue | null>(null);

function readStoredProfileId(): number {
  try {
    const raw = window.localStorage.getItem(PROFILE_STORAGE_KEY);
    const n = raw ? Number(raw) : NaN;
    return Number.isFinite(n) && n > 0 ? n : NaN;
  } catch {
    return NaN;
  }
}

function writeStoredProfileId(id: number | null) {
  try {
    if (id === null) window.localStorage.removeItem(PROFILE_STORAGE_KEY);
    else window.localStorage.setItem(PROFILE_STORAGE_KEY, String(id));
  } catch {
    // localStorage puede no estar disponible (modo privado); el perfil activo sigue en memoria.
  }
}

export function AppProvider({ children }: { children: ReactNode }) {
  const [profiles, setProfiles] = useState<Profile[]>([]);
  const [profilesLoaded, setProfilesLoaded] = useState(false);
  const [profilesError, setProfilesError] = useState<string | null>(null);
  const [libraries, setLibraries] = useState<Library[]>([]);
  const [librariesLoaded, setLibrariesLoaded] = useState(false);
  const [refreshKey, setRefreshKey] = useState(0);
  const [mediaModalId, setMediaModalId] = useState<number | null>(null);
  const [toasts, setToasts] = useState<Toast[]>([]);

  const profilesRef = useRef<Profile[]>([]);
  const activeRef = useRef<Profile | null>(null);
  // Si activeRef es null porque el perfil activo fue eliminado, applyProfiles elige el primero.
  const [activeProfile, setActiveProfile] = useState<Profile | null>(null);
  const pendingPrefsRef = useRef<{ id: number; prefs: Preferences } | null>(null);
  const saveTimerRef = useRef<number | null>(null);
  const toastSeqRef = useRef(0);

  const applyProfiles = useCallback((next: Profile[]) => {
    profilesRef.current = next;
    setProfiles(next);
    const stored = readStoredProfileId();
    const active = next.find((p) => p.id === stored) ?? next.find((p) => p.id === activeRef.current?.id) ?? next[0] ?? null;
    activeRef.current = active;
    setActiveProfile(active);
    if (active) writeStoredProfileId(active.id);
  }, []);

  const pushToast = useCallback((kind: Toast['kind'], title: string, message?: string) => {
    const id = ++toastSeqRef.current;
    setToasts((prev) => [...prev.slice(-4), { id, kind, title, message }]);
    window.setTimeout(() => {
      setToasts((prev) => prev.filter((t) => t.id !== id));
    }, kind === 'error' ? 6500 : 4200);
  }, []);

  const dismissToast = useCallback((id: number) => {
    setToasts((prev) => prev.filter((t) => t.id !== id));
  }, []);

  const persistPendingPrefs = useCallback(async () => {
    const pending = pendingPrefsRef.current;
    if (!pending) return;
    pendingPrefsRef.current = null;
    try {
      const { profile: saved } = await api.profiles.update(pending.id, { preferences: pending.prefs });
      // Si mientras tanto hay cambios más nuevos (mismo u otro perfil), no pisamos el estado optimista.
      const newer = pendingPrefsRef.current as { id: number; prefs: Preferences } | null;
      if (newer && newer.id === pending.id) return;
      const next = profilesRef.current.map((p) =>
        p.id === pending.id
          ? { ...p, name: saved.name, avatar_color: saved.avatar_color, updated_at: saved.updated_at, preferences: pending.prefs }
          : p,
      );
      applyProfiles(next);
    } catch (err) {
      pushToast('error', 'No se guardaron las preferencias', errorMessage(err));
      try {
        const { profiles: fresh } = await api.profiles.list();
        if (!pendingPrefsRef.current) applyProfiles(fresh);
      } catch {
        // sin conexión: se conserva el estado local hasta la próxima acción
      }
    }
  }, [applyProfiles, pushToast]);

  const flushPrefs = useCallback(async () => {
    if (saveTimerRef.current !== null) {
      window.clearTimeout(saveTimerRef.current);
      saveTimerRef.current = null;
    }
    await persistPendingPrefs();
  }, [persistPendingPrefs]);

  const updatePrefs = useCallback((updater: (prev: Preferences) => Preferences) => {
    const active = activeRef.current;
    if (!active) return;
    const prev = normalizePreferences(active.preferences);
    const next = normalizePreferences(updater(prev));
    if (JSON.stringify(next) === JSON.stringify(prev)) return;
    const nextProfile: Profile = { ...active, preferences: next };
    activeRef.current = nextProfile;
    const list = profilesRef.current.map((p) => (p.id === active.id ? nextProfile : p));
    profilesRef.current = list;
    setProfiles(list);
    setActiveProfile(nextProfile);
    pendingPrefsRef.current = { id: active.id, prefs: next };
    if (saveTimerRef.current !== null) window.clearTimeout(saveTimerRef.current);
    saveTimerRef.current = window.setTimeout(() => {
      saveTimerRef.current = null;
      void persistPendingPrefs();
    }, PREFS_SAVE_DELAY);
  }, [persistPendingPrefs]);

  const refresh = useCallback(() => setRefreshKey((k) => k + 1), []);

  // Carga inicial de perfiles.
  const loadProfiles = useCallback(async () => {
    setProfilesError(null);
    try {
      const { profiles: list } = await api.profiles.list();
      applyProfiles(list);
      setProfilesLoaded(true);
    } catch (err) {
      setProfilesError(errorMessage(err, 'No se pudo conectar con Matflix'));
    }
  }, [applyProfiles]);

  useEffect(() => {
    void loadProfiles();
  }, [loadProfiles]);

  // Bibliotecas para la navegación lateral (se recargan con cada refresh global).
  useEffect(() => {
    let ignore = false;
    api.libraries
      .list()
      .then(({ libraries: list }) => {
        if (ignore) return;
        setLibraries(list);
        setLibrariesLoaded(true);
      })
      .catch(() => {
        if (ignore) return;
        setLibrariesLoaded(true);
      });
    return () => {
      ignore = true;
    };
  }, [refreshKey]);

  const switchProfile = useCallback(
    (id: number) => {
      const target = profilesRef.current.find((p) => p.id === id);
      if (!target || activeRef.current?.id === id) return;
      void flushPrefs();
      writeStoredProfileId(id);
      setMediaModalId(null);
      applyProfiles(profilesRef.current);
      setRefreshKey((k) => k + 1);
    },
    [applyProfiles, flushPrefs],
  );

  const createProfile = useCallback(
    async (name: string, color: string) => {
      await flushPrefs();
      const { profile } = await api.profiles.create({ name, avatar_color: color, preferences: DEFAULT_PREFERENCES });
      writeStoredProfileId(profile.id);
      applyProfiles([...profilesRef.current, profile]);
      setRefreshKey((k) => k + 1);
      return profile;
    },
    [applyProfiles, flushPrefs],
  );

  const updateProfileMeta = useCallback(
    async (id: number, patch: { name?: string; avatar_color?: string }) => {
      const { profile: saved } = await api.profiles.update(id, patch);
      // No pisamos las preferencias optimistas que puedan estar pendientes de guardar.
      const next = profilesRef.current.map((p) =>
        p.id === id ? { ...p, name: saved.name, avatar_color: saved.avatar_color, updated_at: saved.updated_at } : p,
      );
      applyProfiles(next);
      return next.find((p) => p.id === id) ?? saved;
    },
    [applyProfiles],
  );

  const deleteProfile = useCallback(
    async (id: number) => {
      if (pendingPrefsRef.current?.id === id) {
        pendingPrefsRef.current = null;
        if (saveTimerRef.current !== null) {
          window.clearTimeout(saveTimerRef.current);
          saveTimerRef.current = null;
        }
      } else {
        await flushPrefs();
      }
      await api.profiles.remove(id);
      const next = profilesRef.current.filter((p) => p.id !== id);
      if (activeRef.current?.id === id) {
        // El perfil activo desaparece: applyProfiles elegirá el primero de la lista.
        setMediaModalId(null);
        writeStoredProfileId(next[0]?.id ?? null);
        activeRef.current = null;
      }
      applyProfiles(next);
      setRefreshKey((k) => k + 1);
    },
    [applyProfiles, flushPrefs],
  );

  const openMedia = useCallback((id: number) => setMediaModalId(id), []);
  const closeMedia = useCallback(() => setMediaModalId(null), []);

  // Guarda preferencias pendientes si se cierra la pestaña.
  useEffect(() => {
    const handler = () => {
      const pending = pendingPrefsRef.current;
      if (!pending) return;
      pendingPrefsRef.current = null;
      try {
        void fetch(`/api/profiles/${pending.id}`, {
          method: 'PATCH',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ preferences: pending.prefs }),
          keepalive: true,
        });
      } catch {
        // sin red: nada que hacer en pagehide
      }
    };
    window.addEventListener('pagehide', handler);
    return () => window.removeEventListener('pagehide', handler);
  }, []);

  const prefs = useMemo(() => normalizePreferences(activeProfile?.preferences), [activeProfile]);

  // Aplica el tema como variables CSS y atributos en <html>.
  useEffect(() => {
    const root = document.documentElement;
    const t = prefs.theme;
    const p = hexToRgb(t.primary) ?? [124, 92, 255];
    const s = hexToRgb(t.secondary) ?? [34, 211, 238];
    root.style.setProperty('--primary', t.primary);
    root.style.setProperty('--secondary', t.secondary);
    root.style.setProperty('--primary-rgb', `${p[0]}, ${p[1]}, ${p[2]}`);
    root.style.setProperty('--secondary-rgb', `${s[0]}, ${s[1]}, ${s[2]}`);
    root.style.setProperty('--radius', `${t.radius}px`);
    root.style.setProperty('--blur', `${t.blur}px`);
    root.style.setProperty('--poster-w', `${POSTER_WIDTHS[t.posterSize]}px`);
    root.style.setProperty('--bg-base', t.bgMode === 'amoled' ? '#000000' : t.bgColor);
    root.dataset.bg = t.bgMode;
    root.dataset.font = t.fontFamily;
    root.style.setProperty('--font-sans', FONT_STACKS[t.fontFamily].sans);
    root.style.setProperty('--font-display', FONT_STACKS[t.fontFamily].display);
    const meta = document.querySelector('meta[name="theme-color"]');
    if (meta) meta.setAttribute('content', t.bgMode === 'amoled' ? '#000000' : t.bgColor);
  }, [prefs.theme]);

  // CSS personalizado del perfil activo.
  useEffect(() => {
    let el = document.getElementById(CUSTOM_CSS_ID) as HTMLStyleElement | null;
    if (!el) {
      el = document.createElement('style');
      el.id = CUSTOM_CSS_ID;
      document.head.appendChild(el);
    }
    el.textContent = prefs.theme.customCss;
  }, [prefs.theme.customCss]);

  const value = useMemo<AppContextValue>(
    () => ({
      profiles,
      activeProfile,
      prefs,
      libraries,
      librariesLoaded,
      refreshKey,
      refresh,
      switchProfile,
      createProfile,
      updateProfileMeta,
      deleteProfile,
      updatePrefs,
      flushPrefs,
      mediaModalId,
      openMedia,
      closeMedia,
      toasts,
      pushToast,
      dismissToast,
    }),
    [
      profiles, activeProfile, prefs, libraries, librariesLoaded, refreshKey, refresh,
      switchProfile, createProfile, updateProfileMeta, deleteProfile, updatePrefs, flushPrefs,
      mediaModalId, openMedia, closeMedia, toasts, pushToast, dismissToast,
    ],
  );

  if (!profilesLoaded && !profilesError) {
    return (
      <div className="app-splash">
        <div className="splash-logo">
          <span className="brand-mark brand-mark-lg">
            <svg viewBox="0 0 24 24" width="30" height="30" aria-hidden="true">
              <path d="M8 5.5v13a1 1 0 0 0 1.55.83l10-6.5a1 1 0 0 0 0-1.66l-10-6.5A1 1 0 0 0 8 5.5Z" fill="currentColor" />
            </svg>
          </span>
          <span className="splash-name">Matflix</span>
        </div>
        <div className="spinner" aria-hidden="true" />
        <p>Cargando tu mediateca…</p>
      </div>
    );
  }

  if (profilesError) {
    return (
      <div className="app-splash">
        <span className="brand-mark brand-mark-lg">
          <svg viewBox="0 0 24 24" width="30" height="30" aria-hidden="true">
            <path d="M8 5.5v13a1 1 0 0 0 1.55.83l10-6.5a1 1 0 0 0 0-1.66l-10-6.5A1 1 0 0 0 8 5.5Z" fill="currentColor" />
          </svg>
        </span>
        <h1>No se pudo iniciar Matflix</h1>
        <p>{profilesError}</p>
        <button
          type="button"
          className="btn btn-primary"
          onClick={() => {
            setProfilesError(null);
            setProfilesLoaded(false);
            void loadProfiles();
          }}
        >
          Reintentar
        </button>
      </div>
    );
  }

  if (!activeProfile) {
    return (
      <div className="app-splash">
        <h1>No hay perfiles disponibles</h1>
        <p>Reinicia el contenedor para volver a crear el perfil inicial.</p>
      </div>
    );
  }

  return <AppContext.Provider value={value}>{children}</AppContext.Provider>;
}

export function useApp(): AppContextValue {
  const ctx = useContext(AppContext);
  if (!ctx) throw new Error('useApp debe usarse dentro de AppProvider');
  return ctx;
}
