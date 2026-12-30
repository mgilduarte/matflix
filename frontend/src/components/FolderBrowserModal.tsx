import { useCallback, useEffect, useRef, useState } from 'react';
import { api } from '../api';
import type { FSBrowse, FSRoot } from '../types';
import { cn, errorMessage } from '../utils';
import { Icon } from './Icon';
import { Modal } from './Modal';

interface FolderBrowserModalProps {
  open: boolean;
  initialPath?: string;
  onSelect: (path: string) => void;
  onClose: () => void;
}

export function FolderBrowserModal({ open, initialPath, onSelect, onClose }: FolderBrowserModalProps) {
  const [data, setData] = useState<FSBrowse | null>(null);
  const [roots, setRoots] = useState<FSRoot[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const seqRef = useRef(0);

  const load = useCallback(async (target?: string, keepData = false) => {
    const seq = ++seqRef.current;
    setLoading(true);
    setError(null);
    if (!keepData) setData(null);
    try {
      const res = await api.fs.browse(target);
      if (seq !== seqRef.current) return;
      setData(res);
      setRoots(res.roots);
    } catch (err) {
      if (seq !== seqRef.current) return;
      setError(errorMessage(err, 'No se pudo abrir la carpeta'));
    } finally {
      if (seq === seqRef.current) setLoading(false);
    }
  }, []);

  useEffect(() => {
    if (!open) return;
    setData(null);
    setError(null);
    void load(initialPath || undefined);
    api.fs
      .roots()
      .then(({ roots: list }) => {
        if (seqRef.current >= 0) setRoots(list);
      })
      .catch(() => {
        /* el error principal ya lo muestra browse */
      });
    return () => {
      seqRef.current += 1;
    };
  }, [open, initialPath, load]);

  const go = (target: string) => {
    if (loading) return;
    void load(target, true);
  };

  return (
    <Modal
      open={open}
      title="Explorar carpetas"
      subtitle="Elige una carpeta dentro de los medios montados en el contenedor (solo lectura)."
      onClose={onClose}
      size="lg"
      footer={
        <>
          <button type="button" className="btn btn-ghost" onClick={onClose}>
            Cancelar
          </button>
          <button
            type="button"
            className="btn btn-primary"
            disabled={!data || loading}
            onClick={() => {
              if (data) onSelect(data.path);
            }}
          >
            <Icon name="check" size={17} />
            Seleccionar esta carpeta
          </button>
        </>
      }
    >
      <div className="folder-browser">
        {roots.length > 0 ? (
          <div className="folder-roots" aria-label="Rutas de medios">
            {roots.map((root) => {
              const active = Boolean(data?.is_root && data.root.path === root.path);
              return (
                <button
                  key={root.path}
                  type="button"
                  className={cn('chip-btn', active && 'active')}
                  disabled={!root.exists || loading}
                  title={root.exists ? root.path : 'Esta ruta no existe dentro del contenedor'}
                  onClick={() => go(root.path)}
                >
                  <Icon name="hardDrive" size={15} />
                  {root.label}
                  {!root.exists ? <span className="chip-note">no disponible</span> : null}
                </button>
              );
            })}
          </div>
        ) : null}

        {error ? (
          <div className="inline-alert inline-alert-error" role="alert">
            <Icon name="alert" size={18} />
            <div className="inline-alert-body">
              <p>{error}</p>
              {!data ? (
                <button type="button" className="btn btn-sm btn-secondary" onClick={() => void load(undefined)}>
                  <Icon name="refresh" size={15} />
                  Reintentar
                </button>
              ) : null}
            </div>
          </div>
        ) : null}

        {!data && loading ? (
          <div className="folder-skeleton" aria-label="Cargando carpetas">
            {Array.from({ length: 5 }).map((_, i) => (
              <div key={i} className="skeleton skeleton-row" />
            ))}
          </div>
        ) : null}

        {!data && !loading && !error ? (
          <div className="folder-empty">No hay carpetas disponibles.</div>
        ) : null}

        {data ? (
          <>
            <div className="path-bar">
              <span className="path-label">Carpeta actual</span>
              <code className="path-value" title={data.path}>
                {data.path}
              </code>
              <button
                type="button"
                className="btn btn-sm btn-secondary"
                disabled={!data.parent || loading}
                onClick={() => data.parent && go(data.parent)}
              >
                <Icon name="arrowLeft" size={15} />
                Subir
              </button>
            </div>
            <p className="folder-hint">
              <Icon name="info" size={15} />
              <span>
                {data.video_files > 0
                  ? `${data.video_files} ${data.video_files === 1 ? 'vídeo directamente' : 'vídeos directamente'} en esta carpeta. `
                  : 'No hay vídeos directamente en esta carpeta. '}
                Se escanean también sus subcarpetas; los archivos de vídeo no se listan aquí.
              </span>
            </p>
            <div className={cn('folder-list', loading && 'is-loading')} aria-busy={loading}>
              {data.entries.length === 0 ? (
                <div className="folder-empty">
                  <Icon name="folder" size={22} />
                  <span>Esta carpeta no tiene subcarpetas.</span>
                </div>
              ) : (
                data.entries.map((entry) => (
                  <button key={entry.path} type="button" className="folder-row" onClick={() => go(entry.path)} disabled={loading}>
                    <span className="folder-row-icon">
                      <Icon name="folder" size={19} />
                    </span>
                    <span className="folder-row-name">{entry.name}</span>
                    <Icon name="chevronRight" size={17} />
                  </button>
                ))
              )}
              {loading ? (
                <div className="folder-loading" aria-hidden="true">
                  <span className="spinner spinner-sm" />
                </div>
              ) : null}
            </div>
          </>
        ) : null}
      </div>
    </Modal>
  );
}
