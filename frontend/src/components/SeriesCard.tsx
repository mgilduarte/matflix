import { Link } from 'react-router-dom';
import type { SeriesCard as SeriesCardType } from '../types';
import { countLabel } from '../utils';
import { Icon } from './Icon';

interface SeriesCardProps {
  series: SeriesCardType;
}

export function SeriesCard({ series }: SeriesCardProps) {
  const metaParts: string[] = [];
  if (series.year) metaParts.push(String(series.year));
  metaParts.push(countLabel(series.season_count, 'temporada', 'temporadas'));
  metaParts.push(countLabel(series.episode_count, 'episodio', 'episodios'));
  const meta = metaParts.join(' · ');
  return (
    <Link to={`/series/${encodeURIComponent(series.key)}`} className="media-card series-card" aria-label={`Ver serie ${series.title}`}>
      <span className="media-poster">
        <img src={series.poster_url} alt="" loading="lazy" decoding="async" draggable={false} />
        <span className="media-poster-shade" aria-hidden="true" />
        <span className="series-badge">
          <Icon name="tv" size={13} />
          {series.episode_count} ep.
        </span>
        <span className="play-badge" aria-hidden="true">
          <Icon name="play" size={18} />
        </span>
      </span>
      <span className="media-info">
        <span className="media-title" title={series.title}>
          {series.title}
        </span>
        <span className="media-meta" title={meta}>
          {meta}
        </span>
      </span>
    </Link>
  );
}
