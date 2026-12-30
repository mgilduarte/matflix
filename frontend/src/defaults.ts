import type {
  BgMode,
  FontChoice,
  HomeSectionPref,
  PosterSize,
  Preferences,
  SectionId,
  ThemePrefs,
} from './types';
import type { IconName } from './components/Icon';

export const DEFAULT_THEME: ThemePrefs = {
  preset: 'midnight',
  primary: '#7c5cff',
  secondary: '#22d3ee',
  bgMode: 'dark',
  bgColor: '#0a0c14',
  posterSize: 'md',
  radius: 18,
  fontFamily: 'inter',
  blur: 18,
  customCss: '',
};

export interface ThemePreset {
  id: string;
  name: string;
  description: string;
  primary: string;
  secondary: string;
  bgMode: BgMode;
  bgColor: string;
}

export const THEME_PRESETS: ThemePreset[] = [
  { id: 'midnight', name: 'Midnight', description: 'Violeta y cian sobre noche profunda', primary: '#7c5cff', secondary: '#22d3ee', bgMode: 'dark', bgColor: '#0a0c14' },
  { id: 'aurora', name: 'Aurora', description: 'Verdes boreales y turquesa', primary: '#34d399', secondary: '#22d3ee', bgMode: 'dark', bgColor: '#06110f' },
  { id: 'ember', name: 'Ember', description: 'Rosa cálido y ámbar', primary: '#fb7185', secondary: '#f59e0b', bgMode: 'dark', bgColor: '#120a0b' },
  { id: 'nord', name: 'Nord', description: 'Azul hielo y salvia', primary: '#88c0d0', secondary: '#a3be8c', bgMode: 'dark', bgColor: '#0f141c' },
  { id: 'amoled', name: 'AMOLED', description: 'Negro puro para paneles OLED', primary: '#a78bfa', secondary: '#22d3ee', bgMode: 'amoled', bgColor: '#000000' },
  { id: 'glass', name: 'Glass', description: 'Cristal esmerilado rosa y azul', primary: '#f472b6', secondary: '#60a5fa', bgMode: 'translucent', bgColor: '#0b1020' },
];

export const BG_MODES: { id: BgMode; name: string; description: string }[] = [
  { id: 'dark', name: 'Oscuro', description: 'Fondo sólido con brillos suaves' },
  { id: 'amoled', name: 'AMOLED', description: 'Negro puro, mínimo consumo' },
  { id: 'translucent', name: 'Translúcido', description: 'Cristal desenfocado y degradados' },
];

export const FONT_OPTIONS: { id: FontChoice; name: string; sample: string }[] = [
  { id: 'inter', name: 'Inter', sample: 'Aa' },
  { id: 'outfit', name: 'Outfit', sample: 'Aa' },
  { id: 'mono', name: 'Mono', sample: 'Aa' },
  { id: 'system', name: 'Sistema', sample: 'Aa' },
];

export const POSTER_OPTIONS: { id: PosterSize; name: string; width: number }[] = [
  { id: 'sm', name: 'Pequeño', width: 132 },
  { id: 'md', name: 'Medio', width: 168 },
  { id: 'lg', name: 'Grande', width: 208 },
  { id: 'xl', name: 'XL', width: 256 },
];

export const POSTER_WIDTHS: Record<PosterSize, number> = {
  sm: 132,
  md: 168,
  lg: 208,
  xl: 256,
};

export const FONT_STACKS: Record<FontChoice, { sans: string; display: string }> = {
  inter: { sans: "'Inter Variable', system-ui, sans-serif", display: "'Outfit Variable', 'Inter Variable', system-ui, sans-serif" },
  outfit: { sans: "'Outfit Variable', system-ui, sans-serif", display: "'Outfit Variable', system-ui, sans-serif" },
  mono: { sans: "'JetBrains Mono Variable', ui-monospace, monospace", display: "'JetBrains Mono Variable', ui-monospace, monospace" },
  system: { sans: "system-ui, -apple-system, 'Segoe UI', Roboto, sans-serif", display: "system-ui, -apple-system, 'Segoe UI', Roboto, sans-serif" },
};

export const DEFAULT_SECTIONS: HomeSectionPref[] = [
  { id: 'featured', enabled: true, layout: 'hero' },
  { id: 'continue-watching', enabled: true, layout: 'carousel' },
  { id: 'recently-added', enabled: true, layout: 'carousel' },
  { id: 'libraries', enabled: true, layout: 'grid' },
  { id: 'collections', enabled: true, layout: 'carousel' },
  { id: 'movies', enabled: true, layout: 'carousel' },
  { id: 'series', enabled: true, layout: 'carousel' },
];

export const DEFAULT_PREFERENCES: Preferences = {
  theme: DEFAULT_THEME,
  home: { sections: DEFAULT_SECTIONS },
};

export interface SectionInfo {
  id: SectionId;
  title: string;
  description: string;
  icon: IconName;
  fixedLayout?: 'hero' | 'grid';
}

