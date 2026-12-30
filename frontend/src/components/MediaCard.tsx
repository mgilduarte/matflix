import { mediaCardMeta, mediaHeading, progressPercent } from '../utils';
import type { Media } from '../types';
import { Icon } from './Icon';

interface MediaCardProps {
  media: Media;
  onOpen: (id: number) => void;
}

export function MediaCard({ media, onOpen }: MediaCardProps) {
  const heading = mediaHeading(media);
  const meta = mediaCardMeta(media);
  const showProgress = media.progress && !media.progress.played && media.progress.position_sec > 0;
  const pct = showProgress ? progressPercent(media.progress, media.duration_sec) : 0;
  return (
    <button
      type="button"
      className="media-card"
      onClick={() => onOpen(media.id)}
      aria-label={`Ver detalles de ${heading}`}
    >
      <span className="media-poster">
        <img src={media.poster_url} alt="" loading="lazy" decoding="async" draggable={false} />
        <span className="media-poster-shade" aria-hidden="true" />
        <span className="play-badge" aria-hidden="true">
          <Icon name="play" size={18} />
        </span>
        {showProgress && pct > 0 ? (
          <span className="progress-track media-progress" aria-hidden="true">
            <span className="progress-fill" style={{ width: `${pct}%` }} />
          </span>
        ) : null}
      </span>
      <span className="media-info">
        <span className="media-title" title={heading}>
          {heading}
        </span>
        {meta ? (
          <span className="media-meta" title={meta}>
            {meta}
          </span>
        ) : null}
      </span>
    </button>
  );
}
