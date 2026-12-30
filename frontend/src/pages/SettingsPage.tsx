import { useEffect, useId, useMemo, useState } from 'react';
import type { CSSProperties, FormEvent, ReactNode } from 'react';
import { Link, useSearchParams } from 'react-router-dom';
import { api, waitForJob } from '../api';
import { ConfirmDialog } from '../components/ConfirmDialog';
import { EmptyState } from '../components/EmptyState';
import { Icon } from '../components/Icon';
import type { IconName } from '../components/Icon';
import { Modal } from '../components/Modal';
import {
  BG_MODES,
  DEFAULT_SECTIONS,
  DEFAULT_THEME,
  FONT_OPTIONS,
  FONT_STACKS,
  POSTER_OPTIONS,
  PROFILE_COLORS,
  SECTION_INFO,
  THEME_PRESETS,
  isHexColor,
  normalizePreferences,
} from '../defaults';
import type { ThemePreset } from '../defaults';
import { useDocumentTitle } from '../hooks';
import { useApp } from '../state/AppContext';
import type {
  Job,
  Profile,
  SectionId,
  SectionLayout,
  SystemInfo,
  ThemePrefs,
  ToolInfo,
} from '../types';
import {
  cn,
  countLabel,
  errorMessage,
  formatDate,
  formatDateTime,
  formatRuntime,
  formatUptime,
  pluralize,
  profileInitial,
  sectionLayoutLabel,
} from '../utils';

type TabId = 'apariencia' | 'inicio' | 'perfiles' | 'sistema';

const TABS: { id: TabId; label: string; icon: IconName }[] = [
  { id: 'apariencia', label: 'Apariencia', icon: 'palette' },
  { id: 'inicio', label: 'Inicio', icon: 'layout' },
  { id: 'perfiles', label: 'Perfiles', icon: 'users' },
  { id: 'sistema', label: 'Sistema', icon: 'server' },
];

/** Busca un tema predefinido que coincida exactamente con los colores y el fondo actuales. */
function findMatchingPreset(theme: ThemePrefs): ThemePreset | undefined {
  return THEME_PRESETS.find(
    (preset) =>
      preset.primary.toLowerCase() === theme.primary.toLowerCase() &&
      preset.secondary.toLowerCase() === theme.secondary.toLowerCase() &&
      preset.bgMode === theme.bgMode &&
      (preset.bgMode === 'amoled' || preset.bgColor.toLowerCase() === theme.bgColor.toLowerCase()),
  );
}

function bgModeLabel(mode: ThemePrefs['bgMode']): string {
  return BG_MODES.find((m) => m.id === mode)?.name ?? mode;
}

function fontLabel(font: ThemePrefs['fontFamily']): string {
  return FONT_OPTIONS.find((f) => f.id === font)?.name ?? font;
}

export function SettingsPage() {
  useDocumentTitle('Ajustes');
  const { activeProfile } = useApp();
  const [params, setParams] = useSearchParams();
  const rawTab = params.get('tab');
  const tab: TabId = rawTab === 'inicio' || rawTab === 'perfiles' || rawTab === 'sistema' ? rawTab : 'apariencia';

  const selectTab = (next: TabId) => {
    setParams(next === 'apariencia' ? {} : { tab: next }, { replace: true });
  };

  return (
    <div className="settings-page">
      <header className="page-head">
        <div>
          <p className="eyebrow">
            <Icon name="settings" size={15} />
            Ajustes
          </p>
          <h1>Personaliza Matflix</h1>
          <p className="page-lead">
            El tema, las secciones de inicio y el progreso se guardan en el perfil activo
            {activeProfile ? (
              <>
                {' '}
                (<strong>{activeProfile.name}</strong>)
              </>
            ) : null}
            . Cada perfil puede tener su propio aspecto sin afectar a los demás.
          </p>
        </div>
      </header>

      <div className="settings-tabs" role="tablist" aria-label="Secciones de ajustes">
        {TABS.map((t) => (
          <button
            key={t.id}
            type="button"
            role="tab"
            aria-selected={tab === t.id}
            className={cn('settings-tab', tab === t.id && 'active')}
            onClick={() => selectTab(t.id)}
          >
            <Icon name={t.icon} size={17} />
            {t.label}
          </button>
        ))}
      </div>

      <div className="settings-panel" role="tabpanel">
        {tab === 'apariencia' ? <AppearanceTab /> : null}
        {tab === 'inicio' ? <HomeTab /> : null}
        {tab === 'perfiles' ? <ProfilesTab /> : null}
        {tab === 'sistema' ? <SystemTab /> : null}
      </div>
    </div>
  );
}

/* -------------------------------------------------------------------------- */
/*                                  Apariencia                                */
/* -------------------------------------------------------------------------- */

interface ColorFieldProps {
  label: string;
  hint?: string;
  value: string;
  disabled?: boolean;
  onChange: (hex: string) => void;
}

function ColorField({ label, hint, value, disabled = false, onChange }: ColorFieldProps) {
  const id = useId();
  const [draft, setDraft] = useState(value);

  useEffect(() => {
    setDraft(value);
  }, [value]);

  return (
    <div className={cn('color-field', disabled && 'is-disabled')}>
      <label className="field-label" htmlFor={`${id}-hex`}>
        {label}
      </label>
      <div className="color-input-row">
        <input
          id={`${id}-picker`}
          type="color"
          className="color-native"
          value={value}
          disabled={disabled}
          onChange={(event) => onChange(event.target.value.toLowerCase())}
          aria-label={`${label}: selector de color`}
        />
        <input
          id={`${id}-hex`}
          type="text"
          className="input color-hex"
          value={draft}
          maxLength={7}
          spellCheck={false}
          autoComplete="off"
          disabled={disabled}
          placeholder="#7c5cff"
          onChange={(event) => {
            let next = event.target.value.trim();
            if (next && !next.startsWith('#')) next = `#${next}`;
            setDraft(next);
            if (isHexColor(next)) onChange(next.toLowerCase());
          }}
          onBlur={() => setDraft(value)}
        />
      </div>
      {hint ? <p className="field-hint">{hint}</p> : null}
    </div>
  );
}

