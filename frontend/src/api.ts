import type {
  Collection,
  FSBrowse,
  FSRoot,
  HomeResponse,
  Job,
  Library,
  LibraryItemsResponse,
  LibraryType,
  Media,
  Preferences,
  Profile,
  Progress,
  SearchResponse,
  SeriesDetail,
  SystemInfo,
  TMDBSearchResult,
  TMDBSearchSeriesResult,
} from './types';

export class ApiError extends Error {
  status: number;
  constructor(status: number, message: string) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
  }
}

interface RequestOptions {
  method?: string;
  body?: unknown;
  keepalive?: boolean;
  signal?: AbortSignal;
}

async function request<T>(path: string, options: RequestOptions = {}): Promise<T> {
  const headers: Record<string, string> = { Accept: 'application/json' };
  let body: string | undefined;
  if (options.body !== undefined) {
    headers['Content-Type'] = 'application/json';
    body = JSON.stringify(options.body);
  }
  let resp: Response;
  try {
    resp = await fetch(path, {
      method: options.method ?? 'GET',
      headers,
      body,
      keepalive: options.keepalive,
      signal: options.signal,
    });
  } catch (err) {
    if (err instanceof DOMException && err.name === 'AbortError') throw err;
    throw new ApiError(0, 'No se pudo conectar con el servidor de Matflix');
  }
  if (!resp.ok) {
    let message = `Error ${resp.status}`;
    try {
      const data: unknown = await resp.json();
      if (data && typeof data === 'object' && 'error' in data && typeof (data as { error: unknown }).error === 'string') {
        message = (data as { error: string }).error;
      }
    } catch {
      // respuesta sin JSON (p. ej. proxy caído)
    }
    throw new ApiError(resp.status, message);
  }
  if (resp.status === 204) return undefined as T;
  return (await resp.json()) as T;
}

function qs(params: Record<string, string | number | undefined | null>): string {
  const sp = new URLSearchParams();
  for (const [k, v] of Object.entries(params)) {
    if (v !== undefined && v !== null && v !== '') sp.set(k, String(v));
  }
  const s = sp.toString();
  return s ? `?${s}` : '';
}

export interface LibraryPayload {
  name: string;
  type: LibraryType;
  path: string;
}

export interface ProfilePayload {
  name?: string;
  avatar_color?: string;
  preferences?: Preferences;
}

export interface JobResponse {
  job: Job;
}

