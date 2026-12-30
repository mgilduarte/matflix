import { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { api } from '../api';
import { CollectionCard } from '../components/CollectionCard';
import { CollectionFormModal } from '../components/CollectionFormModal';
import { EmptyState } from '../components/EmptyState';
import { Icon } from '../components/Icon';
import { useDocumentTitle } from '../hooks';
import { useApp } from '../state/AppContext';
import type { Collection } from '../types';
import { errorMessage } from '../utils';

export function CollectionsPage() {
  const { refreshKey, refresh, pushToast } = useApp();
  const navigate = useNavigate();
  useDocumentTitle('Colecciones');

  const [collections, setCollections] = useState<Collection[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [reloadTick, setReloadTick] = useState(0);
  const [createOpen, setCreateOpen] = useState(false);

  useEffect(() => {
    let ignore = false;
    setLoading(true);
    setError(null);
    api.collections
      .list()
      .then(({ collections: list }) => {
        if (ignore) return;
        setCollections(list);
        setLoading(false);
      })
      .catch((err: unknown) => {
        if (ignore) return;
        setError(errorMessage(err, 'No se pudieron cargar las colecciones'));
        setLoading(false);
      });
    return () => {
      ignore = true;
    };
  }, [refreshKey, reloadTick]);

  const create = async (payload: { name: string; description: string }) => {
    const { collection } = await api.collections.create(payload);
    setCreateOpen(false);
    pushToast('success', `Colección «${collection.name}» creada`, 'Añade títulos desde su página o desde la ficha de cualquier medio.');
    refresh();
    navigate(`/collections/${collection.id}`);
  };

  return (
    <div className="collections-page">
      <header className="page-head">
        <div>
          <p className="eyebrow">
            <Icon name="layers" size={15} />
            Colecciones
          </p>
          <h1>Tus colecciones</h1>
          <p className="page-lead">Listas curadas por ti: maratones, favoritos, cine de verano o cualquier cosa que se te ocurra.</p>
        </div>
        <div className="page-actions">
          <button type="button" className="btn btn-primary" onClick={() => setCreateOpen(true)}>
            <Icon name="plus" size={17} />
            Nueva colección
          </button>
        </div>
      </header>

      {loading ? (
        <div className="collection-grid" aria-busy="true" aria-label="Cargando colecciones">
          {Array.from({ length: 4 }).map((_, i) => (
            <div key={i} className="skeleton collection-skeleton" />
          ))}
        </div>
      ) : error ? (
        <EmptyState
          icon="alert"
          title="No se pudieron cargar las colecciones"
          description={error}
          actions={
            <button type="button" className="btn btn-primary" onClick={() => setReloadTick((t) => t + 1)}>
              <Icon name="refresh" size={17} />
              Reintentar
            </button>
          }
        />
      ) : collections.length === 0 ? (
        <EmptyState
          icon="layers"
          title="Aún no tienes colecciones"
          description={
            <p>
              Crea una colección y ve añadiendo títulos desde la ficha de cada película o episodio, o desde la propia
              colección. Aparecerán también en la sección «Colecciones» de tu inicio.
            </p>
          }
          actions={
            <button type="button" className="btn btn-primary" onClick={() => setCreateOpen(true)}>
              <Icon name="plus" size={17} />
              Crear mi primera colección
            </button>
          }
        />
      ) : (
        <div className="collection-grid">
          {collections.map((col) => (
            <CollectionCard key={col.id} collection={col} />
          ))}
        </div>
      )}

      <CollectionFormModal
        open={createOpen}
        onClose={() => setCreateOpen(false)}
        onSubmit={create}
      />
    </div>
  );
}