function ThemePreview() {
  return (
    <div className="theme-preview" aria-hidden="true">
      <div className="theme-preview-hero">
        <span className="theme-preview-badge">Destacado</span>
        <strong className="theme-preview-title">Tu cine, a tu manera</strong>
        <span className="theme-preview-line" />
        <span className="theme-preview-line theme-preview-line-short" />
        <div className="theme-preview-actions">
          <span className="theme-preview-btn">
            <Icon name="play" size={12} />
            Reproducir
          </span>
          <span className="theme-preview-btn theme-preview-btn-glass">Detalles</span>
        </div>
      </div>
      <div className="theme-preview-row">
        <div className="theme-preview-poster">
          <span className="theme-preview-play">
            <Icon name="play" size={13} />
          </span>
          <span className="theme-preview-progress">
            <span />
          </span>
        </div>
        <div className="theme-preview-poster theme-preview-poster-2" />
        <div className="theme-preview-poster theme-preview-poster-3" />
        <div className="theme-preview-poster theme-preview-poster-3" />
      </div>
      <div className="theme-preview-tags">
        <span className="badge badge-primary">Direct Play</span>
        <span className="badge badge-success">
          <Icon name="check" size={11} />
          Tu perfil
        </span>
      </div>
    </div>
  );
}

function PreviewPanel() {
  const { prefs, updatePrefs, pushToast, activeProfile } = useApp();
  const theme = prefs.theme;
  const activePreset = useMemo(() => findMatchingPreset(theme), [theme]);

  const resetTheme = () => {
    updatePrefs((prev) => ({ ...prev, theme: { ...DEFAULT_THEME } }));
    pushToast('info', 'Tema restablecido', 'Se han recuperado los colores y la tipografía predeterminados.');
  };

  return (
    <aside className="settings-aside">
      <div className="settings-preview-card">
        <div className="settings-preview-head">
          <p className="eyebrow">
            <Icon name="eye" size={14} />
            Vista previa
          </p>
          <span className="badge">{activePreset ? activePreset.name : 'Personalizado'}</span>
        </div>
        <ThemePreview />
        <div className="settings-preview-meta">
          <span>{bgModeLabel(theme.bgMode)}</span>
          <span>{fontLabel(theme.fontFamily)}</span>
          <span>Radio {theme.radius} px</span>
        </div>
      </div>
      <div className="settings-aside-actions">
        <button type="button" className="btn btn-secondary" onClick={resetTheme}>
          <Icon name="refresh" size={16} />
          Restablecer tema
        </button>
        <Link to="/" className="btn btn-ghost">
          <Icon name="home" size={16} />
          Ver inicio
        </Link>
      </div>
      <p className="settings-save-note">
        <Icon name="check" size={14} />
        Guardado automático en «{activeProfile?.name}»
      </p>
    </aside>
  );
}