export const api = {
  health: () => request<{ status: string; version: string; uptime_sec: number; direct_play: boolean; transcoding: boolean }>('/api/health'),
  systemInfo: () => request<SystemInfo>('/api/system/info'),

  fs: {
    roots: () => request<{ roots: FSRoot[] }>('/api/fs/roots'),
    browse: (path?: string) => request<FSBrowse>(`/api/fs/browse${qs({ path })}`),
  },

  libraries: {
    list: () => request<{ libraries: Library[] }>('/api/libraries'),
    get: (id: number) => request<{ library: Library }>(`/api/libraries/${id}`),
    create: (payload: LibraryPayload) =>
      request<{ library: Library; job?: Job }>('/api/libraries', { method: 'POST', body: payload }),
    update: (id: number, patch: Partial<LibraryPayload>) =>
      request<{ library: Library; job?: Job }>(`/api/libraries/${id}`, { method: 'PATCH', body: patch }),
    remove: (id: number) => request<void>(`/api/libraries/${id}`, { method: 'DELETE' }),
    scan: (id: number) => request<{ job: Job }>(`/api/libraries/${id}/scan`, { method: 'POST' }),
    scanAll: () => request<{ jobs: Job[] }>('/api/libraries/scan-all', { method: 'POST' }),
    items: (id: number, params: { q?: string; sort?: string; limit?: number; offset?: number } = {}) =>
      request<LibraryItemsResponse>(`/api/libraries/${id}/items${qs(params)}`),
  },

  jobs: {
    list: (limit = 20) => request<{ jobs: Job[] }>(`/api/jobs${qs({ limit })}`),
    get: (id: string) => request<JobResponse>(`/api/jobs/${encodeURIComponent(id)}`),
  },

  home: (profileId: number) => request<HomeResponse>(`/api/home${qs({ profile_id: profileId })}`),
  search: (q: string, limit = 40) => request<SearchResponse>(`/api/search${qs({ q, limit })}`),

  media: {
    get: (id: number, profileId?: number) => request<{ media: Media }>(`/api/media/${id}${qs({ profile_id: profileId })}`),
    identify: (id: number, tmdbId: number) => request<{ media: Media }>(`/api/media/${id}/identify`, { method: 'PUT', body: { tmdb_id: tmdbId } }),
  },

  tmdb: {
    search: (query: string, year?: string) => request<{ results: TMDBSearchResult[]; total: number }>(`/api/tmdb/search${qs({ q: query, year })}`),
    searchSeries: (query: string, year?: string) => request<{ results: TMDBSearchSeriesResult[]; total: number }>(`/api/tmdb/search/tv${qs({ q: query, year })}`),
  },

  series: {
    get: (key: string, profileId?: number) =>
      request<{ series: SeriesDetail }>(`/api/series/${encodeURIComponent(key)}${qs({ profile_id: profileId })}`),
    identify: (key: string, tmdbId: number) => request<{ series: SeriesDetail }>(`/api/series/${key}/identify`, { method: 'POST', body: { tmdb_id: tmdbId } }),
  },

  profiles: {
    list: () => request<{ profiles: Profile[] }>('/api/profiles'),
    create: (payload: ProfilePayload) => request<{ profile: Profile }>('/api/profiles', { method: 'POST', body: payload }),
    update: (id: number, patch: ProfilePayload) =>
      request<{ profile: Profile }>(`/api/profiles/${id}`, { method: 'PATCH', body: patch }),
    remove: (id: number) => request<void>(`/api/profiles/${id}`, { method: 'DELETE' }),
  },

  progress: {
    get: (profileId: number, mediaId: number) =>
      request<{ progress: Progress | null }>(`/api/progress${qs({ profile_id: profileId, media_id: mediaId })}`),
    put: (payload: { profile_id: number; media_id: number; position_sec: number; duration_sec: number; played: boolean }, keepalive = false) =>
      request<{ progress: Progress }>('/api/progress', { method: 'PUT', body: payload, keepalive }),
    remove: (profileId: number, mediaId: number) =>
      request<void>(`/api/progress${qs({ profile_id: profileId, media_id: mediaId })}`, { method: 'DELETE' }),
  },

  collections: {
    list: (mediaId?: number) => request<{ collections: Collection[] }>(`/api/collections${qs({ media_id: mediaId })}`),
    get: (id: number) => request<{ collection: Collection }>(`/api/collections/${id}`),
    create: (payload: { name: string; description: string }) =>
      request<{ collection: Collection }>('/api/collections', { method: 'POST', body: payload }),
    update: (id: number, patch: { name?: string; description?: string }) =>
      request<{ collection: Collection }>(`/api/collections/${id}`, { method: 'PATCH', body: patch }),
    remove: (id: number) => request<void>(`/api/collections/${id}`, { method: 'DELETE' }),
    addItem: (id: number, mediaId: number) =>
      request<void>(`/api/collections/${id}/items`, { method: 'POST', body: { media_id: mediaId } }),
    removeItem: (id: number, mediaId: number) =>
      request<void>(`/api/collections/${id}/items/${mediaId}`, { method: 'DELETE' }),
  },
};

/** Espera a que un trabajo de escaneo termine, informando de cada cambio. */
export async function waitForJob(
  jobId: string,
  options: { intervalMs?: number; signal?: AbortSignal; onTick?: (job: Job) => void } = {},
): Promise<Job> {
  const interval = options.intervalMs ?? 700;
  for (;;) {
    if (options.signal?.aborted) throw new DOMException('Cancelado', 'AbortError');
    const { job } = await api.jobs.get(jobId);
    options.onTick?.(job);
    if (job.status !== 'running' && job.status !== 'queued') return job;
    await new Promise<void>((resolve, reject) => {
      const timer = window.setTimeout(resolve, interval);
      if (options.signal) {
        const onAbort = () => {
          window.clearTimeout(timer);
          reject(new DOMException('Cancelado', 'AbortError'));
        };
        options.signal.addEventListener('abort', onAbort, { once: true });
      }
    });
  }
}

/** Comprueba con HEAD si el archivo sigue disponible para Direct Play. */
export async function probeStream(url: string): Promise<{ ok: boolean; status: number; contentType: string }> {
  try {
    const resp = await fetch(url, { method: 'HEAD', cache: 'no-store' });
    return { ok: resp.ok, status: resp.status, contentType: resp.headers.get('Content-Type') ?? '' };
  } catch {
    return { ok: false, status: 0, contentType: '' };
  }
}
