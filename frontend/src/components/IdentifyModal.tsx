import { useEffect, useState } from 'react';
import type { TMDBSearchResult, TMDBSearchSeriesResult } from '../types';
import { api } from '../api';
import { Icon } from './Icon';
import { Modal } from './Modal';
import { useApp } from '../state/AppContext';

interface IdentifyModalProps {
  open: boolean;
  onClose: () => void;
  mediaId: number;
  currentTitle: string;
  onIdentified: () => void;
  mode?: 'movie' | 'series';
  seriesKey?: string;
}

// Helper functions for both modes
function getPosterUrl(item: TMDBSearchResult | TMDBSearchSeriesResult, mode: 'movie' | 'series'): string {
  if (mode === 'series') {
    const seriesItem = item as TMDBSearchSeriesResult;
    return seriesItem.poster_path || '';
  }
  const movieItem = item as TMDBSearchResult;
  return movieItem.poster_path || '';
}

function getTitle(item: TMDBSearchResult | TMDBSearchSeriesResult, mode: 'movie' | 'series'): string {
  if (mode === 'series') {
    return (item as TMDBSearchSeriesResult).name || '';
  }
  return (item as TMDBSearchResult).title || '';
}

function getDate(item: TMDBSearchResult | TMDBSearchSeriesResult, mode: 'movie' | 'series'): string {
  if (mode === 'series') {
    return (item as TMDBSearchSeriesResult).first_air_date || '';
  }
  return (item as TMDBSearchResult).release_date || '';
}

function getOverview(item: TMDBSearchResult | TMDBSearchSeriesResult, mode: 'movie' | 'series'): string {
  if (mode === 'series') {
    return (item as TMDBSearchSeriesResult).overview || '';
  }
  return (item as TMDBSearchResult).overview || '';
}

function getVoteAverage(item: TMDBSearchResult | TMDBSearchSeriesResult, mode: 'movie' | 'series'): number {
  if (mode === 'series') {
    return (item as TMDBSearchSeriesResult).vote_average || 0;
  }
  return (item as TMDBSearchResult).vote_average || 0;
}