function AppearanceTab() {
  const { prefs, updatePrefs } = useApp();
  const theme = prefs.theme;
  const activePreset = useMemo(() => findMatchingPreset(theme), [theme]);

  const patchTheme = (patch: Partial<ThemePrefs>) => {
    updatePrefs((prev) => ({ ...prev, theme: { ...prev.theme, ...patch } }));
  };

  const applyPreset = (preset: ThemePreset) => {
    patchTheme({
      preset: preset.id,
      primary: preset.primary,
      secondary: preset.secondary,
      bgMode: preset.bgMode,
      bgColor: preset.bgColor,
    });
  };

  return (
    <div className="settings-layout">
      <div className="settings-main">
        <section className="settings-card">
          <div className="settings-card-head">
            <div>
              <h2>Tema y colores</h2>
              <p>Elige una base y ajústala a tu gusto. Los cambios se aplican al instante en todo Matflix.</p>
            </div>
          </div>

          <div className="preset-grid" role="radiogroup" aria-label="Temas predefinidos">
            {THEME_PRESETS.map((preset) => {
              const active = activePreset?.id === preset.id;
              return (
                <button
                  key={preset.id}
                  type="button"
                  role="radio"
                  aria-checked={active}
                  className={cn('preset-card', active && 'active')}
                  onClick={() => applyPreset(preset)}
                >
                  <span
                    className="preset-swatch"
                    style={{ background: preset.bgMode === 'amoled' ? '#000000' : preset.bgColor }}
                    aria-hidden="true"
                  >
                    <span
                      className="preset-orb"
                      style={{ background: `linear-gradient(135deg, ${preset.primary}, ${preset.secondary})` }}
                    />
                    <span className="preset-bars">
                      <i style={{ background: preset.primary }} />
                      <i style={{ background: preset.secondary }} />
                    </span>
                  </span>
                  <span className="preset-info">
                    <span className="preset-name">{preset.name}</span>
                    <span className="preset-desc">{preset.description}</span>
                  </span>
                  <span className="preset-check" aria-hidden="true">
                    {active ? <Icon name="check" size={13} /> : null}
                  </span>
                </button>
              );
            })}
          </div>

          <div className="settings-subgrid">
            <ColorField
              label="Color primario"
              hint="Botones, enlaces, indicadores y acentos."
              value={theme.primary}
              onChange={(hex) => patchTheme({ primary: hex })}
            />
            <ColorField
              label="Color secundario"
              hint="Degradados, brillos ambientales y detalles."
              value={theme.secondary}
              onChange={(hex) => patchTheme({ secondary: hex })}
            />
          </div>
        </section>

        <section className="settings-card">
          <div className="settings-card-head">
            <div>
              <h2>Fondo</h2>
              <p>Controla la superficie sobre la que se muestran carátulas y paneles.</p>
            </div>
          </div>

          <div className="bg-options" role="radiogroup" aria-label="Modo de fondo">
            {BG_MODES.map((mode) => {
              const active = theme.bgMode === mode.id;
              return (
                <button
                  key={mode.id}
                  type="button"
                  role="radio"
                  aria-checked={active}
                  className={cn('bg-option', active && 'active')}
                  onClick={() => patchTheme({ bgMode: mode.id })}
                >
                  <span className={cn('bg-option-swatch', `bg-swatch-${mode.id}`)} aria-hidden="true" />
                  <span className="bg-option-text">
                    <span className="bg-option-name">{mode.name}</span>
                    <span className="bg-option-desc">{mode.description}</span>
                  </span>
                  <span className="type-option-check" aria-hidden="true">
                    {active ? <Icon name="check" size={14} /> : null}
                  </span>
                </button>
              );
            })}
          </div>

          <ColorField
            label="Color base del fondo"
            hint={
              theme.bgMode === 'amoled'
                ? 'AMOLED usa negro puro (#000000) para ahorrar energía en paneles OLED.'
                : 'Se combina con brillos suaves del color primario y secundario.'
            }
            value={theme.bgMode === 'amoled' ? '#000000' : theme.bgColor}
            disabled={theme.bgMode === 'amoled'}
            onChange={(hex) => patchTheme({ bgColor: hex })}
          />
        </section>

        <section className="settings-card">
          <div className="settings-card-head">
            <div>
              <h2>Tipografía y carátulas</h2>
              <p>Elige la fuente de la interfaz y el tamaño de las carátulas en carruseles y cuadrículas.</p>
            </div>
          </div>

          <div className="settings-group">
            <p className="field-label">Fuente</p>
            <div className="option-grid option-grid-4" role="radiogroup" aria-label="Tipografía">
              {FONT_OPTIONS.map((font) => {
                const active = theme.fontFamily === font.id;
                return (
                  <button
                    key={font.id}
                    type="button"
                    role="radio"
                    aria-checked={active}
                    className={cn('option-tile', active && 'active')}
                    onClick={() => patchTheme({ fontFamily: font.id })}
                  >
                    <span className="font-sample" style={{ fontFamily: FONT_STACKS[font.id].display }}>
                      {font.sample}
                    </span>
                    <span className="option-tile-name">{font.name}</span>
                  </button>
                );
              })}
            </div>
          </div>

          <div className="settings-group">
            <p className="field-label">Tamaño de carátula</p>
            <div className="option-grid option-grid-4" role="radiogroup" aria-label="Tamaño de carátula">
              {POSTER_OPTIONS.map((option, index) => {
                const active = theme.posterSize === option.id;
                return (
                  <button
                    key={option.id}
                    type="button"
                    role="radio"
                    aria-checked={active}
                    className={cn('option-tile option-tile-poster', active && 'active')}
                    onClick={() => patchTheme({ posterSize: option.id })}
                  >
                    <span className="poster-size-stage" aria-hidden="true">
                      <span className="poster-size-box" style={{ height: 24 + index * 7 }} />
                    </span>
                    <span className="option-tile-name">{option.name}</span>
                    <span className="option-tile-meta">{option.width} px</span>
                  </button>
                );
              })}
            </div>
          </div>
        </section>

        <section className="settings-card">
          <div className="settings-card-head">
            <div>
              <h2>Forma y cristal</h2>
              <p>Ajusta el redondeo de los elementos y el desenfoque de las superficies translúcidas.</p>
            </div>
          </div>

          <div className="slider-row">
            <div className="slider-head">
              <label className="field-label" htmlFor="radius-range">
                Redondeo
              </label>
              <output className="slider-value" htmlFor="radius-range">
                {theme.radius} px
              </output>
            </div>
            <input
              id="radius-range"
              className="range"
              type="range"
              min={0}
              max={32}
              step={1}
              value={theme.radius}
              style={{ '--range-fill': `${(theme.radius / 32) * 100}%` } as CSSProperties}
              onChange={(event) => patchTheme({ radius: Number(event.target.value) })}
            />
            <p className="field-hint">Afecta a carátulas, tarjetas, botones, campos y modales.</p>
          </div>

          <div className="slider-row">
            <div className="slider-head">
              <label className="field-label" htmlFor="blur-range">
                Desenfoque (blur)
              </label>
              <output className="slider-value" htmlFor="blur-range">
                {theme.blur} px
              </output>
            </div>
            <input
              id="blur-range"
              className="range"
              type="range"
              min={0}
              max={40}
              step={1}
              value={theme.blur}
              style={{ '--range-fill': `${(theme.blur / 40) * 100}%` } as CSSProperties}
              onChange={(event) => patchTheme({ blur: Number(event.target.value) })}
            />
            <p className="field-hint">
              Se usa en la barra superior, menús y modales. En el modo Translúcido también difumina el fondo.
            </p>
          </div>
        </section>

        <section className="settings-card">
          <div className="settings-card-head">
            <div>
              <h2>CSS personalizado</h2>
              <p>Para retoques avanzados: se inyecta solo en tu perfil, después de los estilos de Matflix.</p>
            </div>
          </div>
          <div className="field">
            <div className="field-label-row">
              <label className="field-label" htmlFor="custom-css">
                Reglas CSS
              </label>
              <span className="char-count">{theme.customCss.length}/30000</span>
            </div>
            <textarea
              id="custom-css"
              className="input textarea code-input"
              rows={7}
              maxLength={30000}
              spellCheck={false}
              autoComplete="off"
              placeholder={'.hero { border-radius: 28px; }\n.media-card:hover .media-poster { transform: translateY(-4px); }'}
              value={theme.customCss}
              onChange={(event) => patchTheme({ customCss: event.target.value })}
            />
            <p className="field-hint">
              Variables disponibles: <code>--primary</code>, <code>--secondary</code>, <code>--radius</code>,{' '}
              <code>--blur</code>, <code>--bg-base</code> y <code>--poster-w</code>. Los cambios se aplican mientras
              escribes.
            </p>
          </div>
        </section>
      </div>

      <PreviewPanel />
    </div>
  );
}

/* -------------------------------------------------------------------------- */
/*                                    Inicio                                  */
/* -------------------------------------------------------------------------- */

