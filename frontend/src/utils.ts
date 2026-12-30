import type { IconName } from './components/Icon';
import type { LibraryType, Media, MediaKind, Progress, SectionLayout } from './types';

export function cn(...parts: Array<string | false | null | undefined>): string {
  return parts.filter(Boolean).join(' ');
}

export function hexToRgb(hex: string): [number, number, number] | null {
  const m = /^#?([0-9a-f]{6})$/i.exec(hex.trim());
  if (!m) return null;
  const n = parseInt(m[1], 16);
  return [(n >> 16) & 255, (n >> 8) & 255, n & 255];
}

export function withAlpha(hex: string, alpha: number): string {
  const rgb = hexToRgb(hex);
  if (!rgb) return `rgba(124, 92, 255, ${alpha})`;
  return `rgba(${rgb[0]}, ${rgb[1]}, ${rgb[2]}, ${alpha})`;
}

/** Convierte segundos a "1:23:45" o "12:34". */
export function formatClock(totalSeconds: number): string {
  if (!Number.isFinite(totalSeconds) || totalSeconds < 0) return '0:00';
  const total = Math.floor(totalSeconds);
  const h = Math.floor(total / 3600);
  const m = Math.floor((total % 3600) / 60);
  const s = total % 60;
  if (h > 0) return `${h}:${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`;
  return `${m}:${String(s).padStart(2, '0')}`;
}

/** Duración legible: "2 h 15 min", "45 min", "1 min". */
export function formatRuntime(seconds?: number): string {
  if (!seconds || seconds <= 0) return '';
  const minutes = Math.round(seconds / 60);
  if (minutes < 1) return '< 1 min';
  const h = Math.floor(minutes / 60);
  const m = minutes % 60;
  if (h === 0) return `${m} min`;
  return m === 0 ? `${h} h` : `${h} h ${m} min`;
}

export function formatBytes(bytes?: number): string {
  if (!bytes || bytes <= 0) return '';
  const units = ['B', 'KB', 'MB', 'GB', 'TB'];
  let value = bytes;
  let i = 0;
  while (value >= 1024 && i < units.length - 1) {
    value /= 1024;
    i += 1;
  }
  const digits = value >= 100 || i === 0 ? 0 : value >= 10 ? 1 : 2;
  return `${value.toFixed(digits)} ${units[i]}`;
}

/** La API devuelve timestamps con 6 decimales; los truncamos a milisegundos. */
export function parseServerDate(iso?: string): Date | null {
  if (!iso) return null;
  const normalized = iso.replace(/(\.\d{3})\d+/, '$1');
  const d = new Date(normalized);
  return Number.isNaN(d.getTime()) ? null : d;
}

const dateFmt = new Intl.DateTimeFormat('es-ES', { day: 'numeric', month: 'short', year: 'numeric' });
const dateTimeFmt = new Intl.DateTimeFormat('es-ES', { day: 'numeric', month: 'short', year: 'numeric', hour: '2-digit', minute: '2-digit' });

export function formatDate(iso?: string): string {
  const d = parseServerDate(iso);
  return d ? dateFmt.format(d) : '';
}

export function formatDateTime(iso?: string): string {
  const d = parseServerDate(iso);
  return d ? dateTimeFmt.format(d) : '';
}

export function formatRelative(iso?: string): string {
  const d = parseServerDate(iso);
  if (!d) return '';
  const diffSec = Math.round((Date.now() - d.getTime()) / 1000);
  if (diffSec < 45) return 'hace un momento';
  const min = Math.round(diffSec / 60);
  if (min < 60) return `hace ${min} min`;
  const h = Math.round(min / 60);
  if (h < 24) return `hace ${h} h`;
  const days = Math.round(h / 24);
  if (days < 7) return days === 1 ? 'hace 1 día' : `hace ${days} días`;
  return dateFmt.format(d);
}