export function IdentifyModal({
  open,
  onClose,
  mediaId,
  currentTitle,
  onIdentified,
  mode = 'movie',
  seriesKey,
}: IdentifyModalProps) {
  const { pushToast } = useApp();
  const [query, setQuery] = useState(currentTitle);
  const [year, setYear] = useState('');
  const [results, setResults] = useState<(TMDBSearchResult | TMDBSearchSeriesResult)[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [identifying, setIdentifying] = useState(false);

  // Actualizar query cuando cambie el título actual
  useEffect(() => {
    if (open) {
      setQuery(currentTitle);
      setYear('');
      setResults([]);
      setError(null);
    }
  }, [open, currentTitle]);

  const handleSearch = async () => {
    if (!query.trim()) return;

    setLoading(true);
    setError(null);
    setResults([]);

    try {
      if (mode === 'series') {
        const { results: seriesResults, total } = await api.tmdb.searchSeries(query, year || undefined);
        setResults(seriesResults);
        if (total === 0) {
          setError('No se encontraron resultados en TMDB');
        }
      } else {
        const { results: movieResults, total } = await api.tmdb.search(query, year || undefined);
        setResults(movieResults);
        if (total === 0) {
          setError('No se encontraron resultados en TMDB');
        }
      }
    } catch (err: unknown) {
      setError('Error al buscar en TMDB: ' + (err instanceof Error ? err.message : 'Error desconocido'));
    } finally {
      setLoading(false);
    }
  };

  const handleIdentify = async (tmdbId: number) => {
    setIdentifying(true);
    try {
      if (mode === 'series') {
        if (!seriesKey) {
          throw new Error('Falta series_key');
        }
        await api.series.identify(seriesKey, tmdbId);
        pushToast('success', 'Metadatos actualizados', 'La serie ha sido identificada con éxito');
      } else {
        await api.media.identify(mediaId, tmdbId);
        pushToast('success', 'Metadatos actualizados', 'La película ha sido identificada con éxito');
      }
      onIdentified();
      onClose();
    } catch (err: unknown) {
      pushToast('error', 'Error al identificar', err instanceof Error ? err.message : 'Error desconocido');
    } finally {
      setIdentifying(false);
    }
  };

  return (
    <Modal open={open} onClose={onClose} size="lg" ariaLabel={mode === 'series' ? "Identificar serie" : "Identificar película"}>
      <div className="identify-modal">
        <h2 className="modal-title">{mode === 'series' ? 'Identificar serie' : 'Identificar película'}</h2>
        <p className="modal-subtitle">
          Busca la {mode === 'series' ? 'serie' : 'película'} en TMDB para actualizar sus metadatos.
        </p>

        <div className="identify-search-form">
          <div className="field">
            <label className="field-label" htmlFor="identify-query">
              {mode === 'series' ? 'Título de la serie' : 'Título de la película'}
            </label>
            <input
              id="identify-query"
              type="text"
              className="input"
              placeholder="Buscar en TMDB..."
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              disabled={loading || identifying}
              onKeyDown={(e) => e.key === 'Enter' && handleSearch()}
            />
          </div>

          <div className="field-row">
            <div className="field">
              <label className="field-label" htmlFor="identify-year">
                Año (opcional)
              </label>
              <input
                id="identify-year"
                type="number"
                className="input"
                placeholder="2024"
                value={year}
                onChange={(e) => setYear(e.target.value)}
                disabled={loading || identifying}
                min={1888}
                max={new Date().getFullYear() + 1}
              />
            </div>
            <div className="field-group">
              <button
                type="button"
                className="btn btn-primary"
                onClick={handleSearch}
                disabled={loading || identifying || !query.trim()}
              >
                {loading ? <span className="spinner spinner-sm" aria-hidden="true" /> : <Icon name="search" size={17} />}
                {loading ? 'Buscando…' : 'Buscar'}
              </button>
            </div>
          </div>
        </div>

        {loading && (
          <div className="identify-loading" aria-label="Cargando resultados">
            <span className="spinner spinner-sm" aria-hidden="true" />
            <span>Buscando en TMDB…</span>
          </div>
        )}

        {error && (
          <div className="inline-alert inline-alert-error">
            <Icon name="alert" size={18} />
            <p>{error}</p>
          </div>
        )}

        {!loading && results.length > 0 && (
          <div className="identify-results">
            {results.map((item) => {
              const resultId = mode === 'series' ? (item as TMDBSearchSeriesResult).id : (item as TMDBSearchResult).id;
              return (
                <IdentifyResult
                  key={resultId}
                  item={item}
                  onSelect={() => handleIdentify(resultId)}
                  disabled={identifying}
                  posterUrl={getPosterUrl(item, mode)}
                  mode={mode}
                />
              );
            })}
          </div>
        )}

        {!loading && results.length === 0 && !error && query.trim() && (
          <div className="empty-state empty-state-compact">
            <span className="empty-icon">
              <Icon name="search" size={28} />
            </span>
            <p className="muted">No se encontraron resultados para «{query}»</p>
          </div>
        )}
      </div>
    </Modal>
  );
}

interface IdentifyResultProps {
  item: TMDBSearchResult | TMDBSearchSeriesResult;
  onSelect: () => void;
  disabled: boolean;
  posterUrl: string;
  mode: 'movie' | 'series';
}

function IdentifyResult({ item, onSelect, disabled, posterUrl, mode }: IdentifyResultProps) {
  const [imageError, setImageError] = useState(false);

  return (
    <button
      type="button"
      className="identify-result"
      onClick={onSelect}
      disabled={disabled}
    >
      <div className="identify-poster">
        {posterUrl && !imageError ? (
          <img
            src={posterUrl}
            alt={mode === 'series' ? (item as TMDBSearchSeriesResult).name : (item as TMDBSearchResult).title}
            onError={() => setImageError(true)}
          />
        ) : (
          <div className="identify-poster-placeholder">
            <Icon name="film" size={32} />
          </div>
        )}
      </div>

      <div className="identify-info">
        <h3 className="identify-title">{getTitle(item, mode)}</h3>
        {getDate(item, mode) && (
          <p className="identify-year muted">{getDate(item, mode).split('-')[0]}</p>
        )}
        <p className="identify-overview">
          {getOverview(item, mode)
            ? getOverview(item, mode).length > 100
              ? getOverview(item, mode).substring(0, 100) + '…'
              : getOverview(item, mode)
            : 'Sin descripción disponible'}
        </p>
        {getVoteAverage(item, mode) > 0 && (
          <div className="identify-rating">
            <Icon name="star" size={14} />
            <span className="muted">{getVoteAverage(item, mode).toFixed(1)}</span>
          </div>
        )}
      </div>
    </button>
  );
}