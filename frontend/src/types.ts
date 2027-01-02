// Tipos compartidos con la API Go de Matflix.

export type LibraryType = 'movies' | 'series' | 'other';
export type MediaKind = 'movie' | 'episode' | 'other';
export type BgMode = 'dark' | 'amoled' | 'translucent';
export type PosterSize = 'sm' | 'md' | 'lg' | 'xl';
export type FontChoice = 'inter' | 'outfit' | 'mono' | 'system';
export type SectionLayout = 'carousel' | 'grid' | 'hero';
export type SectionId =
  | 'featured'
  | 'continue-watching'
  | 'recently-added'
  | 'libraries'
  | 'collections'
  | 'movies'
  | 'series';

export interface ThemePrefs {
  preset: string;
  primary: string;
  secondary: string;
  bgMode: BgMode;
  bgColor: string;
  posterSize: PosterSize;
  radius: number;
  fontFamily: FontChoice;
  blur: number;
  customCss: string;
}

export interface HomeSectionPref {
  id: SectionId;
  enabled: boolean;
  layout: SectionLayout;
}

export interface Preferences {
  theme: ThemePrefs;
  home: {
    sections: HomeSectionPref[];
  };
}

export interface Profile {
  id: number;
  name: string;
  avatar_color: string;
  is_admin: boolean;
  preferences: Preferences;
  created_at: string;
  updated_at: string;
}

export interface Library {
  id: number;
  name: string;
  type: LibraryType;
  path: string;
  created_at: string;
  updated_at: string;
  last_scan_at?: string;
  last_scan_status: string;
  last_scan_error?: string;
  item_count: number;
  series_count: number;
}

export interface Progress {
  position_sec: number;
  duration_sec: number;
  played: boolean;
  updated_at: string;
}

export interface Media {
  id: number;
  library_id: number;
  library_name?: string;
  library_type?: string;
  rel_path?: string;
  title: string;
  sort_title?: string;
  year?: number;
  season?: number;
  episode?: number;
  kind: MediaKind;
  series_key?: string;
  series_title?: string;
  overview?: string;
  duration_sec?: number;
  width?: number;
  height?: number;
  video_codec?: string;
  audio_codec?: string;
  container?: string;
  size_bytes?: number;
  added_at: string;
  updated_at?: string;
  poster_url: string;
  backdrop_url: string;
  stream_url?: string;
  progress?: Progress;
}

export interface SeriesCard {
  key: string;
  title: string;
  year?: number;
  poster_url: string;
  backdrop_url: string;
  episode_count: number;
  season_count: number;
  added_at: string;
}

export interface Season {
  number: number;
  episodes: Media[];
}

export interface SeriesDetail extends SeriesCard {
  seasons: Season[];
}

export interface Collection {
  id: number;
  name: string;
  description?: string;
  item_count: number;
  cover_url?: string;
  contains_media?: boolean;
  items?: Media[];
  created_at?: string;
  updated_at?: string;
}

export interface ScanStats {
  found: number;
  added: number;
  updated: number;
  removed: number;
  unchanged: number;
  probed: number;
  artwork_updated: number;
  errors: number;
  duration_ms: number;
}

export type JobStatus = 'running' | 'queued' | 'success' | 'error' | 'cancelled';

export interface Job {
  id: string;
  library_id: number;
  library_name: string;
  status: JobStatus;
  started_at: string;
  finished_at?: string;
  stats: ScanStats;
  error?: string;
}

export interface HomeSection {
  id: SectionId;
  title: string;
  layout: SectionLayout;
  items: Media[] | SeriesCard[] | Library[] | Collection[];
}

export interface HomeResponse {
  profile_id: number;
  sections: HomeSection[];
}

export interface FSRoot {
  path: string;
  label: string;
  exists: boolean;
}

export interface FSEntry {
  name: string;
  path: string;
  is_dir: boolean;
}

export interface FSBrowse {
  path: string;
  parent: string | null;
  is_root: boolean;
  root: FSRoot;
  video_files: number;
  entries: FSEntry[];
  roots: FSRoot[];
}

export interface ToolInfo {
  requested: string;
  available: boolean;
  path?: string;
  version?: string;
}

export interface SystemInfo {
  version: string;
  go_version: string;
  os: string;
  arch: string;
  num_cpu: number;
  started_at: string;
  uptime_sec: number;
  data_dir: string;
  media_roots: FSRoot[];
  ffmpeg: ToolInfo;
  ffprobe: ToolInfo;
  direct_play: boolean;
  transcoding: boolean;
  scan_interval_seconds: number;
  scan_on_start: boolean;
  hwaccel: {
    vaapi_device: string;
    vaapi_detected: boolean;
    used_by_transcoder: boolean;
  };
}

export interface LibraryItemsResponse {
  library: Library;
  items: Media[] | SeriesCard[];
  total: number;
  limit: number;
  offset: number;
}

export interface SearchResponse {
  query: string;
  media: Media[];
  series: SeriesCard[];
}

// Tipos para búsqueda TMDB
export interface TMDBSearchResult {
  id: number;
  title: string;
  original_title: string;
  overview: string;
  release_date: string;
  poster_path: string;
  backdrop_path: string;
  vote_average: number;
}

export interface TMDBSearchSeriesResult {
  id: number;
  name: string;
  overview: string;
  first_air_date: string;
  poster_path: string;
  backdrop_path: string;
  vote_average: number;
}

export interface TMDBSearchResponse {
  results: TMDBSearchResult[];
  total: number;
}
