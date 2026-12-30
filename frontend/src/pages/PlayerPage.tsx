import { useCallback, useEffect, useRef, useState } from 'react';
import { Link, useNavigate, useParams } from 'react-router-dom';
import { api, probeStream } from '../api';
import { Icon } from '../components/Icon';
import { useDocumentTitle } from '../hooks';
import { useApp } from '../state/AppContext';
import type { Media } from '../types';
import {
  episodeCode,
  errorMessage,
  formatBytes,
  formatClock,
  formatRuntime,
  mediaHeading,
  mediaKindLabel,
  resolutionLabel,
} from '../utils';

type PlaybackErrorKind = 'codec' | 'missing' | 'unknown';

interface PlaybackErrorState {
  kind: PlaybackErrorKind;
  detail?: string;
}

const SAVE_INTERVAL_MS = 10000;

export function PlayerPage() {
  const { id } = useParams();
  const mediaId = Number(id);
  const validId = Number.isInteger(mediaId) && mediaId > 0;
  const navigate = useNavigate();
  const { activeProfile, refresh } = useApp();
  const profileId = activeProfile?.id ?? 0;

  const [media, setMedia] = useState<Media | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [reloadTick, setReloadTick] = useState(0);
  const [resumedAt, setResumedAt] = useState<number | null>(null);
  const [ended, setEnded] = useState(false);
  const [playbackError, setPlaybackError] = useState<PlaybackErrorState | null>(null);

  const shellRef = useRef<HTMLDivElement>(null);
  const videoRef = useRef<HTMLVideoElement>(null);
  const mediaRef = useRef<Media | null>(null);
  const profileRef = useRef(profileId);
  const lastSavedAtRef = useRef(Date.now());
  const endedRef = useRef(false);

  useDocumentTitle(media ? mediaHeading(media) : 'Reproduciendo');

  useEffect(() => {
    profileRef.current = profileId;
  }, [profileId]);

  // Carga del medio.
  useEffect(() => {
    if (!validId) {
      setError('Medio no encontrado');
      setLoading(false);
      return;
    }
    let ignore = false;
    setLoading(true);
    setError(null);
    setEnded(false);
    setPlaybackError(null);
    setResumedAt(null);
    setMedia(null);
    mediaRef.current = null;
    api.media
      .get(mediaId, profileId)
      .then(({ media: m }) => {
        if (ignore) return;
        mediaRef.current = m;
        endedRef.current = false;
        lastSavedAtRef.current = Date.now();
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
  }, [validId, mediaId, profileId, reloadTick]);

  const saveProgress = useCallback(
    async (position: number, duration: number, played: boolean, opts: { keepalive?: boolean; silent?: boolean } = {}) => {
      const m = mediaRef.current;
      const pid = profileRef.current;
      if (!m || !pid || !Number.isFinite(position)) return;
      const pos = Math.max(0, position);
      if (pos < 1 && !played) return;
      const dur = Number.isFinite(duration) && duration > 0 ? duration : m.duration_sec ?? 0;
      lastSavedAtRef.current = Date.now();
      const payload = { profile_id: pid, media_id: m.id, position_sec: pos, duration_sec: dur, played };
      try {
        if (opts.keepalive) {
          void fetch('/api/progress', {
            method: 'PUT',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(payload),
            keepalive: true,
          });
        } else {
          await api.progress.put(payload);
        }
      } catch (err) {
        if (!opts.keepalive && !opts.silent) console.warn('No se pudo guardar el progreso', err);
      }
    },
    [],
  );

  // Guarda el progreso al salir de la página, ocultar la pestaña o desmontar.
  useEffect(() => {
    const flush = () => {
      const v = videoRef.current;
      const m = mediaRef.current;
      if (!v || !m || !profileRef.current || endedRef.current) return;
      if (!Number.isFinite(v.currentTime) || v.currentTime < 1) return;
      const dur = Number.isFinite(v.duration) && v.duration > 0 ? v.duration : m.duration_sec ?? 0;
      void saveProgress(v.currentTime, dur, false, { keepalive: true, silent: true });
    };
    const onVisibility = () => {
      if (document.visibilityState === 'hidden') flush();
    };
    window.addEventListener('pagehide', flush);
    document.addEventListener('visibilitychange', onVisibility);
    return () => {
      window.removeEventListener('pagehide', flush);
      document.removeEventListener('visibilitychange', onVisibility);
      flush();
    };
  }, [saveProgress]);

  // Oculta el aviso de reanudación pasados unos segundos.
  useEffect(() => {
    if (resumedAt === null) return;
    const timer = window.setTimeout(() => setResumedAt(null), 8000);
    return () => window.clearTimeout(timer);
  }, [resumedAt]);

  const replay = () => {
    const v = videoRef.current;
    if (!v) return;
    endedRef.current = false;
    setEnded(false);
    try {
      v.currentTime = 0;
    } catch {
      // si el medio aún no tiene metadatos, el navegador lo ignorará
    }
    void v.play().catch(() => undefined);
  };

  const restart = () => {
    const v = videoRef.current;
    if (!v) return;
    try {
      v.currentTime = 0;
    } catch {
      // ignorar
    }
    setResumedAt(null);
    lastSavedAtRef.current = Date.now();
    void v.play().catch(() => undefined);
  };

  const toggleFullscreen = () => {
    if (document.fullscreenElement) {
      void document.exitFullscreen().catch(() => undefined);
    } else {
      void shellRef.current?.requestFullscreen().catch(() => undefined);
    }
  };

  // Atajos de teclado del reproductor.
  useEffect(() => {
    if (loading || error || !media) return;
    const onKey = (event: KeyboardEvent) => {
      const target = event.target as HTMLElement | null;
      if (
        target &&
        (target.tagName === 'INPUT' || target.tagName === 'TEXTAREA' || target.tagName === 'SELECT' || target.isContentEditable)
      ) {
        return;
      }
      if (event.ctrlKey || event.metaKey || event.altKey) return;
      const v = videoRef.current;
      if (!v) return;
      const key = event.key.toLowerCase();
      if (key === ' ' || key === 'k') {
        event.preventDefault();
        if (endedRef.current) {
          replay();
        } else if (v.paused) {
          void v.play().catch(() => undefined);
        } else {
          v.pause();
        }
      } else if (key === 'arrowleft') {
        event.preventDefault();
        v.currentTime = Math.max(0, v.currentTime - 10);
      } else if (key === 'arrowright') {
        event.preventDefault();
        if (Number.isFinite(v.duration)) v.currentTime = Math.min(v.duration, v.currentTime + 10);
      } else if (key === 'f') {
        event.preventDefault();
        toggleFullscreen();
      } else if (key === 'm') {
        event.preventDefault();
        v.muted = !v.muted;
      }
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [loading, error, media]);

  const onLoadedMetadata = () => {
    const v = videoRef.current;
    const m = mediaRef.current;
    if (!v || !m) return;
    lastSavedAtRef.current = Date.now();
    const p = m.progress;
    if (p && !p.played && p.position_sec > 5) {
      const dur = Number.isFinite(v.duration) && v.duration > 0 ? v.duration : p.duration_sec || m.duration_sec || 0;
      if (dur <= 0 || p.position_sec < dur - 10) {
        try {
          v.currentTime = p.position_sec;
          setResumedAt(p.position_sec);
        } catch {
          // ignorar
        }
      }
    }
  };

  const onTimeUpdate = () => {
    const v = videoRef.current;
    if (!v || v.paused || v.ended) return;
    if (Date.now() - lastSavedAtRef.current >= SAVE_INTERVAL_MS) {
      void saveProgress(v.currentTime, v.duration, false, { silent: true });
    }
  };

  const onPause = () => {
    const v = videoRef.current;
    if (!v || endedRef.current) return;
    void saveProgress(v.currentTime, v.duration, false, { silent: true });
    refresh();
  };

  const onPlay = () => {
    if (endedRef.current) {
      // El usuario ha reiniciado desde los controles nativos.
      endedRef.current = false;
      setEnded(false);
    }
  };

  const onEnded = () => {
    const v = videoRef.current;
    const m = mediaRef.current;
    if (!v || !m) return;
    endedRef.current = true;
    setEnded(true);
    const dur = Number.isFinite(v.duration) && v.duration > 0 ? v.duration : m.duration_sec ?? 0;
    void saveProgress(dur, dur, true, { silent: true }).then(() => refresh());
  };

  const onVideoError = () => {
    const v = videoRef.current;
    const m = mediaRef.current;
    if (!v || !m) return;
    const code = v.error?.code;
    const detail =
      code === 1 ? 'Reproducción abortada' : code === 2 ? 'Error de red' : code === 3 ? 'Error de decodificación' : code === 4 ? 'Formato o códec no compatible' : undefined;
    if (code === 2) {
      setPlaybackError({ kind: 'unknown', detail });
      return;
    }
    void probeStream(m.stream_url || `/api/media/${m.id}/stream`).then((probe) => {
      if (!probe.ok) {
        setPlaybackError({
          kind: probe.status === 404 ? 'missing' : 'unknown',
          detail: probe.status ? `El servidor respondió ${probe.status}` : 'Sin respuesta del servidor',
        });
      } else {
        setPlaybackError({ kind: 'codec', detail });
      }
    });
  };

  const retryPlayback = () => {
    setPlaybackError(null);
    const v = videoRef.current;
    if (!v) return;
    v.load();
    void v.play().catch(() => undefined);
  };

  const streamUrl = media ? media.stream_url || `/api/media/${media.id}/stream` : undefined;
  const isEpisode = media?.kind === 'episode';
  const heading = media ? mediaHeading(media) : '';
  const code = media && isEpisode ? episodeCode(media.season, media.episode) : '';

  if (!validId || (error && !loading)) {
    return (
      <div className="player-page player-page-message">
        <div className="player-message-card">
          <span className="empty-icon" aria-hidden="true">
            <Icon name="alert" size={28} />
          </span>
          <h1>No se pudo abrir el vídeo</h1>
          <p>{error ?? 'Medio no encontrado'}</p>
          <div className="empty-actions">
            <button
              type="button"
              className="btn btn-primary"
              onClick={() => {
                if (!validId) {
                  navigate('/');
                  return;
                }
                setReloadTick((t) => t + 1);
              }}
            >
              <Icon name={validId ? 'refresh' : 'home'} size={17} />
              {validId ? 'Reintentar' : 'Volver al inicio'}
            </button>
            <Link to="/" className="btn btn-glass">
              Ir al inicio
            </Link>
          </div>
        </div>
      </div>
    );
  }

  return (
    <div className={`player-page ${ended ? 'is-ended' : ''}`} ref={shellRef}>
      {media ? (
        <div className="player-backdrop" aria-hidden="true">
          <img src={media.backdrop_url} alt="" draggable={false} />
        </div>
      ) : null}

      <header className="player-top">
        <button type="button" className="btn btn-glass player-back" onClick={() => navigate(-1)}>
          <Icon name="arrowLeft" size={18} />
          Volver
        </button>
        {media ? (
          <div className="player-title">
            <p className="player-eyebrow">
              {mediaKindLabel(media.kind)}
              {media.library_name ? ` · ${media.library_name}` : ''}
              {media.duration_sec ? ` · ${formatRuntime(media.duration_sec)}` : ''}
            </p>
            <h1>{heading}</h1>
            {isEpisode ? (
              <p className="player-subtitle">
                {code}
                {media.title ? ` · ${media.title}` : ''}
              </p>
            ) : null}
          </div>
        ) : (
          <div className="player-title" />
        )}
        <div className="player-top-right">
          <span className="player-shortcuts" aria-hidden="true">
            Espacio: play/pausa · ←/→: 10 s · F: pantalla completa · M: silencio
          </span>
          <button type="button" className="icon-btn player-fullscreen" onClick={toggleFullscreen} aria-label="Alternar pantalla completa">
            <Icon name="monitor" size={19} />
          </button>
        </div>
      </header>

      <div className="player-stage">
        {loading ? (
          <div className="player-loading">
            <span className="spinner spinner-lg" aria-hidden="true" />
            <p>Preparando la reproducción…</p>
          </div>
        ) : media ? (
          <video
            ref={videoRef}
            className="player-video"
            src={streamUrl}
            poster={media.backdrop_url}
            controls
            autoPlay
            playsInline
            preload="metadata"
            onLoadedMetadata={onLoadedMetadata}
            onTimeUpdate={onTimeUpdate}
            onPause={onPause}
            onPlay={onPlay}
            onEnded={onEnded}
            onError={onVideoError}
          >
            Tu navegador no puede reproducir vídeo HTML5.
          </video>
        ) : null}

        {resumedAt !== null && !playbackError ? (
          <div className="player-resumed" role="status">
            <Icon name="clock" size={16} />
            <span>Reanudado en {formatClock(resumedAt)}</span>
            <button type="button" className="player-resumed-btn" onClick={restart}>
              Empezar desde el principio
            </button>
            <button type="button" className="icon-btn" onClick={() => setResumedAt(null)} aria-label="Ocultar aviso">
              <Icon name="x" size={15} />
            </button>
          </div>
        ) : null}

        {playbackError && media ? (
          <div className="player-overlay" role="alert">
            <div className="player-error-card">
              <span className="empty-icon" aria-hidden="true">
                <Icon name={playbackError.kind === 'missing' ? 'hardDrive' : 'monitor'} size={28} />
              </span>
              <h2>
                {playbackError.kind === 'missing'
                  ? 'El archivo ya no está disponible'
                  : playbackError.kind === 'codec'
                    ? 'Este vídeo no se puede reproducir directamente'
                    : 'No se pudo reproducir el archivo'}
              </h2>
              {playbackError.kind === 'codec' ? (
                <p>
                  Matflix MVP usa <strong>Direct Play</strong>: envía el archivo original sin transcodificar. Tu navegador no
                  puede decodificar este contenedor o códecs (por ejemplo, MKV con HEVC o audio DTS). La transcodificación con
                  FFmpeg y VAAPI llegará en el próximo módulo.
                </p>
              ) : playbackError.kind === 'missing' ? (
                <p>
                  El archivo no está en disco o la biblioteca necesita un nuevo escaneo. Vuelve a escanearla desde
                  Administrar → Bibliotecas y comprueba que el montaje <code>/media</code> sigue disponible.
                </p>
              ) : (
                <p>No se pudo cargar el archivo. Comprueba que siga disponible en disco y vuelve a intentarlo.</p>
              )}
              <ul className="meta-chips player-error-chips">
                {media.container ? <li className="meta-chip">{media.container.toUpperCase()}</li> : null}
                {media.video_codec ? <li className="meta-chip">Vídeo {media.video_codec.toUpperCase()}</li> : null}
                {media.audio_codec ? <li className="meta-chip">Audio {media.audio_codec.toUpperCase()}</li> : null}
                {resolutionLabel(media.width, media.height) ? (
                  <li className="meta-chip">{resolutionLabel(media.width, media.height)}</li>
                ) : null}
                {formatBytes(media.size_bytes) ? <li className="meta-chip">{formatBytes(media.size_bytes)}</li> : null}
              </ul>
              {playbackError.detail ? <p className="player-error-detail">Detalle: {playbackError.detail}</p> : null}
              <div className="player-error-actions">
                <button type="button" className="btn btn-primary" onClick={retryPlayback}>
                  <Icon name="refresh" size={17} />
                  Reintentar
                </button>
                <button type="button" className="btn btn-glass" onClick={() => navigate(-1)}>
                  Volver
                </button>
                <Link to="/" className="btn btn-ghost">
                  Ir al inicio
                </Link>
              </div>
            </div>
          </div>
        ) : null}

        {ended && !playbackError && media ? (
          <div className="player-overlay player-ended-overlay">
            <div className="player-ended-card">
              <p className="eyebrow">
                <Icon name="check" size={15} />
                Fin de la reproducción
              </p>
              <h2>{heading}</h2>
              {isEpisode ? (
                <p className="player-ended-sub">
                  {code}
                  {media.title ? ` · ${media.title}` : ''}
                </p>
              ) : null}
              <div className="player-error-actions">
                <button type="button" className="btn btn-primary btn-lg" onClick={replay}>
                  <Icon name="refresh" size={18} />
                  Volver a ver
                </button>
                <button type="button" className="btn btn-glass btn-lg" onClick={() => navigate(-1)}>
                  Volver
                </button>
              </div>
            </div>
          </div>
        ) : null}
      </div>
    </div>
  );
}
