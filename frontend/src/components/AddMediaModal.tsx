import { useEffect, useMemo, useState } from 'react';
import { api } from '../api';
import { useDebouncedValue } from '../hooks';
import { useApp } from '../state/AppContext';
import type { Collection, Media } from '../types';
import { cn, errorMessage, mediaCardMeta, mediaHeading } from '../utils';
import { Icon } from './Icon';
import { Modal } from './Modal';

interface AddMediaModalProps {
  open: boolean;
  collection: Collection | null;
  onClose: () => void;
  onAdded: (media: Media) => void;
}

export function AddMediaModal({ open, collection, onClose, onAdded }: AddMediaModalProps) {
  const { activeProfile, pushToast } = useApp();
  const profileId = activeProfile?.id ?? 0;
  const [query, setQuery] = useState('');
  const debounced = useDebouncedValue(query.trim(), 250);
  const [results, setResults] = useState<Media[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [reloadTick, setReloadTick] = useState(0);
  const [added, setAdded] = useState<Set<number>>(new Set());
  const [busyId, setBusyId] = useState<number | null>(null);

  const existingIds = useMemo(() => new Set((collection?.items ?? []).map((item) => item.id)), [collection]);

  useEffect(() => {
    if (!open) return;
    setQuery('');
    setError(null);
    setBusyId(null);
    setAdded(new Set((collection?.items ?? []).map((item) => item.id)));
  }, [open, collection?.id]); // eslint-disable-line react-hooks/exhaustive-deps

  useEffect(() => {
    if (!open) return;
    let ignore = false;
    setLoading(true);
    setError(null);
    const run = async () => {
      if (debounced) {
        const res = await api.search(debounced, 40);
        return res.media;
      }
      // Sin texto: sugerimos lo añadido recientemente para empezar con un clic.
      const home = await api.home(profileId);
      const recent = home.sections.find((s) => s.id === 'recently-added');
      return recent ? (recent.items as Media[]) : [];
    };
    run()
      .then((list) => {
        if (ignore) return;
        setResults(list);
        setLoading(false);
      })
      .catch((err: unknown) => {
        if (ignore) return;
        setError(errorMessage(err, 'No se pudieron cargar los títulos'));
        setResults([]);
        setLoading(false);
      });
    return () => {
      ignore = true;
    };
  }, [open, debounced, profileId, reloadTick]);

  const add = async (media: Media) => {
    if (!collection || busyId !== null) return;
    setBusyId(media.id);
    try {
      await api.collections.addItem(collection.id, media.id);
      setAdded((prev) => new Set(prev).add(media.id));
      onAdded(media);
      pushToast('success', 'Añadido a la colección', `${mediaHeading(media)} ya forma parte de «${collection.name}».`);
    } catch (err) {
      pushToast('error', 'No se pudo añadir el título', errorMessage(err));
    } finally {
      setBusyId(null);
    }
  };

  return (
    <Modal
      open={open}
      title={collection ? `Añadir a «${collection.name}»` : 'Añadir medios'}
      subtitle="Busca por título, serie o episodio y pulsa Añadir. Puedes agregar varios seguidos."
      onClose={onClose}
      size="lg"
      footer={
        <button type="button" className="btn btn-primary" onClick={onClose}>
          <Icon name="check" size={17} />
          Listo
        </button>
      }
    >
      <div className="picker">
        <div className="search-field picker-search">
          <Icon name="search" size={17} className="search-icon" />
          <label className="sr-only" htmlFor="picker-search">
            Buscar títulos para añadir
          </label>
          <input
            id="picker-search"
            type="search"
            placeholder="Buscar película, serie o episodio…"
            value={query}
            onChange={(event) => setQuery(event.target.value)}
            autoComplete="off"
            spellCheck={false}
            autoFocus
          />
          {query ? (
            <button type="button" className="icon-btn search-clear" onClick={() => setQuery('')} aria-label="Limpiar búsqueda">
              <Icon name="x" size={16} />
            </button>
          ) : null}
        </div>

        {!debounced && !loading && !error && results.length > 0 ? (
          <p className="picker-hint">
            <Icon name="clock" size={14} />
            Añadidos recientemente. Escribe arriba para buscar en toda la biblioteca.
          </p>
        ) : null}

        {error ? (
          <div className="inline-alert inline-alert-error" role="alert">
            <Icon name="alert" size={18} />
            <div className="inline-alert-body">
              <p>{error}</p>
              <button type="button" className="btn btn-sm btn-secondary" onClick={() => setReloadTick((t) => t + 1)}>
                Reintentar
              </button>
            </div>
          </div>
        ) : null}

        {loading ? (
          <div className="picker-list" aria-busy="true">
            {Array.from({ length: 4 }).map((_, i) => (
              <div key={i} className="picker-row picker-row-skeleton">
                <div className="skeleton picker-poster" />
                <div className="picker-info">
                  <div className="skeleton skeleton-line" />
                  <div className="skeleton skeleton-line skeleton-line-sm" />
                </div>
              </div>
            ))}
          </div>
        ) : results.length === 0 && !error ? (
          <div className="picker-empty">
            <Icon name={debounced ? 'search' : 'film'} size={26} />
            <p>
              {debounced
                ? `Sin resultados para «${debounced}». Prueba con otro título.`
                : 'Aún no hay títulos indexados. Añade bibliotecas y escanéalas primero.'}
            </p>
          </div>
        ) : (
          <ul className="picker-list">
            {results.map((media) => {
              const isAdded = added.has(media.id) || existingIds.has(media.id);
              const busy = busyId === media.id;
              return (
                <li key={media.id} className="picker-row">
                  <img className="picker-poster" src={media.poster_url} alt="" loading="lazy" draggable={false} />
                  <div className="picker-info">
                    <p className="picker-title">{mediaHeading(media)}</p>
                    <p className="picker-meta">{[mediaCardMeta(media), media.library_name].filter(Boolean).join(' · ')}</p>
                  </div>
                  <button
                    type="button"
                    className={cn('btn btn-sm', isAdded ? 'btn-ghost picker-added' : 'btn-primary')}
                    disabled={isAdded || busyId !== null}
                    onClick={() => void add(media)}
                  >
                    {busy ? (
                      <span className="spinner spinner-xs" aria-hidden="true" />
                    ) : (
                      <Icon name={isAdded ? 'check' : 'plus'} size={15} />
                    )}
                    {isAdded ? 'Añadido' : 'Añadir'}
                  </button>
                </li>
              );
            })}
          </ul>
        )}
      </div>
    </Modal>
  );
}
