import { useEffect, useState } from 'react';
import { Link, useNavigate, useParams } from 'react-router-dom';
import { api } from '../api';
import { AddMediaModal } from '../components/AddMediaModal';
import { CollectionFormModal } from '../components/CollectionFormModal';
import { ConfirmDialog } from '../components/ConfirmDialog';
import { EmptyState } from '../components/EmptyState';
import { Icon } from '../components/Icon';
import { MediaCard } from '../components/MediaCard';
import { useDocumentTitle } from '../hooks';
import { useApp } from '../state/AppContext';
import type { Collection, Media } from '../types';
import { countLabel, errorMessage, formatRelative, mediaHeading } from '../utils';

export function CollectionDetailPage() {
  const { id } = useParams();
  const colId = Number(id);
  const validId = Number.isInteger(colId) && colId > 0;
  const navigate = useNavigate();
  const { refreshKey, refresh, pushToast, openMedia } = useApp();
  useDocumentTitle('Colección');

  const [col, setCol] = useState<Collection | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [reloadTick, setReloadTick] = useState(0);
  const [editOpen, setEditOpen] = useState(false);
  const [addOpen, setAddOpen] = useState(false);
  const [deleteOpen, setDeleteOpen] = useState(false);
  const [deleting, setDeleting] = useState(false);
  const [removingId, setRemovingId] = useState<number | null>(null);

  useEffect(() => {
    if (!validId) {
      setError('Colección no encontrada');
      setLoading(false);
      return;
    }
    let ignore = false;
    setLoading(true);
    setError(null);
    api.collections
      .get(colId)
      .then(({ collection }) => {
        if (ignore) return;
        setCol(collection);
        setLoading(false);
      })
      .catch((err: unknown) => {
        if (ignore) return;
        setError(errorMessage(err, 'No se pudo cargar la colección'));
        setLoading(false);
      });
    return () => {
      ignore = true;
    };
  }, [validId, colId, refreshKey, reloadTick]);

  useEffect(() => {
    if (col) document.title = `${col.name} · Matflix`;
  }, [col]);

  const edit = async (payload: { name: string; description: string }) => {
    const { collection } = await api.collections.update(colId, payload);
    setCol((prev) => (prev ? { ...prev, name: collection.name, description: collection.description } : prev));
    setEditOpen(false);
    pushToast('success', 'Colección actualizada');
    refresh();
  };

  const removeItem = async (media: Media) => {
    if (removingId !== null) return;
    setRemovingId(media.id);
    try {
      await api.collections.removeItem(colId, media.id);
      setCol((prev) => {
        if (!prev) return prev;
        const items = (prev.items ?? []).filter((item) => item.id !== media.id);
        return {
          ...prev,
          items,
          item_count: items.length,
          cover_url: items[0]?.poster_url,
        };
      });
      pushToast('info', 'Quitado de la colección', mediaHeading(media));
      refresh();
    } catch (err) {
      pushToast('error', 'No se pudo quitar el título', errorMessage(err));
    } finally {
      setRemovingId(null);
    }
  };

  const onAdded = (media: Media) => {
    setCol((prev) => {
      if (!prev) return prev;
      if ((prev.items ?? []).some((item) => item.id === media.id)) return prev;
      const items = [...(prev.items ?? []), media];
      return { ...prev, items, item_count: items.length, cover_url: prev.cover_url ?? items[0]?.poster_url };
    });
    refresh();
  };

  const confirmDelete = async () => {
    if (deleting) return;
    setDeleting(true);
    try {
      await api.collections.remove(colId);
      pushToast('success', 'Colección eliminada', 'Los archivos de tu biblioteca no se han tocado.');
      refresh();
      setDeleteOpen(false);
      navigate('/collections');
    } catch (err) {
      pushToast('error', 'No se pudo eliminar la colección', errorMessage(err));
    } finally {
      setDeleting(false);
    }
  };

  if (!validId) {
    return (
      <EmptyState
        icon="alert"
        title="Colección no encontrada"
        actions={
          <Link to="/collections" className="btn btn-primary">
            <Icon name="layers" size={17} />
            Ver colecciones
          </Link>
        }
      />
    );
  }

  if (loading && (!col || col.id !== colId)) {
    return (
      <div className="collection-detail" aria-busy="true" aria-label="Cargando colección">
        <div className="skeleton skeleton-line skeleton-line-sm" />
        <div className="skeleton collection-hero-skeleton" />
        <div className="card-grid library-grid">
          {Array.from({ length: 5 }).map((_, i) => (
            <div key={i} className="media-card-skeleton">
              <div className="skeleton media-card-skeleton-poster" />
              <div className="skeleton skeleton-line" />
              <div className="skeleton skeleton-line skeleton-line-sm" />
            </div>
          ))}
        </div>
      </div>
    );
  }

  if (error && (!col || col.id !== colId)) {
    return (
      <EmptyState
        icon="alert"
        title="No se pudo cargar la colección"
        description={error}
        actions={
          <>
            <button type="button" className="btn btn-primary" onClick={() => setReloadTick((t) => t + 1)}>
              <Icon name="refresh" size={17} />
              Reintentar
            </button>
            <Link to="/collections" className="btn btn-ghost">
              Volver a colecciones
            </Link>
          </>
        }
      />
    );
  }

  if (!col) return null;
  const items = col.items ?? [];

  return (
    <div className="collection-detail">
      <nav className="breadcrumb" aria-label="Migas de pan">
        <Link to="/collections">
          <Icon name="layers" size={15} />
          Colecciones
        </Link>
        <Icon name="chevronRight" size={14} />
        <span aria-current="page">{col.name}</span>
      </nav>

      <header className="collection-hero">
        <div className="collection-hero-bg" aria-hidden="true">
          {col.cover_url ? (
            <img src={col.cover_url} alt="" draggable={false} />
          ) : (
            <span className="collection-hero-placeholder">
              <Icon name="layers" size={72} />
            </span>
          )}
          <span className="collection-hero-shade" />
        </div>
        <div className="collection-hero-content">
          <p className="eyebrow">
            <Icon name="layers" size={15} />
            Colección
          </p>
          <h1>{col.name}</h1>
          {col.description ? (
            <p className="collection-hero-desc">{col.description}</p>
          ) : (
            <p className="collection-hero-desc muted">Sin descripción. Pulsa «Editar» para contar de qué va esta colección.</p>
          )}
          <p className="collection-hero-meta">
            {countLabel(items.length, 'título', 'títulos')}
            {col.updated_at ? ` · Actualizada ${formatRelative(col.updated_at)}` : ''}
          </p>
          <div className="collection-hero-actions">
            <button type="button" className="btn btn-primary" onClick={() => setAddOpen(true)}>
              <Icon name="plus" size={17} />
              Añadir medios
            </button>
            <button type="button" className="btn btn-glass" onClick={() => setEditOpen(true)}>
              <Icon name="pencil" size={16} />
              Editar
            </button>
            <button type="button" className="btn btn-danger-ghost" onClick={() => setDeleteOpen(true)}>
              <Icon name="trash" size={16} />
              Eliminar
            </button>
          </div>
        </div>
      </header>

      {items.length > 0 ? (
        <div className="card-grid collection-items">
          {items.map((item) => (
            <div key={item.id} className="collection-item">
              <MediaCard media={item} onOpen={openMedia} />
              <button
                type="button"
                className="collection-remove"
                onClick={() => void removeItem(item)}
                disabled={removingId !== null}
                aria-label={`Quitar ${mediaHeading(item)} de la colección`}
                title="Quitar de la colección"
              >
                {removingId === item.id ? <span className="spinner spinner-xs" aria-hidden="true" /> : <Icon name="x" size={16} />}
              </button>
            </div>
          ))}
        </div>
      ) : (
        <EmptyState
          icon="film"
          title="Esta colección está vacía"
          description="Añade películas, episodios o cualquier vídeo de tu biblioteca para empezar a llenarla."
          actions={
            <button type="button" className="btn btn-primary" onClick={() => setAddOpen(true)}>
              <Icon name="plus" size={17} />
              Añadir medios
            </button>
          }
        />
      )}

      <CollectionFormModal open={editOpen} collection={col} onClose={() => setEditOpen(false)} onSubmit={edit} />
      <AddMediaModal open={addOpen} collection={col} onClose={() => setAddOpen(false)} onAdded={onAdded} />
      <ConfirmDialog
        open={deleteOpen}
        title="Eliminar colección"
        message={
          <p>
            ¿Seguro que quieres eliminar <strong>«{col.name}»</strong>? Se borrará la lista, pero tus archivos y bibliotecas
            no se modifican.
          </p>
        }
        confirmLabel="Eliminar colección"
        busy={deleting}
        onConfirm={() => void confirmDelete()}
        onClose={() => setDeleteOpen(false)}
      />
    </div>
  );
}
