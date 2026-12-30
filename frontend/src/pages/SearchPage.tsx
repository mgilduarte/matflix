import { useEffect, useRef, useState } from 'react';
import { Link, useSearchParams } from 'react-router-dom';
import { api } from '../api';
import { EmptyState } from '../components/EmptyState';
import { Icon } from '../components/Icon';
import { MediaCard } from '../components/MediaCard';
import { SeriesCard } from '../components/SeriesCard';
import { useDebouncedValue, useDocumentTitle } from '../hooks';
import { useApp } from '../state/AppContext';
import type { SearchResponse } from '../types';
import { errorMessage, libraryTypeIcon, pluralize } from '../utils';

export function SearchPage() {
  const [params, setParams] = useSearchParams();
  const urlQ = params.get('q') ?? '';
  const { openMedia, libraries } = useApp();
  const [input, setInput] = useState(urlQ);
  const debounced = useDebouncedValue(input.trim(), 250);

  const [result, setResult] = useState<SearchResponse | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [reloadTick, setReloadTick] = useState(0);
  const seqRef = useRef(0);
  const lastPushedRef = useRef('');

  useDocumentTitle(urlQ ? `Buscar: ${urlQ}` : 'Buscar');

  // La URL es la fuente de verdad. Solo sobrescribimos el input cuando la URL
  // cambia desde fuera (barra superior, atrás/adelante), no por lo que escribimos.
  useEffect(() => {
    if (urlQ === lastPushedRef.current) return;
    lastPushedRef.current = urlQ;
    setInput(urlQ);
  }, [urlQ]);

  useEffect(() => {
    if (debounced === urlQ) return;
    lastPushedRef.current = debounced;
    if (debounced) setParams({ q: debounced }, { replace: true });
    else setParams({}, { replace: true });
  }, [debounced, urlQ, setParams]);

  useEffect(() => {
    const seq = ++seqRef.current;
    if (!urlQ) {
      setResult(null);
      setLoading(false);
      setError(null);
      return;
    }
    setLoading(true);
    setError(null);
    api
      .search(urlQ, 60)
      .then((res) => {
        if (seq !== seqRef.current) return;
        setResult(res);
        setLoading(false);
      })
      .catch((err: unknown) => {
        if (seq !== seqRef.current) return;
        setError(errorMessage(err, 'No se pudo completar la búsqueda'));
        setLoading(false);
      });
  }, [urlQ, reloadTick]);

  const clear = () => {
    lastPushedRef.current = '';
    setInput('');
    setParams({}, { replace: true });
  };

  const current = result && result.query === urlQ && !error ? result : null;
  const ready = current !== null;
  const totalResults = current ? current.media.length + current.series.length : 0;

  return (
    <div className="search-page">
      <header className="page-head">
        <div>
          <p className="eyebrow">
            <Icon name="search" size={15} />
            Búsqueda
          </p>
          <h1>Buscar en tu biblioteca</h1>
        </div>
      </header>

      <div className="search-hero-field">
        <Icon name="search" size={20} className="search-icon" />
        <label className="sr-only" htmlFor="search-page-input">
          Buscar películas, series o episodios
        </label>
        <input
          id="search-page-input"
          type="search"
          placeholder="Título de película, serie o episodio…"
          value={input}
          onChange={(event) => setInput(event.target.value)}
          autoComplete="off"
          spellCheck={false}
          autoFocus
        />
        {input ? (
          <button type="button" className="icon-btn search-clear" onClick={clear} aria-label="Limpiar búsqueda">
            <Icon name="x" size={18} />
          </button>
        ) : null}
      </div>

      {!urlQ ? (
        <div className="search-idle">
          <EmptyState
            icon="compass"
            title="¿Qué quieres ver hoy?"
            description={
              <p>
                Busca por el título de una película, una serie o un episodio. Los resultados aparecen mientras escribes y
                puedes abrir cualquier título para ver su ficha.
              </p>
            }
            compact
          />
          {libraries.length > 0 ? (
            <div className="search-shortcuts">
              <p className="search-shortcuts-title">O explora directamente tus bibliotecas</p>
              <div className="search-shortcuts-list">
                {libraries.map((lib) => (
                  <Link key={lib.id} to={`/library/${lib.id}`} className="chip-btn chip-link">
                    <Icon name={libraryTypeIcon(lib.type)} size={15} />
                    {lib.name}
                    <span className="chip-note">{lib.type === 'series' ? lib.series_count : lib.item_count}</span>
                  </Link>
                ))}
              </div>
            </div>
          ) : null}
        </div>
      ) : loading && !ready ? (
        <>
          <p className="search-status" aria-live="polite">
            Buscando «{urlQ}»…
          </p>
          <div className="card-grid" aria-busy="true">
            {Array.from({ length: 8 }).map((_, i) => (
              <div key={i} className="media-card-skeleton">
                <div className="skeleton media-card-skeleton-poster" />
                <div className="skeleton skeleton-line" />
                <div className="skeleton skeleton-line skeleton-line-sm" />
              </div>
            ))}
          </div>
        </>
      ) : error ? (
        <EmptyState
          icon="alert"
          title="No se pudo completar la búsqueda"
          description={error}
          actions={
            <button type="button" className="btn btn-primary" onClick={() => setReloadTick((t) => t + 1)}>
              <Icon name="refresh" size={17} />
              Reintentar
            </button>
          }
        />
      ) : current && totalResults === 0 ? (
        <EmptyState
          icon="search"
          title={`Sin resultados para «${urlQ}»`}
          description="Prueba con otro título, revisa la ortografía o busca solo una parte del nombre."
          actions={
            <button type="button" className="btn btn-secondary" onClick={clear}>
              <Icon name="x" size={16} />
              Limpiar búsqueda
            </button>
          }
        />
      ) : current ? (
        <div className="search-results" aria-live="polite">
          <p className="search-status">
            {pluralize(totalResults, 'resultado', 'resultados')} para «{urlQ}»
          </p>

          {current.series.length > 0 ? (
            <section className="search-section" aria-label="Series">
              <div className="section-head">
                <h2 className="section-title">
                  Series <span className="section-count">{current.series.length}</span>
                </h2>
              </div>
              <div className="card-grid">
                {current.series.map((series) => (
                  <SeriesCard key={series.key} series={series} />
                ))}
              </div>
            </section>
          ) : null}

          {current.media.length > 0 ? (
            <section className="search-section" aria-label="Películas y episodios">
              <div className="section-head">
                <h2 className="section-title">
                  Películas y episodios <span className="section-count">{current.media.length}</span>
                </h2>
              </div>
              <div className="card-grid">
                {current.media.map((media) => (
                  <MediaCard key={media.id} media={media} onOpen={openMedia} />
                ))}
              </div>
            </section>
          ) : null}
        </div>
      ) : null}
    </div>
  );
}