export function formatUptime(seconds: number): string {
  if (!Number.isFinite(seconds) || seconds < 0) return '—';
  const s = Math.floor(seconds);
  const d = Math.floor(s / 86400);
  const h = Math.floor((s % 86400) / 3600);
  const m = Math.floor((s % 3600) / 60);
  if (d > 0) return `${d} d ${h} h`;
  if (h > 0) return `${h} h ${m} min`;
  if (m > 0) return `${m} min`;
  return `${s} s`;
}

export function episodeCode(season?: number, episode?: number): string {
  const parts: string[] = [];
  if (typeof season === 'number') parts.push(season === 0 ? 'Especial' : `T${season}`);
  if (typeof episode === 'number') parts.push(`E${episode}`);
  return parts.join(' ');
}

export function mediaHeading(media: Media): string {
  if (media.kind === 'episode' && media.series_title) return media.series_title;
  return media.title;
}

/** Línea corta para tarjetas: "T1 E2 · Piloto" o "1999 · Películas". */
export function mediaCardMeta(media: Media): string {
  const parts: string[] = [];
  if (media.kind === 'episode') {
    const code = episodeCode(media.season, media.episode);
    if (code) parts.push(code);
    if (media.title) parts.push(media.title);
  } else if (media.year) {
    parts.push(String(media.year));
  }
  if (!parts.length && media.library_name) parts.push(media.library_name);
  return parts.join(' · ');
}

export function mediaKindLabel(kind: MediaKind): string {
  switch (kind) {
    case 'movie':
      return 'Película';
    case 'episode':
      return 'Episodio';
    default:
      return 'Vídeo';
  }
}

export function libraryTypeLabel(type: LibraryType | string): string {
  switch (type) {
    case 'movies':
      return 'Películas';
    case 'series':
      return 'Series';
    case 'other':
      return 'Otros';
    default:
      return type;
  }
}

export function libraryTypeIcon(type: LibraryType | string): IconName {
  switch (type) {
    case 'movies':
      return 'film';
    case 'series':
      return 'tv';
    default:
      return 'folder';
  }
}

export function resolutionLabel(width?: number, height?: number): string {
  if (!width || !height) return '';
  if (width >= 7000 || height >= 4000) return `8K · ${width}×${height}`;
  if (width >= 3500 || height >= 2000) return `4K · ${width}×${height}`;
  if (width >= 2500 || height >= 1400) return `2K · ${width}×${height}`;
  if (width >= 1900 || height >= 1000) return `Full HD · ${width}×${height}`;
  if (width >= 1280 || height >= 700) return `HD · ${width}×${height}`;
  return `${width}×${height}`;
}

export function progressPercent(progress?: Progress, fallbackDuration = 0): number {
  if (!progress) return 0;
  const duration = progress.duration_sec > 0 ? progress.duration_sec : fallbackDuration;
  if (duration <= 0) return 0;
  return Math.max(0, Math.min(100, (progress.position_sec / duration) * 100));
}

export function sectionLayoutLabel(layout: SectionLayout): string {
  switch (layout) {
    case 'hero':
      return 'Portada';
    case 'grid':
      return 'Cuadrícula';
    default:
      return 'Carrusel';
  }
}

/** Extrae un mensaje legible de cualquier error desconocido. */
export function errorMessage(err: unknown, fallback = 'Ha ocurrido un error inesperado'): string {
  if (err instanceof Error && err.message) return err.message;
  if (typeof err === 'string' && err) return err;
  return fallback;
}

export function pluralize(count: number, singular: string, plural: string): string {
  return `${count} ${count === 1 ? singular : plural}`;
}

/** "1 episodio" / "12 episodios"; "1 temporada" / "3 temporadas". */
export function countLabel(count: number, singular: string, plural: string): string {
  return `${count} ${count === 1 ? singular : plural}`;
}

export function profileInitial(name: string): string {
  const trimmed = name.trim();
  return trimmed ? trimmed.charAt(0).toUpperCase() : '?';
}

export function isRunningStatus(status: string): boolean {
  return status === 'running' || status === 'queued';
}