function HomeTab() {
  const { prefs, updatePrefs, pushToast, activeProfile } = useApp();
  const sections = prefs.home.sections;
  const [dragIndex, setDragIndex] = useState<number | null>(null);
  const [overIndex, setOverIndex] = useState<number | null>(null);
  const [announcement, setAnnouncement] = useState('');

  const setSections = (updater: (prev: typeof sections) => typeof sections) => {
    updatePrefs((prev) => ({ ...prev, home: { sections: updater(prev.home.sections) } }));
  };

  const move = (from: number, to: number) => {
    if (from === to || from < 0 || to < 0 || from >= sections.length || to >= sections.length) return;
    const moved = sections[from];
    setSections((list) => {
      const next = [...list];
      const [item] = next.splice(from, 1);
      next.splice(to, 0, item);
      return next;
    });
    setAnnouncement(`«${SECTION_INFO[moved.id].title}» movida a la posición ${to + 1}.`);
  };

  const toggle = (id: SectionId) => {
    const current = sections.find((s) => s.id === id);
    setSections((list) => list.map((s) => (s.id === id ? { ...s, enabled: !s.enabled } : s)));
    if (current) {
      setAnnouncement(`«${SECTION_INFO[id].title}» ${current.enabled ? 'oculta' : 'visible'} en el inicio.`);
    }
  };

  const setLayout = (id: SectionId, layout: SectionLayout) => {
    setSections((list) => list.map((s) => (s.id === id ? { ...s, layout } : s)));
  };

  const reset = () => {
    updatePrefs((prev) => ({ ...prev, home: { sections: DEFAULT_SECTIONS.map((s) => ({ ...s })) } }));
    setAnnouncement('Secciones de inicio restablecidas.');
    pushToast('info', 'Inicio restablecido', 'Se han recuperado las secciones y el orden predeterminados.');
  };

  const enabledCount = sections.filter((s) => s.enabled).length;

  return (
    <div className="settings-layout settings-layout-single">
      <div className="settings-main">
        <section className="settings-card">
          <div className="settings-card-head settings-card-head-actions">
            <div>
              <h2>Secciones del inicio</h2>
              <p>
                Activa, oculta y ordena los bloques de la página de inicio de «{activeProfile?.name}». Arrastra desde el
                asa o usa las flechas para cambiar el orden.
              </p>
            </div>
            <button type="button" className="btn btn-secondary btn-sm" onClick={reset}>
              <Icon name="refresh" size={15} />
              Restablecer
            </button>
          </div>

          <div className="section-summary">
            <span className="meta-chip">
              <Icon name="eye" size={14} />
              {enabledCount} de {sections.length} secciones visibles
            </span>
            <span className="meta-chip">
              <Icon name="sparkles" size={14} />
              Las secciones vacías no se muestran
            </span>
          </div>

          <ol className="section-list">
            {sections.map((section, index) => {
              const info = SECTION_INFO[section.id];
              const dragging = dragIndex === index;
              const dropTarget = dragIndex !== null && overIndex === index && dragIndex !== index;
              return (
                <li
                  key={section.id}
                  className={cn(
                    'section-item',
                    !section.enabled && 'is-disabled',
                    dragging && 'is-dragging',
                    dropTarget && 'is-over',
                  )}
                  onDragOver={(event) => {
                    if (dragIndex === null) return;
                    event.preventDefault();
                    event.dataTransfer.dropEffect = 'move';
                    if (overIndex !== index) setOverIndex(index);
                  }}
                  onDrop={(event) => {
                    event.preventDefault();
                    if (dragIndex !== null) move(dragIndex, index);
                    setDragIndex(null);
                    setOverIndex(null);
                  }}
                >
                  <span
                    className="section-drag"
                    draggable
                    title="Arrastra para reordenar"
                    aria-hidden="true"
                    onDragStart={(event) => {
                      event.dataTransfer.effectAllowed = 'move';
                      event.dataTransfer.setData('text/plain', section.id);
                      setDragIndex(index);
                      setOverIndex(index);
                    }}
                    onDragEnd={() => {
                      setDragIndex(null);
                      setOverIndex(null);
                    }}
                  >
                    <Icon name="drag" size={18} />
                  </span>
                  <span className="section-order" aria-hidden="true">
                    {index + 1}
                  </span>
                  <span className="section-icon" aria-hidden="true">
                    <Icon name={info.icon} size={19} />
                  </span>
                  <div className="section-info">
                    <div className="section-info-head">
                      <h3>{info.title}</h3>
                      {info.fixedLayout ? (
                        <span className="section-fixed">{sectionLayoutLabel(info.fixedLayout)} fijo</span>
                      ) : null}
                      {!section.enabled ? <span className="badge">Oculta</span> : null}
                    </div>
                    <p>{info.description}</p>
                  </div>
                  <div className="section-controls">
                    {info.fixedLayout ? null : (
                      <div className="segmented" role="group" aria-label={`Diseño de ${info.title}`}>
                        <button
                          type="button"
                          className={cn(section.layout === 'carousel' && 'active')}
                          aria-pressed={section.layout === 'carousel'}
                          onClick={() => setLayout(section.id, 'carousel')}
                        >
                          <Icon name="rows" size={14} />
                          Carrusel
                        </button>
                        <button
                          type="button"
                          className={cn(section.layout === 'grid' && 'active')}
                          aria-pressed={section.layout === 'grid'}
                          onClick={() => setLayout(section.id, 'grid')}
                        >
                          <Icon name="grid" size={14} />
                          Cuadrícula
                        </button>
                      </div>
                    )}
                    <div className="section-move">
                      <button
                        type="button"
                        className="icon-btn"
                        onClick={() => move(index, index - 1)}
                        disabled={index === 0}
                        aria-label={`Subir ${info.title}`}
                        title="Subir"
                      >
                        <Icon name="chevronUp" size={17} />
                      </button>
                      <button
                        type="button"
                        className="icon-btn"
                        onClick={() => move(index, index + 1)}
                        disabled={index === sections.length - 1}
                        aria-label={`Bajar ${info.title}`}
                        title="Bajar"
                      >
                        <Icon name="chevronDown" size={17} />
                      </button>
                    </div>
                    <button
                      type="button"
                      role="switch"
                      aria-checked={section.enabled}
                      aria-label={`${section.enabled ? 'Ocultar' : 'Mostrar'} ${info.title} en el inicio`}
                      title={section.enabled ? 'Visible en el inicio' : 'Oculta en el inicio'}
                      className={cn('switch', section.enabled && 'is-on')}
                      onClick={() => toggle(section.id)}
                    >
                      <span className="switch-knob" />
                    </button>
                  </div>
                </li>
              );
            })}
          </ol>

          <p className="sr-only" role="status" aria-live="polite">
            {announcement}
          </p>
        </section>

        <div className="inline-alert inline-alert-info">
          <Icon name="info" size={18} />
          <div className="inline-alert-body">
            <p>
              ¿Quieres ver el resultado? Abre <Link to="/">el inicio</Link>. Los cambios se guardan automáticamente en
              tu perfil y no afectan a los demás.
            </p>
          </div>
        </div>
      </div>
    </div>
  );
}