export const SECTION_INFO: Record<SectionId, SectionInfo> = {
  featured: {
    id: 'featured',
    title: 'Destacado',
    description: 'Portada grande con el último título añadido.',
    icon: 'sparkles',
    fixedLayout: 'hero',
  },
  'continue-watching': {
    id: 'continue-watching',
    title: 'Continuar viendo',
    description: 'Películas y episodios que dejaste a medias en este perfil.',
    icon: 'play',
  },
  'recently-added': {
    id: 'recently-added',
    title: 'Añadidos recientemente',
    description: 'Los últimos archivos indexados en cualquier biblioteca.',
    icon: 'clock',
  },
  libraries: {
    id: 'libraries',
    title: 'Bibliotecas',
    description: 'Accesos directos a tus bibliotecas configuradas.',
    icon: 'library',
    fixedLayout: 'grid',
  },
  collections: {
    id: 'collections',
    title: 'Colecciones',
    description: 'Listas curadas manualmente por ti.',
    icon: 'layers',
  },
  movies: {
    id: 'movies',
    title: 'Películas',
    description: 'Películas de todas tus bibliotecas de tipo Películas.',
    icon: 'film',
  },
  series: {
    id: 'series',
    title: 'Series',
    description: 'Series agrupadas por temporadas y episodios.',
    icon: 'tv',
  },
};

export const SECTION_ORDER: SectionId[] = DEFAULT_SECTIONS.map((s) => s.id);

export const PROFILE_COLORS = ['#7c5cff', '#22d3ee', '#f472b6', '#f59e0b', '#34d399', '#fb7185', '#60a5fa', '#a78bfa'];

const HEX_COLOR = /^#[0-9a-fA-F]{6}$/;

export function isHexColor(value: unknown): value is string {
  return typeof value === 'string' && HEX_COLOR.test(value);
}

function isObj(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function clampNumber(value: unknown, min: number, max: number, fallback: number): number {
  const n = typeof value === 'number' ? value : Number(value);
  if (!Number.isFinite(n)) return fallback;
  return Math.min(max, Math.max(min, Math.round(n)));
}

/**
 * Normaliza las preferencias recibidas del backend: completa campos nuevos,
 * descarta valores inválidos y garantiza que todas las secciones existan una
 * sola vez (respetando el orden guardado por el usuario).
 */
export function normalizePreferences(raw: unknown): Preferences {
  const root = isObj(raw) ? raw : {};
  const rawTheme = isObj(root.theme) ? root.theme : {};
  const rawBg = rawTheme.bgMode;
  const bgMode: BgMode = rawBg === 'amoled' || rawBg === 'translucent' || rawBg === 'dark' ? rawBg : DEFAULT_THEME.bgMode;
  const rawPoster = rawTheme.posterSize;
  const posterSize: PosterSize = rawPoster === 'sm' || rawPoster === 'md' || rawPoster === 'lg' || rawPoster === 'xl' ? rawPoster : DEFAULT_THEME.posterSize;
  const rawFont = rawTheme.fontFamily;
  const fontFamily: FontChoice = rawFont === 'outfit' || rawFont === 'mono' || rawFont === 'system' || rawFont === 'inter' ? rawFont : DEFAULT_THEME.fontFamily;

  const theme: ThemePrefs = {
    preset: typeof rawTheme.preset === 'string' && rawTheme.preset.trim() ? rawTheme.preset : DEFAULT_THEME.preset,
    primary: isHexColor(rawTheme.primary) ? rawTheme.primary : DEFAULT_THEME.primary,
    secondary: isHexColor(rawTheme.secondary) ? rawTheme.secondary : DEFAULT_THEME.secondary,
    bgMode,
    bgColor: isHexColor(rawTheme.bgColor) ? rawTheme.bgColor : DEFAULT_THEME.bgColor,
    posterSize,
    radius: clampNumber(rawTheme.radius, 0, 32, DEFAULT_THEME.radius),
    fontFamily,
    blur: clampNumber(rawTheme.blur, 0, 40, DEFAULT_THEME.blur),
    customCss: typeof rawTheme.customCss === 'string' ? rawTheme.customCss.slice(0, 30000) : '',
  };

  const rawHome = isObj(root.home) ? root.home : {};
  const rawSections = Array.isArray(rawHome.sections) ? rawHome.sections : [];
  const seen = new Set<SectionId>();
  const sections: HomeSectionPref[] = [];
  for (const item of rawSections) {
    if (!isObj(item)) continue;
    const id = item.id;
    if (typeof id !== 'string' || !(id in SECTION_INFO)) continue;
    const sid = id as SectionId;
    if (seen.has(sid)) continue;
    seen.add(sid);
    const info = SECTION_INFO[sid];
    let layout: HomeSectionPref['layout'];
    if (info.fixedLayout) {
      layout = info.fixedLayout;
    } else {
      layout = item.layout === 'grid' ? 'grid' : 'carousel';
    }
    sections.push({ id: sid, enabled: item.enabled !== false, layout });
  }
  for (const def of DEFAULT_SECTIONS) {
    if (!seen.has(def.id)) sections.push({ ...def });
  }

  return { theme, home: { sections } };
}

export function findPreset(id: string): ThemePreset | undefined {
  return THEME_PRESETS.find((p) => p.id === id);
}
