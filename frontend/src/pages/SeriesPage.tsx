import { useEffect, useState } from 'react';
import { Link, useParams } from 'react-router-dom';
import { api } from '../api';
import { EmptyState } from '../components/EmptyState';
import { Icon } from '../components/Icon';
import { IdentifyModal } from '../components/IdentifyModal';
import { useDocumentTitle } from '../hooks';
import { useApp } from '../state/AppContext';
import type { Media, SeriesDetail } from '../types';
import {
  countLabel,
  episodeCode,
  errorMessage,
  formatClock,
  formatRuntime,
  progressPercent,
  resolutionLabel,
} from '../utils';

function seasonLabel(number: number): string {
  return number === 0 ? 'Especiales' : `Temporada ${number}`;
}

export function SeriesPage() {
  const { key } = useParams<{ key: string }>();
  const { activeProfile, refreshKey, refresh, openMedia, pushToast } = useApp();
  const profileId = activeProfile?.id ?? 0;

  const [series, setSeries] = useState<SeriesDetail | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [reloadTick, setReloadTick] = useState(0);
  const [season, setSeason] = useState<number | null>(null);
  const [showIdentifyModal, setShowIdentifyModal] = useState(false);

  useDocumentTitle(series?.title ?? 'Serie');

  useEffect(() => {
    if (!key) return;
    let ignore = false;
    setLoading(true);
    setError(null);
    api.series
      .get(key, profileId)
      .then(({ series: detail }) => {
        if (ignore) return;
        setSeries(detail);
        setSeason((prev) => {
          if (prev !== null && detail.seasons.some((s) => s.number === prev)) return prev;
          const withProgress = detail.seasons.find((s) =>
            s.episodes.some((e) => e.progress && !e.progress.played && e.progress.position_sec > 0),
          );
          return (withProgress ?? detail.seasons[0])?.number ?? null;
        });
        setLoading(false);
      })
      .catch((err: unknown) => {
        if (ignore) return;
        setError(errorMessage(err, 'No se pudo cargar la serie'));
        setLoading(false);
      });
    return () => {
      ignore = true;
    };
  }, [key, profileId, refreshKey, reloadTick]);

  const markUnwatched = async (episode: Media) => {
    try {
      await api.progress.remove(profileId, episode.id);
      pushToast('info', 'Progreso eliminado', `${episodeCode(episode.season, episode.episode)} ya no aparece como visto.`);
      refresh();
    } catch (err) {
      pushToast('error', 'No se pudo borrar el progreso', errorMessage(err));
    }
  };

  if (loading && !series) {
    return (
      <div className="series-page" aria-busy="true" aria-label="Cargando serie">
        <div className="skeleton series-skeleton-hero" />
        <div className="series-skeleton-info">
          <div className="skeleton skeleton-line skeleton-line-lg" />
          <div className="skeleton skeleton-line skeleton-line-sm" />
          <div className="skeleton skeleton-button" />
        </div>
        <div className="series-skeleton-episodes">
          {Array.from({ length: 4 }).map((_, i) => (
            <div key={i} className="series-skeleton-episode">
              <div className="skeleton series-skeleton-thumb" />
              <div className="series-skeleton-episode-lines">
                <div className="skeleton skeleton-line" />
                <div className="skeleton skeleton-line skeleton-line-sm" />
              </div>
            </div>
          ))}
        </div>
      </div>
    );
  }

  if (error || !series) {
    return (
      <EmptyState
        icon="tv"
        title="No se pudo cargar la serie"
        description={error ?? 'Serie no encontrada'}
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

  const allEpisodes = series.seasons.flatMap((s) => s.episodes);
  const inProgress = allEpisodes.find((e) => e.progress && !e.progress.played && e.progress.position_sec > 0);
  const ctaEpisode = inProgress ?? allEpisodes[0] ?? null;
  const activeSeason = series.seasons.find((s) => s.number === season) ?? series.seasons[0] ?? null;
  const ctaCode = ctaEpisode ? episodeCode(ctaEpisode.season, ctaEpisode.episode) : '';

  return (
    <div className="series-page">
      <section className="series-hero" aria-labelledby="series-title">
        <div className="series-hero-backdrop" aria-hidden="true">
          <img src={series.backdrop_url} alt="" draggable={false} />
        </div>
        <div className="series-hero-shade" aria-hidden="true" />
        <div className="series-hero-content">
          <div className="series-poster">
            <img src={series.poster_url} alt="" draggable={false} />
          </div>
          <div className="series-info">
            <p className="eyebrow">
              <Icon name="tv" size={15} />
              Serie
            </p>
            <h1 id="series-title">{series.title}</h1>
            <p className="series-meta">
              {series.year ? <span>{series.year}</span> : null}
              {series.year ? <span className="dot">·</span> : null}
              <span>{countLabel(series.season_count, 'temporada', 'temporadas')}</span>
              <span className="dot">·</span>
              <span>{countLabel(series.episode_count, 'episodio', 'episodios')}</span>
            </p>
            <div className="series-actions">
              <button
                type="button"
                className="btn btn-glass btn-lg"
                onClick={() => setShowIdentifyModal(true)}
                title="Identificar serie con TMDB"
              >
                <Icon name="search" size={17} />
                Identificar
              </button>
              {ctaEpisode ? (
                <Link to={`/watch/${ctaEpisode.id}`} className="btn btn-primary btn-lg">
                  <Icon name="play" size={18} />
                  {inProgress ? `Continuar · ${ctaCode}` : `Ver ${ctaCode || 'el primer episodio'}`}
                </Link>
              ) : null}
              {inProgress ? (
                <Link to={`/watch/${allEpisodes[0].id}`} className="btn btn-glass btn-lg">
                  <Icon name="refresh" size={17} />
                  Desde el principio
                </Link>
              ) : null}
            </div>
            <IdentifyModal
              open={showIdentifyModal}
              onClose={() => setShowIdentifyModal(false)}
              mediaId={0}
              currentTitle={series.title}
              onIdentified={() => {
                setReloadTick((t) => t + 1);
                setShowIdentifyModal(false);
              }}
              mode="series"
              seriesKey={key}
            />
            <p className="series-note">
              <Icon name="info" size={15} />
              Sin sinopsis ni carátulas oficiales todavía: Matflix aún no consulta TMDB.
            </p>
          </div>
        </div>
      </section>

      {series.seasons.length === 0 ? (
        <EmptyState
          icon="tv"
          title="Esta serie no tiene episodios"
          description="Vuelve a escanear la biblioteca o revisa que los archivos incluyan el patrón S01E01."
          actions={
            <Link to="/" className="btn btn-secondary">
              <Icon name="home" size={17} />
              Volver al inicio
            </Link>
          }
        />
      ) : (
        <>
          <div className="season-tabs" role="tablist" aria-label="Temporadas">
            {series.seasons.map((s) => {
              const selected = activeSeason?.number === s.number;
              return (
                <button
                  key={s.number}
                  type="button"
                  role="tab"
                  id={`season-tab-${s.number}`}
                  aria-selected={selected}
                  aria-controls={`season-panel-${s.number}`}
                  className={`season-tab ${selected ? 'active' : ''}`}
                  onClick={() => setSeason(s.number)}
                >
                  {seasonLabel(s.number)}
                  <span className="season-tab-count">{s.episodes.length}</span>
                </button>
              );
            })}
          </div>

          {activeSeason ? (
            <div
              className="episode-list"
              role="tabpanel"
              id={`season-panel-${activeSeason.number}`}
              aria-labelledby={`season-tab-${activeSeason.number}`}
            >
              {activeSeason.episodes.map((episode) => {
                const epSeason = episode.season ?? activeSeason.number;
                const code = episodeCode(epSeason, episode.episode);
                const prog = episode.progress;
                const inProg = Boolean(prog && !prog.played && prog.position_sec > 0);
                const played = Boolean(prog?.played);
                const pct = inProg && prog ? progressPercent(prog, episode.duration_sec) : 0;
                const runtime = formatRuntime(episode.duration_sec);
                const res = resolutionLabel(episode.width, episode.height);
                const metaParts = [runtime, res ? res.split(' · ')[0] : '', episode.video_codec?.toUpperCase(), episode.audio_codec?.toUpperCase()].filter(
                  Boolean,
                ) as string[];
                return (
                  <div
                    key={episode.id}
                    className={`episode-row ${inProg ? 'in-progress' : ''}`}
                    role="button"
                    tabIndex={0}
                    onClick={() => openMedia(episode.id)}
                    onKeyDown={(event) => {
                      if (event.target !== event.currentTarget) return;
                      if (event.key === 'Enter' || event.key === ' ') {
                        event.preventDefault();
                        openMedia(episode.id);
                      }
                    }}
                    aria-label={`${code}: ${episode.title}. Ver detalles`}
                  >
                    <div className="episode-thumb">
                      <img src={episode.backdrop_url} alt="" loading="lazy" decoding="async" draggable={false} />
                      <span className="episode-thumb-play" aria-hidden="true">
                        <Icon name="play" size={18} />
                      </span>
                      {inProg && pct > 0 ? (
                        <span className="progress-track episode-thumb-progress" aria-hidden="true">
                          <span className="progress-fill" style={{ width: `${pct}%` }} />
                        </span>
                      ) : null}
                    </div>
                    <div className="episode-info">
                      <p className="episode-code">
                        {code}
                        {played ? (
                          <span className="badge badge-success">
                            <Icon name="check" size={12} />
                            Visto
                          </span>
                        ) : null}
                        {inProg ? <span className="badge badge-primary">En curso · {Math.round(pct)}%</span> : null}
                      </p>
                      <h3 className="episode-title">{episode.title}</h3>
                      {metaParts.length > 0 ? <p className="episode-meta">{metaParts.join(' · ')}</p> : null}
                      {inProg && prog ? (
                        <p className="episode-progress-text">Visto hasta {formatClock(prog.position_sec)}</p>
                      ) : null}
                    </div>
                    <div className="episode-actions" onClick={(event) => event.stopPropagation()}>
                      {prog ? (
                        <button
                          type="button"
                          className="icon-btn episode-unwatch"
                          title={played ? 'Marcar como no visto' : 'Quitar de continuar viendo'}
                          aria-label={played ? 'Marcar como no visto' : 'Quitar de continuar viendo'}
                          onClick={() => void markUnwatched(episode)}
                        >
                          <Icon name="x" size={17} />
                        </button>
                      ) : null}
                      <Link to={`/watch/${episode.id}`} className="btn btn-primary btn-sm episode-play">
                        <Icon name="play" size={15} />
                        <span>{inProg ? 'Reanudar' : played ? 'Ver de nuevo' : 'Reproducir'}</span>
                      </Link>
                    </div>
                  </div>
                );
              })}
            </div>
          ) : null}
        </>
      )}
    </div>
  );
}
