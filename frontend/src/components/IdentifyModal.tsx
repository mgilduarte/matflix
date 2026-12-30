import { useEffect, useState } from 'react';
import type { TMDBSearchResult } from '../types';
import { api } from '../api';
import { Icon } from './Icon';
import { Modal } from './Modal';
import { useApp } from '../state/AppContext';

interface IdentifyModalProps {
  open: boolean;
  onClose: () => void;
  mediaId: number;
  currentTitle: string;
  currentPosterUrl: string;
  onIdentified: () => void;
}

export function IdentifyModal({
  open,
  onClose,
  mediaId,
  currentTitle,
  currentPosterUrl,
  onIdentified,
}: IdentifyModalProps) {
  const { pushToast } = useApp();
  const [query, setQuery] = useState(currentTitle);
  const [year, setYear] = useState('');
  const [results, setResults] = useState<TMDBSearchResult[]>([]);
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
      const { results, total } = await api.tmdb.search(query, year || undefined);
      setResults(results);
      if (total === 0) {
        setError('No se encontraron resultados en TMDB');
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
      await api.media.identify(mediaId, tmdbId);
      pushToast('success', 'Metadatos actualizados', 'La película ha sido identificada con éxito');
      onIdentified();
      onClose();
    } catch (err: unknown) {
      pushToast('error', 'Error al identificar', err instanceof Error ? err.message : 'Error desconocido');
    } finally {
      setIdentifying(false);
    }
  };

  const handleKeyDown = (e: React.KeyboardEvent) => {
    if (e.key === 'Escape') {
      onClose();
    }
  };

  return (
    <Modal open={open} onClose={onClose} size="lg" ariaLabel="Identificar película" onKeyDown={handleKeyDown}>
      <div className="identify-modal">
        <h2 className="modal-title">Identificar película</h2>
        <p className="modal-subtitle">Busca la película en TMDB para actualizar sus metadatos.</p>

        <div className="identify-search-form">
          <div className="field">
            <label className="field-label" htmlFor="identify-query">
              Título de la película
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
            {results.map((item) => (
              <IdentifyResult
                key={item.id}
                item={item}
                onSelect={() => handleIdentify(item.id)}
                disabled={identifying}
                posterUrl={item.poster_path}
              />
            ))}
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
  item: TMDBSearchResult;
  onSelect: () => void;
  disabled: boolean;
  posterUrl: string;
}

function IdentifyResult({ item, onSelect, disabled, posterUrl }: IdentifyResultProps) {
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
            alt={item.title}
            onError={() => setImageError(true)}
          />
        ) : (
          <div className="identify-poster-placeholder">
            <Icon name="film" size={32} />
          </div>
        )}
      </div>

      <div className="identify-info">
        <h3 className="identify-title">{item.title}</h3>
        {item.release_date && (
          <p className="identify-year muted">{item.release_date.split('-')[0]}</p>
        )}
        <p className="identify-overview">
          {item.overview
            ? item.overview.length > 100
              ? item.overview.substring(0, 100) + '…'
              : item.overview
            : 'Sin descripción disponible'}
        </p>
        {item.vote_average && parseFloat(item.vote_average) > 0 && (
          <div className="identify-rating">
            <Icon name="star" size={14} />
            <span className="muted">{parseFloat(item.vote_average).toFixed(1)}</span>
          </div>
        )}
      </div>
    </button>
  );
}