/* -------------------------------------------------------------------------- */
/*                                   Perfiles                                 */
/* -------------------------------------------------------------------------- */

interface ProfileFormModalProps {
  mode: 'create' | 'edit';
  profile?: Profile;
  initialColor: string;
  onClose: () => void;
  onSave: (name: string, color: string) => Promise<void>;
}

function ProfileFormModal({ mode, profile, initialColor, onClose, onSave }: ProfileFormModalProps) {
  const editing = mode === 'edit';
  const [name, setName] = useState(profile?.name ?? '');
  const [color, setColor] = useState(profile?.avatar_color ?? initialColor);
  const [error, setError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const nameId = useId();
  const isCustomColor = !PROFILE_COLORS.includes(color);

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    if (submitting) return;
    const trimmed = name.trim();
    if (!trimmed) {
      setError('Escribe un nombre para el perfil.');
      return;
    }
    if (trimmed.length > 40) {
      setError('El nombre no puede superar 40 caracteres.');
      return;
    }
    if (!isHexColor(color)) {
      setError('Elige un color de avatar válido.');
      return;
    }
    setSubmitting(true);
    setError(null);
    try {
      await onSave(trimmed, color.toLowerCase());
      onClose();
    } catch (err) {
      setError(errorMessage(err, 'No se pudo guardar el perfil'));
      setSubmitting(false);
    }
  };

  return (
    <Modal
      open
      title={editing ? 'Editar perfil' : 'Nuevo perfil'}
      subtitle={
        editing
          ? 'Cambia el nombre o el color del avatar. El tema y el progreso se conservan.'
          : 'Cada perfil tiene su propio tema, secciones de inicio y progreso de visionado.'
      }
      onClose={() => {
        if (!submitting) onClose();
      }}
      size="sm"
      footer={
        <>
          <button type="button" className="btn btn-ghost" onClick={onClose} disabled={submitting}>
            Cancelar
          </button>
          <button type="submit" form="profile-form" className="btn btn-primary" disabled={submitting}>
            {submitting ? (
              <span className="spinner spinner-sm" aria-hidden="true" />
            ) : (
              <Icon name={editing ? 'check' : 'plus'} size={17} />
            )}
            {submitting ? 'Guardando…' : editing ? 'Guardar cambios' : 'Crear perfil'}
          </button>
        </>
      }
    >
      <form id="profile-form" className="form" onSubmit={(event) => void submit(event)} noValidate>
        {error ? (
          <div className="inline-alert inline-alert-error" role="alert">
            <Icon name="alert" size={18} />
            <p>{error}</p>
          </div>
        ) : null}

        <div className="profile-form-preview">
          <span className="avatar avatar-xl" style={{ background: color }} aria-hidden="true">
            {profileInitial(name || '?')}
          </span>
          <div>
            <p className="profile-form-name">{name.trim() || 'Nombre del perfil'}</p>
            <p className="profile-form-sub">{editing ? 'Perfil existente' : 'Perfil nuevo'}</p>
          </div>
        </div>

        <div className="field">
          <div className="field-label-row">
            <label className="field-label" htmlFor={nameId}>
              Nombre
            </label>
            <span className="char-count">{name.length}/40</span>
          </div>
          <input
            id={nameId}
            className="input"
            type="text"
            value={name}
            maxLength={40}
            placeholder="Por ejemplo: Ana, Cine en familia, Invitados…"
            autoComplete="off"
            autoFocus
            onChange={(event) => setName(event.target.value)}
          />
        </div>

        <fieldset className="field">
          <legend className="field-label">Color del avatar</legend>
          <div className="color-palette" role="radiogroup" aria-label="Color del avatar">
            {PROFILE_COLORS.map((preset) => {
              const active = color.toLowerCase() === preset.toLowerCase();
              return (
                <button
                  key={preset}
                  type="button"
                  role="radio"
                  aria-checked={active}
                  aria-label={`Color ${preset}`}
                  className={cn('palette-swatch', active && 'active')}
                  style={{ background: preset }}
                  onClick={() => setColor(preset)}
                >
                  {active ? <Icon name="check" size={16} /> : null}
                </button>
              );
            })}
            <label
              className={cn('palette-custom', isCustomColor && 'active')}
              title="Color personalizado"
              style={isCustomColor ? { background: color } : undefined}
            >
              <input
                type="color"
                value={color}
                onChange={(event) => setColor(event.target.value.toLowerCase())}
                aria-label="Color personalizado del avatar"
              />
              {isCustomColor ? <Icon name="check" size={16} /> : <Icon name="palette" size={16} />}
            </label>
          </div>
          <p className="field-hint">Solo es decorativo: ayuda a distinguir perfiles de un vistazo.</p>
        </fieldset>
      </form>
    </Modal>
  );
}

type ProfileModalState = { mode: 'create' } | { mode: 'edit'; profile: Profile } | null;

function profileSummary(profile: Profile): { presetName: string; enabledSections: number; totalSections: number } {
  const prefs = normalizePreferences(profile.preferences);
  const preset = findMatchingPreset(prefs.theme);
  const sections = prefs.home.sections;
  return {
    presetName: preset?.name ?? 'Personalizado',
    enabledSections: sections.filter((s) => s.enabled).length,
    totalSections: sections.length,
  };
}

