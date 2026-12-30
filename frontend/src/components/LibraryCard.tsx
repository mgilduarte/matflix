import { Link } from 'react-router-dom';
import type { Library } from '../types';
import { countLabel, formatRelative, isRunningStatus, libraryTypeIcon, libraryTypeLabel } from '../utils';
import { Icon } from './Icon';

interface LibraryCardProps {
  library: Library;
}

export function LibraryCard({ library }: LibraryCardProps) {
  const scanning = isRunningStatus(library.last_scan_status);
  let meta: string;
  if (library.type === 'series') {
    meta = `${countLabel(library.series_count, 'serie', 'series')} · ${countLabel(library.item_count, 'episodio', 'episodios')}`;
  } else {
    meta = countLabel(library.item_count, 'título', 'títulos');
  }
  return (
    <Link to={`/library/${library.id}`} className={`library-card library-card-${library.type}`}>
      <span className="library-icon">
        <Icon name={libraryTypeIcon(library.type)} size={22} />
      </span>
      <span className="library-info">
        <span className="library-name">{library.name}</span>
        <span className="library-meta">
          {libraryTypeLabel(library.type)} · {meta}
        </span>
        <span className="library-scan">
          {scanning ? (
            <>
              <span className="spinner spinner-xs" aria-hidden="true" /> Escaneando…
            </>
          ) : library.last_scan_at ? (
            `Actualizada ${formatRelative(library.last_scan_at)}`
          ) : (
            'Pendiente de escanear'
          )}
        </span>
      </span>
      <span className="library-arrow" aria-hidden="true">
        <Icon name="chevronRight" size={18} />
      </span>
    </Link>
  );
}
