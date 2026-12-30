import { useEffect, useRef, useState } from 'react';
import { Link, useParams } from 'react-router-dom';
import { api, waitForJob } from '../api';
import { EmptyState } from '../components/EmptyState';
import { Icon } from '../components/Icon';
import { MediaCard } from '../components/MediaCard';
import { SeriesCard } from '../components/SeriesCard';
import { useDebouncedValue, useDocumentTitle } from '../hooks';
import { useApp } from '../state/AppContext';
import type { Library, Media, SeriesCard as SeriesCardType } from '../types';
import {
  countLabel,
  errorMessage,
  formatRelative,
  isRunningStatus,
  libraryTypeIcon,
  libraryTypeLabel,
  pluralize,
} from '../utils';

const PAGE_SIZE = 60;

type LibraryItem = Media | SeriesCardType;

function isSeriesItem(item: LibraryItem): item is SeriesCardType {
  return 'key' in item;
}

function itemKey(item: LibraryItem): string {
  return isSeriesItem(item) ? `s:${item.key}` : `m:${item.id}`;
}

export function LibraryPage() {
  const { id } = useParams();
  const libId = Number(id);
  const validId = Number.isInteger(libId) && libId > 0;
  const { refreshKey, refresh, openMedia, pushToast } = useApp();

  const [lib, setLib] = useState<Library | null>(null);
  const [items, setItems] = useState<LibraryItem[]>([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(true);
  const [loadingMore, setLoadingMore] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [reloadTick, setReloadTick] = useState(0);
  const [qInput, setQInput] = useState('');
  const debouncedQ = useDebouncedValue(qInput.trim(), 300);
  const [sort, setSort] = useState<'recent' | 'title' | 'year'>('recent');
  const [scanning, setScanning] = useState(false);
  const seqRef = useRef(0);

  useDocumentTitle(lib?.name ?? 'Biblioteca');

  useEffect(() => {
    if (!validId) {
      setError('Biblioteca no encontrada');
      setLoading(false);
      return;
    }
    const seq = ++seqRef.current;
    setLoading(true);
    setError(null);
    api.libraries
      .items(libId, { q: debouncedQ, sort, limit: PAGE_SIZE, offset: 0 })
      .then((res) => {
        if (seq !== seqRef.current) return;
        setLib(res.library);
        setItems(res.items);
        setTotal(res.total);
        setLoading(false);
      })
      .catch((err: unknown) => {
        if (seq !== seqRef.current) return;
        setError(errorMessage(err, 'No se pudo cargar la biblioteca'));
        setLoading(false);
      });
  }, [validId, libId, debouncedQ, sort, refreshKey, reloadTick]);

  const scan = async () => {
    if (!validId || scanning) return;
    setScanning(true);
    try {
      const { job } = await api.libraries.scan(libId);
      const done = await waitForJob(job.id);
      if (done.status === 'success') {
        pushToast(
          'success',
          `«${done.library_name}» actualizada`,
          `${done.stats.added} añadidos · ${done.stats.updated} actualizados · ${done.stats.removed} eliminados`,
        );
      } else {
        pushToast('error', `Error al escanear «${done.library_name}»`, done.error ?? 'Escaneo fallido');
      }
      refresh();
    } catch (err) {
      pushToast('error', 'No se pudo escanear la biblioteca', errorMessage(err));
    } finally {
      setScanning(false);
    }
  };

  const loadMore = async () => {
    if (!validId || loadingMore) return;
    setLoadingMore(true);
    const seq = seqRef.current;
    try {
      const res = await api.libraries.items(libId, { q: debouncedQ, sort, limit: PAGE_SIZE, offset: items.length });
      if (seq !== seqRef.current) return;
      setItems((prev) => {
        const seen = new Set(prev.map(itemKey));
        return [...prev, ...res.items.filter((it) => !seen.has(itemKey(it)))];
      });
      setTotal(res.total);
    } catch (err) {
      pushToast('error', 'No se pudieron cargar más resultados', errorMessage(err));
    } finally {
      setLoadingMore(false);
    }
  };

  if (!validId) {
    return (
      <EmptyState
        icon="alert"
        title="Biblioteca no encontrada"
        actions={
          <Link to="/" className="btn btn-primary">
            <Icon name="home" size={17} />
            Volver al inicio
          </Link>
        }
      />
    );
  }

  if (error) {
    return (
      <EmptyState
        icon="alert"
        title="No se pudo cargar la biblioteca"
        description={error}
        actions={
          <>
            <button type="button" className="btn btn-primary" onClick={() => setReloadTick((t) => t + 1)}>
              <Icon name="refresh" size={17} />
              Reintentar
            </button>
            <Link to="/" className="btn btn-ghost">
              Volver al inicio
            </Link>
          </>
        }
      />
    );
  }

  const isSeriesLibrary = (lib?.type ?? 'movies') === 'series';
  const isScanning = scanning || (lib ? isRunningStatus(lib.last_scan_status) : false);
  const countText = lib
    ? isSeriesLibrary
      ? `${countLabel(lib.series_count, 'serie', 'series')} · ${countLabel(lib.item_count, 'episodio', 'episodios')}`
      : countLabel(lib.item_count, 'título', 'títulos')
    : '';
  const resultText = debouncedQ
    ? `${pluralize(total, 'resultado', 'resultados')} para «${debouncedQ}»`
    : isSeriesLibrary
      ? pluralize(total, 'serie', 'series')
      : pluralize(total, 'título', 'títulos');

  return (
    <div className="library-page">
      {lib ? (
        <header className="library-header">
          <span className={`library-header-icon library-header-icon-${lib.type}`}>
            <Icon name={libraryTypeIcon(lib.type)} size={30} />
          </span>
          <div className="library-header-text">
            <p className="eyebrow">Biblioteca · {libraryTypeLabel(lib.type)}</p>
            <h1>{lib.name}</h1>
            <p className="library-header-meta">
              <span>{countText}</span>
              <span className="dot" aria-hidden="true">
                ·
              </span>
              <span>
                {lib.last_scan_at ? `Actualizada ${formatRelative(lib.last_scan_at)}` : 'Pendiente de escanear'}
              </span>
            </p>
            <p className="library-header-path" title={lib.path}>
              <Icon name="hardDrive" size={14} />
              <code>{lib.path}</code>
            </p>
          </div>
          <div className="library-header-actions">
            <button type="button" className="btn btn-secondary" onClick={() => void scan()} disabled={isScanning}>
              {isScanning ? <span className="spinner spinner-sm" aria-hidden="true" /> : <Icon name="scan" size={17} />}
              {isScanning ? 'Escaneando…' : 'Escanear'}
            </button>
            <Link to={`/admin/libraries?edit=${lib.id}`} className="btn btn-ghost">
              <Icon name="pencil" size={16} />
              Editar
            </Link>
          </div>
        </header>
      ) : (
        <div className="library-header library-header-skeleton">
          <div className="skeleton library-header-icon" />
          <div className="library-header-text">
            <div className="skeleton skeleton-line skeleton-line-sm" />
            <div className="skeleton skeleton-line skeleton-line-lg" />
            <div className="skeleton skeleton-line" />
          </div>
        </div>
      )}

      {lib?.last_scan_status === 'error' && lib.last_scan_error ? (
        <div className="inline-alert inline-alert-error" role="alert">
          <Icon name="alert" size={18} />
          <div className="inline-alert-body">
            <p>El último escaneo falló: {lib.last_scan_error}</p>
          </div>
        </div>
      ) : null}

      <div className="toolbar">
        <div className="search-field">
          <Icon name="search" size={17} className="search-icon" />
          <label className="sr-only" htmlFor="library-search">
            Buscar en {lib?.name ?? 'la biblioteca'}
          </label>
          <input
            id="library-search"
            type="search"
            placeholder="Buscar en esta biblioteca…"
            value={qInput}
            onChange={(event) => setQInput(event.target.value)}
            autoComplete="off"
            spellCheck={false}
          />
          {qInput ? (
            <button type="button" className="icon-btn search-clear" onClick={() => setQInput('')} aria-label="Limpiar búsqueda">
              <Icon name="x" size={16} />
            </button>
          ) : null}
        </div>
        <div className="toolbar-right">
          <span className="toolbar-count">{resultText}</span>
          <label className="select-wrap">
            <span className="sr-only">Ordenar por</span>
            <select value={sort} onChange={(event) => setSort(event.target.value as 'recent' | 'title' | 'year')}>
              <option value="recent">Recientes</option>
              <option value="title">Título (A–Z)</option>
              <option value="year">Año</option>
            </select>
            <Icon name="chevronDown" size={15} className="select-chevron" />
          </label>
        </div>
      </div>

      {loading ? (
        <div className="card-grid library-grid" aria-busy="true" aria-label="Cargando contenido">
          {Array.from({ length: 12 }).map((_, i) => (
            <div key={i} className="media-card-skeleton">
              <div className="skeleton media-card-skeleton-poster" />
              <div className="skeleton skeleton-line" />
              <div className="skeleton skeleton-line skeleton-line-sm" />
            </div>
          ))}
        </div>
      ) : items.length === 0 ? (
        debouncedQ ? (
          <EmptyState
            icon="search"
            title={`Sin resultados para «${debouncedQ}»`}
            description="Prueba con otro título, revisa la ortografía o busca por año."
            actions={
              <button type="button" className="btn btn-secondary" onClick={() => setQInput('')}>
                <Icon name="x" size={16} />
                Limpiar búsqueda
              </button>
            }
          />
        ) : (
          <EmptyState
            icon={libraryTypeIcon(lib?.type ?? 'other')}
            title="Esta biblioteca está vacía"
            description={
              <p>
                Matflix no ha encontrado vídeos compatibles en <code>{lib?.path}</code>. Comprueba que la carpeta contiene
                archivos como <code>.mkv</code>, <code>.mp4</code> o <code>.avi</code> y vuelve a escanear. Los archivos
                <code> sample</code> y las carpetas ocultas se ignoran.
              </p>
            }
            actions={
              <>
                <button type="button" className="btn btn-primary" onClick={() => void scan()} disabled={isScanning}>
                  {isScanning ? <span className="spinner spinner-sm" aria-hidden="true" /> : <Icon name="scan" size={17} />}
                  {isScanning ? 'Escaneando…' : 'Escanear ahora'}
                </button>
                <Link to={`/admin/libraries?edit=${libId}`} className="btn btn-secondary">
                  <Icon name="pencil" size={16} />
                  Editar biblioteca
                </Link>
              </>
            }
          />
        )
      ) : (
        <>
          <div className="card-grid library-grid">
            {items.map((item) =>
              isSeriesItem(item) ? (
                <SeriesCard key={itemKey(item)} series={item} />
              ) : (
                <MediaCard key={itemKey(item)} media={item} onOpen={openMedia} />
              ),
            )}
          </div>
          {items.length < total ? (
            <div className="load-more">
              <button type="button" className="btn btn-secondary" onClick={() => void loadMore()} disabled={loadingMore}>
                {loadingMore ? <span className="spinner spinner-sm" aria-hidden="true" /> : <Icon name="chevronDown" size={17} />}
                {loadingMore ? 'Cargando…' : `Cargar más (${items.length} de ${total})`}
              </button>
            </div>
          ) : null}
        </>
      )}
    </div>
  );
}