function ProfilesTab() {
  const {
    profiles,
    activeProfile,
    switchProfile,
    createProfile,
    updateProfileMeta,
    deleteProfile,
    pushToast,
  } = useApp();
  const [modal, setModal] = useState<ProfileModalState>(null);
  const [deleteTarget, setDeleteTarget] = useState<Profile | null>(null);
  const [deleting, setDeleting] = useState(false);

  const useProfile = (profile: Profile) => {
    if (profile.id === activeProfile?.id) return;
    switchProfile(profile.id);
    pushToast('info', `Perfil cambiado a «${profile.name}»`, 'Ahora el tema, el inicio y el progreso son los de este perfil.');
  };

  const saveProfile = async (name: string, color: string) => {
    if (!modal) return;
    if (modal.mode === 'create') {
      const created = await createProfile(name, color);
      pushToast(
        'success',
        `Perfil «${created.name}» creado`,
        'Ya es el perfil activo. Personaliza su tema en la pestaña Apariencia.',
      );
    } else {
      const saved = await updateProfileMeta(modal.profile.id, { name, avatar_color: color });
      pushToast('success', 'Perfil actualizado', `«${saved.name}»`);
    }
  };

  const confirmDelete = async () => {
    const target = deleteTarget;
    if (!target || deleting) return;
    setDeleting(true);
    try {
      await deleteProfile(target.id);
      pushToast('success', `Perfil «${target.name}» eliminado`);
      setDeleteTarget(null);
    } catch (err) {
      pushToast('error', 'No se pudo eliminar el perfil', errorMessage(err));
    } finally {
      setDeleting(false);
    }
  };

  const onlyOne = profiles.length <= 1;
  const initialColor = PROFILE_COLORS[profiles.length % PROFILE_COLORS.length];

  return (
    <div className="profiles-tab">
      <div className="inline-alert inline-alert-info">
        <Icon name="users" size={18} />
        <div className="inline-alert-body">
          <p>
            <strong>Perfiles independientes:</strong> cada uno guarda su propio tema, secciones de inicio y progreso de
            visionado. Las bibliotecas, colecciones y archivos son compartidos por todos. El perfil activo se recuerda
            en este navegador.
          </p>
        </div>
      </div>

      <div className="profiles-head">
        <p className="profiles-count">{pluralize(profiles.length, 'perfil', 'perfiles')} en este servidor</p>
        <button type="button" className="btn btn-primary" onClick={() => setModal({ mode: 'create' })}>
          <Icon name="plus" size={17} />
          Nuevo perfil
        </button>
      </div>

      <div className="profiles-grid">
        {profiles.map((profile) => {
          const isActive = profile.id === activeProfile?.id;
          const summary = profileSummary(profile);
          return (
            <article key={profile.id} className={cn('profile-card', isActive && 'is-active')}>
              <div className="profile-card-top">
                <span className="avatar avatar-lg" style={{ background: profile.avatar_color }} aria-hidden="true">
                  {profileInitial(profile.name)}
                </span>
                <div className="profile-card-title">
                  <h3>{profile.name}</h3>
                  <p>
                    {profile.is_admin ? 'Administrador' : 'Perfil estándar'}
                    {profile.created_at ? ` · desde ${formatDate(profile.created_at)}` : ''}
                  </p>
                </div>
                {isActive ? (
                  <span className="badge badge-primary">
                    <Icon name="check" size={12} />
                    Activo
                  </span>
                ) : null}
              </div>

              <div className="profile-card-facts">
                <span className="meta-chip">
                  <Icon name="palette" size={13} />
                  Tema {summary.presetName}
                </span>
                <span className="meta-chip">
                  <Icon name="layout" size={13} />
                  {summary.enabledSections} de {summary.totalSections} secciones
                </span>
              </div>

              <div className="profile-card-actions">
                {isActive ? (
                  <span className="btn btn-secondary btn-sm is-current" aria-current="true">
                    <Icon name="check" size={15} />
                    En uso
                  </span>
                ) : (
                  <button type="button" className="btn btn-primary btn-sm" onClick={() => useProfile(profile)}>
                    <Icon name="user" size={15} />
                    Usar perfil
                  </button>
                )}
                <button
                  type="button"
                  className="btn btn-ghost btn-sm"
                  onClick={() => setModal({ mode: 'edit', profile })}
                >
                  <Icon name="pencil" size={15} />
                  Editar
                </button>
                <span className="profile-card-spacer" />
                <button
                  type="button"
                  className="icon-btn admin-action-icon admin-action-danger"
                  onClick={() => setDeleteTarget(profile)}
                  disabled={onlyOne}
                  title={onlyOne ? 'Debe existir al menos un perfil' : `Eliminar ${profile.name}`}
                  aria-label={`Eliminar perfil ${profile.name}`}
                >
                  <Icon name="trash" size={16} />
                </button>
              </div>
            </article>
          );
        })}
      </div>

      {onlyOne ? (
        <p className="profiles-note">
          <Icon name="info" size={15} />
          Debe existir al menos un perfil: crea otro antes de eliminar el último.
        </p>
      ) : null}

      {modal ? (
        <ProfileFormModal
          key={modal.mode === 'edit' ? `edit-${modal.profile.id}` : 'create'}
          mode={modal.mode}
          profile={modal.mode === 'edit' ? modal.profile : undefined}
          initialColor={initialColor}
          onClose={() => setModal(null)}
          onSave={saveProfile}
        />
      ) : null}

      <ConfirmDialog
        open={deleteTarget !== null}
        title="Eliminar perfil"
        message={
          deleteTarget ? (
            <>
              <p>
                ¿Seguro que quieres eliminar el perfil <strong>«{deleteTarget.name}»</strong>? Se borrarán su tema, sus
                secciones de inicio y su progreso de visionado.
              </p>
              {deleteTarget.id === activeProfile?.id ? (
                <p>Es el perfil activo: al eliminarlo se pasará automáticamente a otro perfil.</p>
              ) : null}
              <p>Las bibliotecas, colecciones y archivos no se modifican.</p>
            </>
          ) : null
        }
        confirmLabel="Eliminar perfil"
        busy={deleting}
        onConfirm={() => void confirmDelete()}
        onClose={() => {
          if (!deleting) setDeleteTarget(null);
        }}
      />
    </div>
  );
}

/* -------------------------------------------------------------------------- */
/*                                   Sistema                                  */
/* -------------------------------------------------------------------------- */

function formatScanInterval(seconds: number): string {
  if (!seconds || seconds <= 0) return 'Desactivado';
  if (seconds < 60) return `Cada ${seconds} s`;
  return `Cada ${formatRuntime(seconds)}`;
}

