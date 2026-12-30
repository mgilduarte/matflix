import { useEffect, useMemo, useState } from 'react';
import type { FormEvent } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { api } from '../api';
import { useApp } from '../state/AppContext';
import type { Collection, Media } from '../types';
import {
  cn,
  episodeCode,
  errorMessage,
  formatBytes,
  formatClock,
  formatRuntime,
  mediaHeading,
  mediaKindLabel,
  progressPercent,
  resolutionLabel,
} from '../utils';
import { Icon } from './Icon';
import { Modal } from './Modal';
import { IdentifyModal } from './IdentifyModal';

export function MediaDetailModal() {
  const { mediaModalId, closeMedia, activeProfile, refresh, pushToast } = useApp();
  const navigate = useNavigate();
  const profileId = activeProfile?.id ?? 0;

  const [media, setMedia] = useState<Media | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [reloadTick, setReloadTick] = useState(0);

  const [collections, setCollections] = useState<Collection[]>([]);
  const [colsLoading, setColsLoading] = useState(false);
  const [colsError, setColsError] = useState<string | null>(null);
  const [colsReloadTick, setColsReloadTick] = useState(0);
  const [busyCol, setBusyCol] = useState<number | null>(null);
  const [newName, setNewName] = useState('');
  const [creating, setCreating] = useState(false);
  const [progressBusy, setProgressBusy] = useState(false);
  const [showIdentifyModal, setShowIdentifyModal] = useState(false);

  useEffect(() => {
    if (mediaModalId === null) {
      setMedia(null);
      setError(null);
      setLoading(false);
      return;
    }
    let ignore = false;
    setLoading(true);
    setError(null);
    setMedia(null);
    setNewName('');
    setProgressBusy(false);
    api.media
      .get(mediaModalId, profileId)
      .then(({ media: m }) => {
        if (ignore) return;
        setMedia(m);
        setLoading(false);
      })
      .catch((err: unknown) => {
        if (ignore) return;
        setError(errorMessage(err, 'No se pudo cargar el medio'));
        setLoading(false);
      });
    return () => {
      ignore = true;
    };
  }, [mediaModalId, profileId, reloadTick]);

  useEffect(() => {
    if (mediaModalId === null) {
      setCollections([]);
      setColsError(null);
      return;
    }
    let ignore = false;
    setColsLoading(true);
    setColsError(null);
    api.collections
      .list(mediaModalId)
      .then(({ collections: list }) => {
        if (ignore) return;
        setCollections(list);
        setColsLoading(false);
      })
      .catch((err: unknown) => {
        if (ignore) return;
        setColsError(errorMessage(err, 'No se pudieron cargar las colecciones'));
        setColsLoading(false);
      });
    return () => {
      ignore = true;
    };
  }, [mediaModalId, colsReloadTick]);

  const kindChips = useMemo(() => {
    if (!media) return [];
    const chips: string[] = [];
    if (media.year) chips.push(String(media.year));
    chips.push(mediaKindLabel(media.kind));
    const runtime = formatRuntime(media.duration_sec);
    if (runtime) chips.push(runtime);
    const res = resolutionLabel(media.width, media.height);
    if (res) chips.push(res);
    if (media.video_codec) chips.push(`Vídeo ${media.video_codec.toUpperCase()}`);
    if (media.audio_codec) chips.push(`Audio ${media.audio_codec.toUpperCase()}`);
    if (media.container) chips.push(media.container.toUpperCase());
    const size = formatBytes(media.size_bytes);
    if (size) chips.push(size);
    return chips;
  }, [media]);

  if (mediaModalId === null) return null;

  const close = () => closeMedia();

  const toggleCollection = async (col: Collection) => {
    if (busyCol !== null) return;
    const contains = Boolean(col.contains_media);
    setBusyCol(col.id);
    try {
      if (contains) await api.collections.removeItem(col.id, mediaModalId);
      else await api.collections.addItem(col.id, mediaModalId);
      setCollections((prev) =>
        prev.map((c) =>
          c.id === col.id
            ? { ...c, contains_media: !contains, item_count: Math.max(0, c.item_count + (contains ? -1 : 1)) }
            : c,
        ),
      );
      pushToast('success', contains ? `Quitado de «${col.name}»` : `Añadido a «${col.name}»`);
      refresh();
    } catch (err) {
      pushToast('error', 'No se pudo actualizar la colección', errorMessage(err));
    } finally {
      setBusyCol(null);
    }
  };

  const createAndAdd = async (event: FormEvent) => {
    event.preventDefault();
    const name = newName.trim();
    if (!name || creating) return;
    setCreating(true);
    try {
      const { collection } = await api.collections.create({ name, description: '' });
      await api.collections.addItem(collection.id, mediaModalId);
      setCollections((prev) =>
        [...prev, { ...collection, item_count: 1, contains_media: true }].sort((a, b) =>
          a.name.localeCompare(b.name, 'es', { sensitivity: 'base' }),
        ),
      );
      setNewName('');
      pushToast('success', `Añadido a «${collection.name}»`);
      refresh();
    } catch (err) {
      pushToast('error', 'No se pudo crear la colección', errorMessage(err));
    } finally {
      setCreating(false);
    }
  };

  const removeProgress = async () => {
    if (!media || progressBusy) return;
    setProgressBusy(true);
    try {
      await api.progress.remove(profileId, media.id);
      setMedia((m) => (m ? { ...m, progress: undefined } : m));
      pushToast('info', 'Progreso eliminado', 'Este título ya no aparece en «Continuar viendo».');
      refresh();
    } catch (err) {
      pushToast('error', 'No se pudo borrar el progreso', errorMessage(err));
    } finally {
      setProgressBusy(false);
    }
  };

  const openSeries = () => {
    if (!media?.series_key) return;
    closeMedia();
    navigate(`/series/${encodeURIComponent(media.series_key)}`);
  };

  const progress = media?.progress;
  const inProgress = Boolean(progress && !progress.played && progress.position_sec > 0);
  const pct = progress ? progressPercent(progress, media?.duration_sec ?? 0) : 0;
  const heading = media ? mediaHeading(media) : 'Detalles';
  const code = media && media.kind === 'episode' ? episodeCode(media.season, media.episode) : '';
  const resumeLabel = inProgress && progress ? `Reanudar · ${formatClock(progress.position_sec)}` : progress?.played ? 'Volver a ver' : 'Reproducir';

  return (
    <Modal open onClose={close} size="xl" className="media-modal" bodyClassName="media-modal-body" ariaLabel={`Detalles de ${heading}`}>
      {loading ? (
        <div className="media-detail-skeleton" aria-label="Cargando detalles">
          <div className="skeleton media-detail-skeleton-banner" />
          <div className="media-detail-skeleton-main">
            <div className="skeleton media-detail-skeleton-poster" />
            <div className="media-detail-skeleton-lines">
              <div className="skeleton skeleton-line skeleton-line-lg" />
              <div className="skeleton skeleton-line skeleton-line-sm" />
              <div className="skeleton skeleton-line" />
              <div className="skeleton skeleton-line" />
              <div className="skeleton skeleton-line skeleton-line-sm" />
            </div>
          </div>
        </div>
      ) : null}

      {!loading && error ? (
        <div className="media-detail-error">
          <span className="empty-icon" aria-hidden="true">
            <Icon name="alert" size={28} />
          </span>
          <h2>No se pudieron cargar los detalles</h2>
          <p>{error}</p>
          <div className="empty-actions">
            <button type="button" className="btn btn-secondary" onClick={() => setReloadTick((t) => t + 1)}>
              <Icon name="refresh" size={16} />
              Reintentar
            </button>
            <button type="button" className="btn btn-ghost" onClick={close}>
              Cerrar
            </button>
          </div>
        </div>
      ) : null}

      {!loading && !error && media ? (
        <article className="media-detail">
          <div className="media-detail-banner" aria-hidden="true">
            <img src={media.backdrop_url} alt="" draggable={false} />
            <div className="media-detail-banner-shade" />
          </div>

          <div className="media-detail-main">
            <div className="media-detail-poster">
              <img src={media.poster_url} alt="" draggable={false} />
            </div>
            <div className="media-detail-info">
              <p className="media-detail-eyebrow">
                <Icon name={media.kind === 'episode' ? 'tv' : media.kind === 'movie' ? 'film' : 'folder'} size={15} />
                {mediaKindLabel(media.kind)}
                {media.library_name ? <span> · {media.library_name}</span> : null}
              </p>
              <h2 className="media-detail-title">{heading}</h2>
              {media.kind === 'episode' ? (
                <p className="media-detail-episode">
                  {code}
                  {media.title ? ` · ${media.title}` : ''}
                </p>
              ) : null}

              {kindChips.length > 0 ? (
                <ul className="meta-chips" aria-label="Datos del archivo">
                  {kindChips.map((chip) => (
                    <li key={chip} className="meta-chip">
                      {chip}
                    </li>
                  ))}
                </ul>
              ) : null}

              {progress ? (
                <div className="media-detail-progress">
                  <div className="progress-track">
                    <span className="progress-fill" style={{ width: `${pct}%` }} />
                  </div>
                  <p className="media-detail-progress-text">
                    {progress.played
                      ? 'Visto'
                      : `Visto hasta ${formatClock(progress.position_sec)}${progress.duration_sec > 0 ? ` de ${formatClock(progress.duration_sec)}` : ''} (${Math.round(pct)}%)`}
                  </p>
                </div>
              ) : null}

              <div className="media-detail-actions">
                <Link className="btn btn-primary btn-lg" to={`/watch/${media.id}`} onClick={close}>
                  <Icon name="play" size={18} />
                  {resumeLabel}
                </Link>
                {media.series_key ? (
                  <button type="button" className="btn btn-secondary btn-lg" onClick={openSeries}>
                    <Icon name="tv" size={18} />
                    Ver serie
                  </button>
                ) : null}
                <button type="button" className="btn btn-secondary btn-lg" onClick={() => setShowIdentifyModal(true)}>
                  <Icon name="search" size={18} />
                  Identificar
                </button>
                {progress ? (
                  <button type="button" className="btn btn-ghost" onClick={() => void removeProgress()} disabled={progressBusy}>
                    {progressBusy ? <span className="spinner spinner-sm" aria-hidden="true" /> : <Icon name="x" size={17} />}
                    {progress.played ? 'Marcar como no visto' : 'Quitar de continuar viendo'}
                  </button>
                ) : null}
              </div>

              <div className="media-detail-overview">
                <h3>Sinopsis</h3>
                {media.overview ? (
                  <p>{media.overview}</p>
                ) : (
                  <p className="muted">
                    Sin sinopsis disponible. Matflix todavía no consulta TMDB: cuando conectemos el módulo de metadatos, aquí se
                    mostrará la sinopsis oficial junto con reparto y géneros.
                  </p>
                )}
              </div>

              {media.rel_path ? (
                <p className="media-detail-path" title={media.rel_path}>
                  <Icon name="hardDrive" size={14} />
                  <code>{media.rel_path}</code>
                </p>
              ) : null}
            </div>
          </div>

          <section className="media-detail-collections" aria-label="Colecciones">
            <div className="media-detail-collections-head">
              <h3>
                <Icon name="layers" size={18} />
                Colecciones
              </h3>
              <p className="muted">Pulsa una colección para añadir o quitar este título.</p>
            </div>

            {colsError ? (
              <div className="inline-alert inline-alert-error" role="alert">
                <Icon name="alert" size={18} />
                <div className="inline-alert-body">
                  <p>{colsError}</p>
                  <button type="button" className="btn btn-sm btn-secondary" onClick={() => setColsReloadTick((t) => t + 1)}>
                    Reintentar
                  </button>
                </div>
              </div>
            ) : null}

            {colsLoading ? (
              <div className="collection-toggle-list">
                <div className="skeleton skeleton-chip" />
                <div className="skeleton skeleton-chip" />
              </div>
            ) : collections.length > 0 ? (
              <div className="collection-toggle-list">
                {collections.map((col) => {
                  const active = Boolean(col.contains_media);
                  const busy = busyCol === col.id;
                  return (
                    <button
                      key={col.id}
                      type="button"
                      className={cn('collection-toggle', active && 'active')}
                      aria-pressed={active}
                      onClick={() => void toggleCollection(col)}
                      disabled={busyCol !== null}
                    >
                      {busy ? <span className="spinner spinner-xs" aria-hidden="true" /> : <Icon name={active ? 'check' : 'plus'} size={15} />}
                      <span>{col.name}</span>
                      <span className="collection-toggle-count">{col.item_count}</span>
                    </button>
                  );
                })}
              </div>
            ) : !colsLoading && !colsError ? (
              <p className="muted collection-empty-note">Aún no hay colecciones. Crea una aquí mismo para empezar a organizar títulos.</p>
            ) : null}

            <form className="collection-quick-add" onSubmit={(e) => void createAndAdd(e)}>
              <label className="sr-only" htmlFor="quick-collection-name">
                Nombre de la nueva colección
              </label>
              <input
                id="quick-collection-name"
                className="input"
                type="text"
                placeholder="Nueva colección…"
                value={newName}
                maxLength={80}
                onChange={(event) => setNewName(event.target.value)}
              />
              <button type="submit" className="btn btn-secondary" disabled={!newName.trim() || creating}>
                {creating ? <span className="spinner spinner-sm" aria-hidden="true" /> : <Icon name="plus" size={16} />}
                Crear y añadir
              </button>
            </form>
          </section>
        </article>
      ) : null}
      <IdentifyModal
        open={showIdentifyModal}
        onClose={() => setShowIdentifyModal(false)}
        mediaId={media?.id ?? 0}
        currentTitle={media?.title ?? ''}
        currentPosterUrl={media?.poster_url ?? ''}
        onIdentified={() => {
          setReloadTick((t) => t + 1);
          refresh();
        }}
      />
    </Modal>
  );
}
