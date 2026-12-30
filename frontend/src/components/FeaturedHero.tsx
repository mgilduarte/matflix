import { Link } from 'react-router-dom';
import type { Media } from '../types';
import {
  episodeCode,
  formatClock,
  formatRuntime,
  mediaKindLabel,
  progressPercent,
  resolutionLabel,
} from '../utils';
import { Icon } from './Icon';

interface FeaturedHeroProps {
  media: Media;
  onOpen: () => void;
}

export function FeaturedHero({ media, onOpen }: FeaturedHeroProps) {
  const isEpisode = media.kind === 'episode';
  const title = isEpisode && media.series_title ? media.series_title : media.title;
  const code = isEpisode ? episodeCode(media.season, media.episode) : '';
  const showProgress = media.progress && !media.progress.played && media.progress.position_sec > 0;
  const pct = showProgress ? progressPercent(media.progress, media.duration_sec) : 0;

  const meta: string[] = [];
  if (isEpisode && code) meta.push(code);
  if (media.year) meta.push(String(media.year));
  if (media.library_name) meta.push(media.library_name);
  const runtime = formatRuntime(media.duration_sec);
  if (runtime) meta.push(runtime);
  const resolution = resolutionLabel(media.width, media.height);
  if (resolution) meta.push(resolution.split(' · ')[0]);

  let remaining = '';
  if (showProgress && media.progress) {
    const duration = media.progress.duration_sec || media.duration_sec || 0;
    const left = Math.max(0, duration - media.progress.position_sec);
    if (left > 0) remaining = `Te quedan ${formatRuntime(left)}`;
  }

  return (
    <section className="hero" aria-labelledby="hero-title">
      <div className="hero-backdrop" aria-hidden="true">
        <img src={media.backdrop_url} alt="" draggable={false} />
      </div>
      <div className="hero-gradient" aria-hidden="true" />
      <div className="hero-content">
        <p className="hero-eyebrow">
          <Icon name="sparkles" size={14} />
          Destacado · {mediaKindLabel(media.kind)}
        </p>
        <h1 id="hero-title" className="hero-title">
          {title}
        </h1>
        {isEpisode ? (
          <p className="hero-subtitle">
            {code}
            {media.title ? ` · ${media.title}` : ''}
          </p>
        ) : null}
        {meta.length > 0 ? (
          <ul className="hero-meta">
            {meta.map((item) => (
              <li key={item}>{item}</li>
            ))}
          </ul>
        ) : null}
        {media.overview ? <p className="hero-overview">{media.overview}</p> : null}
        {showProgress ? (
          <div className="hero-progress" aria-label={`Progreso ${Math.round(pct)}%`}>
            <span className="progress-track">
              <span className="progress-fill" style={{ width: `${pct}%` }} />
            </span>
            <span className="hero-progress-text">
              {remaining ? `${remaining} · ` : ''}
              {Math.round(pct)}% visto
            </span>
          </div>
        ) : null}
        <div className="hero-actions">
          <Link className="btn btn-primary btn-lg" to={`/watch/${media.id}`}>
            <Icon name="play" size={18} />
            {showProgress && media.progress ? `Reanudar · ${formatClock(media.progress.position_sec)}` : 'Reproducir'}
          </Link>
          <button type="button" className="btn btn-glass btn-lg" onClick={onOpen}>
            <Icon name="info" size={18} />
            Más información
          </button>
        </div>
      </div>
    </section>
  );
}
