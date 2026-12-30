import { Link } from 'react-router-dom';
import type { Collection } from '../types';
import { countLabel } from '../utils';
import { Icon } from './Icon';

interface CollectionCardProps {
  collection: Collection;
}

export function CollectionCard({ collection }: CollectionCardProps) {
  return (
    <Link to={`/collections/${collection.id}`} className="collection-card" aria-label={`Ver colección ${collection.name}`}>
      <span className="collection-cover">
        {collection.cover_url ? (
          <img src={collection.cover_url} alt="" loading="lazy" decoding="async" draggable={false} />
        ) : (
          <span className="collection-cover-placeholder" aria-hidden="true">
            <Icon name="layers" size={38} />
          </span>
        )}
        <span className="collection-cover-shade" aria-hidden="true" />
      </span>
      <span className="collection-info">
        <span className="collection-name">{collection.name}</span>
        <span className="collection-meta">
          <Icon name="layers" size={13} />
          {countLabel(collection.item_count, 'título', 'títulos')}
        </span>
        {collection.description ? <span className="collection-desc">{collection.description}</span> : null}
      </span>
    </Link>
  );
}