function ToolStatus({ label, tool, icon }: { label: string; tool: ToolInfo; icon: IconName }) {
  return (
    <div className="sys-tool">
      <div className="sys-tool-head">
        <span className="sys-tool-icon" aria-hidden="true">
          <Icon name={icon} size={17} />
        </span>
        <strong>{label}</strong>
        <span className={cn('badge', tool.available ? 'badge-success' : 'badge-muted')}>
          {tool.available ? 'Disponible' : tool.requested ? 'No encontrado' : 'Desactivado'}
        </span>
      </div>
      {tool.available ? (
        <>
          {tool.version ? (
            <p className="sys-tool-version" title={tool.version}>
              {tool.version}
            </p>
          ) : null}
          {tool.path ? <code className="sys-tool-path">{tool.path}</code> : null}
        </>
      ) : (
        <p className="sys-tool-missing">
          {tool.requested
            ? `No se encontró «${tool.requested}» en el PATH del contenedor. La imagen Docker incluye FFmpeg y FFprobe.`
            : 'Desactivado en esta instancia (variable de entorno vacía).'}
        </p>
      )}
    </div>
  );
}

function InfoRow({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div className="sys-row">
      <dt>{label}</dt>
      <dd>{children}</dd>
    </div>
  );
}

function SystemTab() {
  const { libraries, refresh, pushToast } = useApp();
  const [info, setInfo] = useState<SystemInfo | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [reloadTick, setReloadTick] = useState(0);
  const [scanBusy, setScanBusy] = useState(false);

  useEffect(() => {
    let ignore = false;
    setLoading(true);
    setError(null);
    api.systemInfo()
      .then((data) => {
        if (ignore) return;
        setInfo(data);
        setLoading(false);
      })
      .catch((err: unknown) => {
        if (ignore) return;
        setError(errorMessage(err, 'No se pudo cargar la información del servidor'));
        setLoading(false);
      });
    return () => {
      ignore = true;
    };
  }, [reloadTick]);

  const scanAll = async () => {
    if (scanBusy) return;
    if (libraries.length === 0) {
      pushToast('info', 'No hay bibliotecas que escanear', 'Crea una biblioteca en Administrar → Bibliotecas.');
      return;
    }
    setScanBusy(true);
    try {
      const { jobs } = await api.libraries.scanAll();
      if (jobs.length === 0) {
        pushToast('info', 'No se pudo iniciar ningún escaneo');
        return;
      }
      pushToast('info', 'Escaneando bibliotecas…', `${jobs.length} ${jobs.length === 1 ? 'biblioteca en curso' : 'bibliotecas en curso'}`);
      const finished = await Promise.all(jobs.map((job) => waitForJob(job.id).catch(() => null)));
      const valid = finished.filter((job): job is Job => job !== null);
      const failed = valid.filter((job) => job.status !== 'success' && job.status !== 'cancelled');
      const added = valid.reduce((sum, job) => sum + job.stats.added, 0);
      const updated = valid.reduce((sum, job) => sum + job.stats.updated, 0);
      if (failed.length > 0) {
        pushToast(
          'error',
          'Algún escaneo ha fallado',
          failed.map((job) => `${job.library_name}: ${job.error ?? job.status}`).join(' · '),
        );
      } else {
        pushToast('success', 'Escaneo completado', `${added} añadidos · ${updated} actualizados`);
      }
      refresh();
      setReloadTick((t) => t + 1);
    } catch (err) {
      pushToast('error', 'No se pudo iniciar el escaneo', errorMessage(err));
    } finally {
      setScanBusy(false);
    }
  };

  if (loading && !info) {
    return (
      <div className="sys-grid" aria-busy="true" aria-label="Cargando información del sistema">
        {Array.from({ length: 4 }).map((_, i) => (
          <div key={i} className="settings-card sys-card">
            <div className="skeleton skeleton-line skeleton-line-sm" />
            <div className="skeleton skeleton-line" />
            <div className="skeleton skeleton-line" />
            <div className="skeleton skeleton-line skeleton-line-sm" />
          </div>
        ))}
      </div>
    );
  }

  if (error && !info) {
    return (
      <EmptyState
        icon="alert"
        title="No se pudo cargar la información del servidor"
        description={error}
        actions={
          <button type="button" className="btn btn-primary" onClick={() => setReloadTick((t) => t + 1)}>
            <Icon name="refresh" size={17} />
            Reintentar
          </button>
        }
      />
    );
  }

  if (!info) return null;

  return (
    <div className="system-tab">
      <div className="system-banner">
        <div className="system-banner-main">
          <span className="system-banner-icon" aria-hidden="true">
            <Icon name="zap" size={22} />
          </span>
          <div>
            <p className="eyebrow">Modo de reproducción</p>
            <h2>Direct Play activo · Transcodificación no incluida en este MVP</h2>
            <p>
              Matflix sirve los archivos originales con soporte de <code>Range</code> (sin recodificar), lo que mantiene
              el consumo de CPU y RAM casi nulo. La transcodificación con FFmpeg y VAAPI/QSV llegará en el próximo
              módulo.
            </p>
          </div>
        </div>
        <div className="system-banner-actions">
          <button type="button" className="btn btn-glass btn-sm" onClick={() => setReloadTick((t) => t + 1)}>
            <Icon name="refresh" size={15} />
            Actualizar
          </button>
          <button
            type="button"
            className="btn btn-primary btn-sm"
            onClick={() => void scanAll()}
            disabled={scanBusy || libraries.length === 0}
          >
            {scanBusy ? <span className="spinner spinner-sm" aria-hidden="true" /> : <Icon name="scan" size={15} />}
            {scanBusy ? 'Escaneando…' : 'Escanear bibliotecas'}
          </button>
        </div>
      </div>

      <div className="sys-grid">
        <section className="settings-card sys-card">
          <div className="sys-card-head">
            <span className="sys-card-icon" aria-hidden="true">
              <Icon name="server" size={18} />
            </span>
            <h2>Servidor</h2>
          </div>
          <dl className="sys-rows">
            <InfoRow label="Versión">
              <span className="badge badge-primary">Matflix {info.version}</span>
            </InfoRow>
            <InfoRow label="Entorno">
              {info.go_version} · {info.os}/{info.arch}
            </InfoRow>
            <InfoRow label="CPU">{countLabel(info.num_cpu, 'núcleo', 'núcleos')} lógicos</InfoRow>
            <InfoRow label="En marcha desde">
              {formatDateTime(info.started_at)}
              <span className="sys-row-note"> · {formatUptime(info.uptime_sec)} en activo</span>
            </InfoRow>
          </dl>
        </section>

        <section className="settings-card sys-card">
          <div className="sys-card-head">
            <span className="sys-card-icon" aria-hidden="true">
              <Icon name="database" size={18} />
            </span>
            <h2>Almacenamiento y caché</h2>
          </div>
          <dl className="sys-rows">
            <InfoRow label="Directorio de datos">
              <code className="sys-code">{info.data_dir}</code>
              <span className="sys-row-note">SQLite, ajustes y carátulas en caché</span>
            </InfoRow>
            <InfoRow label="Rutas de medios">
              <ul className="sys-roots">
                {info.media_roots.map((root) => (
                  <li key={root.path}>
                    <span className={cn('badge', root.exists ? 'badge-success' : 'badge-danger')}>
                      {root.exists ? 'Disponible' : 'No encontrada'}
                    </span>
                    <span className="sys-root-label">{root.label}</span>
                    <code>{root.path}</code>
                  </li>
                ))}
              </ul>
            </InfoRow>
          </dl>
        </section>

        <section className="settings-card sys-card">
          <div className="sys-card-head">
            <span className="sys-card-icon" aria-hidden="true">
              <Icon name="film" size={18} />
            </span>
            <h2>Reproducción y herramientas</h2>
          </div>
          <div className="sys-tools">
            <ToolStatus label="FFprobe" tool={info.ffprobe} icon={info.ffprobe.available ? 'check' : 'alert'} />
            <ToolStatus label="FFmpeg" tool={info.ffmpeg} icon={info.ffmpeg.available ? 'check' : 'alert'} />
          </div>
          <p className="field-hint">
            FFprobe se usa para leer duración, resolución y códecs al indexar. FFmpeg queda listo para el futuro módulo
            de transcodificación.
          </p>
        </section>

        <section className="settings-card sys-card">
          <div className="sys-card-head">
            <span className="sys-card-icon" aria-hidden="true">
              <Icon name="cpu" size={18} />
            </span>
            <h2>Aceleración por hardware</h2>
          </div>
          <dl className="sys-rows">
            <InfoRow label="Direct Play">
              <span className="badge badge-success">
                <Icon name="check" size={12} />
                {info.direct_play ? 'Activo' : 'No disponible'}
              </span>
            </InfoRow>
            <InfoRow label="Transcodificación">
              <span className="badge badge-muted">{info.transcoding ? 'Activa' : 'No incluida en el MVP'}</span>
            </InfoRow>
            <InfoRow label="Dispositivo VAAPI">
              <code className="sys-code">{info.hwaccel.vaapi_device}</code>
            </InfoRow>
            <InfoRow label="Detectado en el contenedor">
              <span className={cn('badge', info.hwaccel.vaapi_detected ? 'badge-success' : 'badge-muted')}>
                {info.hwaccel.vaapi_detected ? 'Sí' : 'No'}
              </span>
            </InfoRow>
            <InfoRow label="Uso por el transcodificador">
              <span className="badge badge-muted">
                {info.hwaccel.used_by_transcoder ? 'En uso' : 'Reservado para el próximo módulo'}
              </span>
            </InfoRow>
          </dl>
          <p className="field-hint">
            Para habilitar VAAPI en el futuro, descomenta el bloque <code>/dev/dri</code> en <code>docker-compose.yml</code>{' '}
            y añade tu usuario a los grupos <code>video</code> y <code>render</code>.
          </p>
        </section>

        <section className="settings-card sys-card">
          <div className="sys-card-head">
            <span className="sys-card-icon" aria-hidden="true">
              <Icon name="scan" size={18} />
            </span>
            <h2>Escaneo automático</h2>
          </div>
          <dl className="sys-rows">
            <InfoRow label="Al arrancar">
              <span className={cn('badge', info.scan_on_start ? 'badge-success' : 'badge-muted')}>
                {info.scan_on_start ? 'Activado' : 'Desactivado'}
              </span>
            </InfoRow>
            <InfoRow label="Escaneo periódico">
              <span className={cn('badge', info.scan_interval_seconds > 0 ? 'badge-success' : 'badge-muted')}>
                {formatScanInterval(info.scan_interval_seconds)}
              </span>
            </InfoRow>
            <InfoRow label="Bibliotecas">
              {pluralize(libraries.length, 'biblioteca configurada', 'bibliotecas configuradas')}
            </InfoRow>
          </dl>
          <p className="field-hint">
            Se configuran con <code>MATFLIX_SCAN_ON_START</code> y <code>MATFLIX_SCAN_INTERVAL</code> en{' '}
            <code>docker-compose.yml</code> (por ejemplo <code>6h</code> o <code>30m</code>). Los cambios requieren
            reiniciar el contenedor.
          </p>
        </section>

        <section className="settings-card sys-card sys-card-roadmap">
          <div className="sys-card-head">
            <span className="sys-card-icon" aria-hidden="true">
              <Icon name="sparkles" size={18} />
            </span>
            <h2>Próximos módulos</h2>
          </div>
          <ul className="roadmap-list">
            <li>
              <span className="roadmap-icon" aria-hidden="true">
                <Icon name="zap" size={17} />
              </span>
              <div>
                <strong>Transcodificación con hardware</strong>
                <p>FFmpeg con VAAPI/QSV para navegadores sin códecs compatibles, con decisión automática Direct Play → Transcodificar.</p>
              </div>
              <span className="badge badge-muted">Planificado</span>
            </li>
            <li>
              <span className="roadmap-icon" aria-hidden="true">
                <Icon name="globe" size={17} />
              </span>
              <div>
                <strong>Metadatos y carátulas TMDB</strong>
                <p>Sinopsis, reparto, géneros, carátulas y fondos oficiales en español, con caché local en SQLite.</p>
              </div>
              <span className="badge badge-muted">Planificado</span>
            </li>
            <li>
              <span className="roadmap-icon" aria-hidden="true">
                <Icon name="shield" size={17} />
              </span>
              <div>
                <strong>Acceso y perfiles avanzados</strong>
                <p>Autenticación opcional con PIN o cuentas para exponer Matflix fuera de la red local.</p>
              </div>
              <span className="badge badge-muted">Planificado</span>
            </li>
          </ul>
        </section>
      </div>
    </div>
  );
}
