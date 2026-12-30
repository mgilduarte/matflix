import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { Link, useSearchParams } from 'react-router-dom';
import { api } from '../api';
import type { LibraryPayload } from '../api';
import { ConfirmDialog } from '../components/ConfirmDialog';
import { EmptyState } from '../components/EmptyState';
import { Icon } from '../components/Icon';
import { LibraryFormModal } from '../components/LibraryFormModal';
import { useDocumentTitle } from '../hooks';
import { useApp } from '../state/AppContext';
import type { Job, Library } from '../types';
import {
  cn,
  countLabel,
  errorMessage,
  formatDateTime,
  formatRelative,
  isRunningStatus,
  libraryTypeIcon,
  libraryTypeLabel,
  pluralize,
} from '../utils';

const POLL_MS = 800;

function jobSummary(job: Job): string {
  const s = job.stats;
  const parts = [
    `${s.added} añadidos`,
    `${s.updated} actualizados`,
    `${s.removed} eliminados`,
    `${s.unchanged} sin cambios`,
  ];
  if (s.probed > 0) parts.push(`${s.probed} analizados`);
  if (s.errors > 0) parts.push(`${s.errors} con error`);
  return parts.join(' · ');
}

export function AdminLibrariesPage() {
  useDocumentTitle('Bibliotecas');
  const { refreshKey, refresh, pushToast } = useApp();
  const [params, setParams] = useSearchParams();
  const editParam = params.get('edit');

  const [libs, setLibs] = useState<Library[]>([]);
  const [loaded, setLoaded] = useState(false);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [reloadTick, setReloadTick] = useState(0);
  const [activeJobs, setActiveJobs] = useState<Record<string, Job>>({});
  const [scanAllBusy, setScanAllBusy] = useState(false);

  const [formOpen, setFormOpen] = useState(false);
  const [editing, setEditing] = useState<Library | null>(null);
  const [deleteTarget, setDeleteTarget] = useState<Library | null>(null);
  const [deleting, setDeleting] = useState(false);

  const pollingRef = useRef(false);
  const handledEditRef = useRef<string | null>(null);

  const notifyFinished = useCallback(
    (job: Job) => {
      if (job.status === 'success') {
        const extra = job.stats.errors > 0 ? ' · Algunos archivos no se pudieron leer' : '';
        pushToast('success', `«${job.library_name}» escaneada`, `${jobSummary(job)}${extra}`);
      } else if (job.status === 'error') {
        pushToast('error', `Error al escanear «${job.library_name}»`, job.error || 'El escaneo no se completó');
      }
      // Los escaneos cancelados (al editar o eliminar la biblioteca) no generan aviso:
      // el usuario ya ve el resultado de la acción que los canceló.
    },
    [pushToast],
  );

  const trackJob = useCallback((job: Job) => {
    setActiveJobs((prev) => ({ ...prev, [job.id]: job }));
  }, []);

  const untrackJobsOfLibrary = useCallback((libraryId: number) => {
    setActiveJobs((prev) => {
      let changed = false;
      const next: Record<string, Job> = {};
      for (const [id, job] of Object.entries(prev)) {
        if (job.library_id === libraryId) changed = true;
        else next[id] = job;
      }
      return changed ? next : prev;
    });
  }, []);

  // Carga de bibliotecas y trabajos en curso (incluidos los lanzados por el
  // escaneo automático, otra pestaña o "escanear todas").
  useEffect(() => {
    let ignore = false;
    api.libraries
      .list()
      .then(({ libraries }) => {
        if (ignore) return;
        setLibs(libraries);
        setLoadError(null);
        setLoaded(true);
      })
      .catch((err: unknown) => {
        if (ignore) return;
        setLoadError(errorMessage(err, 'No se pudieron cargar las bibliotecas'));
        setLoaded(true);
      });
    api.jobs
      .list(20)
      .then(({ jobs }) => {
        if (ignore) return;
        const running: Record<string, Job> = {};
        for (const job of jobs) {
          if (isRunningStatus(job.status)) running[job.id] = job;
        }
        setActiveJobs(running);
      })
      .catch(() => {
        // Si falla la lista de trabajos se conserva el estado local de sondeo.
      });
    return () => {
      ignore = true;
    };
  }, [refreshKey, reloadTick]);

  // Sondeo de los trabajos activos hasta que terminan.
  useEffect(() => {
    const ids = Object.keys(activeJobs);
    if (ids.length === 0) return;
    let cancelled = false;
    const tick = async () => {
      if (pollingRef.current) return;
      pollingRef.current = true;
      try {
        const results = await Promise.all(
          ids.map(async (id) => {
            try {
              const { job } = await api.jobs.get(id);
              return { id, job };
            } catch {
              return { id, job: null };
            }
          }),
        );
        if (cancelled) return;
        const finished: Job[] = [];
        const removeIds = new Set<string>();
        for (const result of results) {
          if (!result.job) removeIds.add(result.id);
          else if (!isRunningStatus(result.job.status)) {
            removeIds.add(result.id);
            finished.push(result.job);
          }
        }
        if (removeIds.size === 0) return;
        setActiveJobs((prev) => {
          let changed = false;
          const next = { ...prev };
          for (const id of removeIds) {
            if (id in next) {
              delete next[id];
              changed = true;
            }
          }
          return changed ? next : prev;
        });
        for (const job of finished) notifyFinished(job);
        if (finished.length > 0) refresh();
      } finally {
        pollingRef.current = false;
      }
    };
    const timer = window.setInterval(() => void tick(), POLL_MS);
    return () => {
      cancelled = true;
      window.clearInterval(timer);
    };
  }, [activeJobs, notifyFinished, refresh]);

  // Abrir el editor cuando se llega desde «Editar» de una biblioteca (?edit=ID).
  useEffect(() => {
    if (!editParam) {
      handledEditRef.current = null;
      return;
    }
    if (!loaded || handledEditRef.current === editParam) return;
    handledEditRef.current = editParam;
    const id = Number(editParam);
    const target = libs.find((lib) => lib.id === id);
    if (target) {
      setEditing(target);
      setFormOpen(true);
    } else if (!loadError) {
      pushToast('error', 'Biblioteca no encontrada', 'Puede que ya se haya eliminado.');
    }
    setParams(
      (prev) => {
        const next = new URLSearchParams(prev);
        next.delete('edit');
        return next;
      },
      { replace: true },
    );
  }, [editParam, loaded, libs, loadError, setParams, pushToast]);

  const jobsByLibrary = useMemo(() => {
    const map = new Map<number, Job>();
    for (const job of Object.values(activeJobs)) map.set(job.library_id, job);
    return map;
  }, [activeJobs]);

  const openCreate = () => {
    setEditing(null);
    setFormOpen(true);
  };

  const closeForm = () => {
    setFormOpen(false);
    setEditing(null);
  };

  const saveLibrary = async (payload: LibraryPayload, library: Library | null) => {
    if (library) {
      const { library: updated, job } = await api.libraries.update(library.id, payload);
      closeForm();
      if (job) {
        trackJob(job);
        pushToast('info', `«${updated.name}» actualizada`, 'Se ha reiniciado el índice y el escaneo está en marcha.');
      } else {
        pushToast('success', `«${updated.name}» actualizada`);
      }
    } else {
      const { library: created, job } = await api.libraries.create(payload);
      closeForm();
      if (job) {
        trackJob(job);
        pushToast('info', `«${created.name}» creada`, 'Escaneando la carpeta seleccionada…');
      } else {
        pushToast('success', `«${created.name}» creada`);
      }
    }
    refresh();
  };

  const scanOne = async (lib: Library) => {
    if (jobsByLibrary.has(lib.id)) return;
    try {
      const { job } = await api.libraries.scan(lib.id);
      if (isRunningStatus(job.status)) {
        trackJob(job);
      } else {
        notifyFinished(job);
        refresh();
      }
    } catch (err) {
      pushToast('error', 'No se pudo iniciar el escaneo', errorMessage(err));
    }
  };

  const scanAll = async () => {
    if (scanAllBusy) return;
    if (libs.length === 0) {
      pushToast('info', 'No hay bibliotecas que escanear', 'Crea una biblioteca primero.');
      return;
    }
    setScanAllBusy(true);
    try {
      const { jobs } = await api.libraries.scanAll();
      if (jobs.length === 0) {
        pushToast('info', 'No se pudo iniciar ningún escaneo');
        return;
      }
      const running = jobs.filter((job) => isRunningStatus(job.status));
      const done = jobs.filter((job) => !isRunningStatus(job.status));
      if (running.length > 0) {
        setActiveJobs((prev) => {
          const next = { ...prev };
          for (const job of running) next[job.id] = job;
          return next;
        });
        pushToast(
          'info',
          'Escaneando bibliotecas…',
          `${running.length} ${running.length === 1 ? 'biblioteca en curso' : 'bibliotecas en curso'}`,
        );
      }
      for (const job of done) notifyFinished(job);
      if (done.length > 0) refresh();
    } catch (err) {
      pushToast('error', 'No se pudo iniciar el escaneo', errorMessage(err));
    } finally {
      setScanAllBusy(false);
    }
  };

  const confirmDelete = async () => {
    const target = deleteTarget;
    if (!target || deleting) return;
    setDeleting(true);
    try {
      await api.libraries.remove(target.id);
      untrackJobsOfLibrary(target.id);
      pushToast('success', `«${target.name}» eliminada`, 'El índice se ha borrado; tus archivos no se han tocado.');
      setDeleteTarget(null);
      refresh();
    } catch (err) {
      pushToast('error', 'No se pudo eliminar la biblioteca', errorMessage(err));
    } finally {
      setDeleting(false);
    }
  };

  const totalItems = libs.reduce((sum, lib) => sum + (lib.type === 'series' ? lib.series_count : lib.item_count), 0);
  const scanningCount = Object.keys(activeJobs).length;

  return (
    <div className="admin-page">
      <header className="page-head">
        <div>
          <p className="eyebrow">
            <Icon name="library" size={15} />
            Administrar
          </p>
          <h1>Bibliotecas</h1>
          <p className="page-lead">
            Matflix indexa las carpetas que montas en el contenedor, sin mover ni modificar tus archivos. Añade una
            biblioteca por cada carpeta que quieras convertir en catálogo.
          </p>
        </div>
        <div className="page-actions">
          <button
            type="button"
            className="btn btn-secondary"
            onClick={() => void scanAll()}
            disabled={scanAllBusy || libs.length === 0}
          >
            {scanAllBusy ? <span className="spinner spinner-sm" aria-hidden="true" /> : <Icon name="scan" size={17} />}
            {scanAllBusy ? 'Iniciando…' : 'Escanear todas'}
          </button>
          <button type="button" className="btn btn-primary" onClick={openCreate}>
            <Icon name="plus" size={18} />
            Nueva biblioteca
          </button>
        </div>
      </header>

      {loaded && !loadError && libs.length > 0 ? (
        <div className="admin-summary" aria-live="polite">
          <span className="meta-chip">
            <Icon name="library" size={14} />
            {pluralize(libs.length, 'biblioteca', 'bibliotecas')}
          </span>
          <span className="meta-chip">
            <Icon name="film" size={14} />
            {pluralize(totalItems, 'título indexado', 'títulos indexados')}
          </span>
          {scanningCount > 0 ? (
            <span className="meta-chip admin-summary-live">
              <span className="spinner spinner-xs" aria-hidden="true" />
              {pluralize(scanningCount, 'escaneo en curso', 'escaneos en curso')}
            </span>
          ) : (
            <span className="meta-chip">
              <Icon name="check" size={14} />
              Sin escaneos en curso
            </span>
          )}
        </div>
      ) : null}

      {loadError ? (
        <div className="inline-alert inline-alert-error" role="alert">
          <Icon name="alert" size={18} />
          <div className="inline-alert-body">
            <p>{loadError}</p>
            <button type="button" className="btn btn-sm btn-secondary" onClick={() => setReloadTick((t) => t + 1)}>
              <Icon name="refresh" size={15} />
              Reintentar
            </button>
          </div>
        </div>
      ) : null}

      {!loaded ? (
        <div className="admin-grid" aria-busy="true" aria-label="Cargando bibliotecas">
          {Array.from({ length: 3 }).map((_, i) => (
            <div key={i} className="admin-card admin-card-skeleton">
              <div className="skeleton skeleton-line skeleton-line-lg" />
              <div className="skeleton skeleton-line skeleton-line-sm" />
              <div className="skeleton skeleton-row" />
              <div className="skeleton skeleton-row" />
              <div className="skeleton skeleton-button" />
            </div>
          ))}
        </div>
      ) : loadError ? null : libs.length === 0 ? (
        <EmptyState
          icon="library"
          title="Todavía no hay bibliotecas"
          description={
            <p>
              Una biblioteca es una carpeta de medios asociada a un tipo de contenido. Pulsa «Nueva biblioteca» para
              explorar las rutas montadas (por ejemplo <code>/media</code>), elegir una carpeta y empezar a indexar.
            </p>
          }
          actions={
            <>
              <button type="button" className="btn btn-primary" onClick={openCreate}>
                <Icon name="plus" size={17} />
                Nueva biblioteca
              </button>
              <Link to="/settings?tab=sistema" className="btn btn-ghost">
                <Icon name="server" size={17} />
                Ver rutas montadas
              </Link>
            </>
          }
        />
      ) : (
        <div className="admin-grid">
          {libs.map((lib) => {
            const runningJob = jobsByLibrary.get(lib.id);
            const scanning = Boolean(runningJob);
            const failed = !scanning && lib.last_scan_status === 'error';
            const countText =
              lib.type === 'series'
                ? `${countLabel(lib.series_count, 'serie', 'series')} · ${countLabel(lib.item_count, 'episodio', 'episodios')}`
                : pluralize(lib.item_count, 'título', 'títulos');
            return (
              <article key={lib.id} className={cn('admin-card', scanning && 'is-scanning')}>
                <div className="admin-card-head">
                  <span className={cn('admin-card-icon', `admin-card-icon-${lib.type}`)}>
                    <Icon name={libraryTypeIcon(lib.type)} size={24} />
                  </span>
                  <div className="admin-card-title">
                    <h2>{lib.name}</h2>
                    <p>
                      {libraryTypeLabel(lib.type)} · {countText}
                    </p>
                  </div>
                  {scanning ? (
                    <span className="badge badge-primary">
                      <span className="spinner spinner-xs" aria-hidden="true" />
                      Escaneando
                    </span>
                  ) : failed ? (
                    <span className="badge badge-danger">Error</span>
                  ) : lib.last_scan_at ? (
                    <span className="badge badge-success">
                      <Icon name="check" size={12} />
                      Al día
                    </span>
                  ) : (
                    <span className="badge">Sin escanear</span>
                  )}
                </div>

                <p className="admin-card-path" title={lib.path}>
                  <Icon name="hardDrive" size={15} />
                  <code>{lib.path}</code>
                </p>

                <dl className="admin-card-stats">
                  <div>
                    <dt>Tipo</dt>
                    <dd>{libraryTypeLabel(lib.type)}</dd>
                  </div>
                  <div>
                    <dt>Último escaneo</dt>
                    <dd title={lib.last_scan_at ? formatDateTime(lib.last_scan_at) : undefined}>
                      {lib.last_scan_at ? formatRelative(lib.last_scan_at) : 'Nunca'}
                    </dd>
                  </div>
                </dl>

                {scanning && runningJob ? (
                  <p className="admin-card-status is-scanning" role="status">
                    <span className="spinner spinner-xs" aria-hidden="true" />
                    Escaneando archivos y analizando vídeos nuevos…
                  </p>
                ) : failed && lib.last_scan_error ? (
                  <p className="admin-card-status is-error" role="alert">
                    <Icon name="alert" size={15} />
                    <span>El último escaneo falló: {lib.last_scan_error}</span>
                  </p>
                ) : lib.last_scan_at ? (
                  <p className="admin-card-status">
                    <Icon name="clock" size={15} />
                    <span>Actualizada {formatRelative(lib.last_scan_at)}</span>
                  </p>
                ) : null}

                <div className="admin-card-actions">
                  <button
                    type="button"
                    className="btn btn-secondary btn-sm"
                    onClick={() => void scanOne(lib)}
                    disabled={scanning}
                  >
                    {scanning ? <span className="spinner spinner-sm" aria-hidden="true" /> : <Icon name="scan" size={15} />}
                    {scanning ? 'Escaneando…' : 'Escanear'}
                  </button>
                  <Link to={`/library/${lib.id}`} className="btn btn-ghost btn-sm">
                    <Icon name="eye" size={15} />
                    Abrir
                  </Link>
                  <span className="admin-card-actions-spacer" />
                  <button
                    type="button"
                    className="icon-btn admin-action-icon"
                    onClick={() => {
                      setEditing(lib);
                      setFormOpen(true);
                    }}
                    title="Editar biblioteca"
                    aria-label={`Editar ${lib.name}`}
                  >
                    <Icon name="pencil" size={16} />
                  </button>
                  <button
                    type="button"
                    className="icon-btn admin-action-icon admin-action-danger"
                    onClick={() => setDeleteTarget(lib)}
                    title="Eliminar biblioteca"
                    aria-label={`Eliminar ${lib.name}`}
                  >
                    <Icon name="trash" size={16} />
                  </button>
                </div>
              </article>
            );
          })}
        </div>
      )}

      <div className="inline-alert inline-alert-info admin-note">
        <Icon name="info" size={18} />
        <div className="inline-alert-body">
          <p>
            Los escaneos detectan archivos nuevos, modificados y eliminados. También se ejecutan automáticamente al
            arrancar y cada cierto tiempo (<code>MATFLIX_SCAN_ON_START</code> y <code>MATFLIX_SCAN_INTERVAL</code>).
            Las rutas visibles aquí son las del contenedor; el montaje real se configura en <code>docker-compose.yml</code>.
          </p>
        </div>
      </div>

      <LibraryFormModal
        open={formOpen}
        library={editing}
        onClose={closeForm}
        onSubmit={saveLibrary}
      />

      <ConfirmDialog
        open={deleteTarget !== null}
        title="Eliminar biblioteca"
        message={
          deleteTarget ? (
            <p>
              ¿Seguro que quieres eliminar <strong>«{deleteTarget.name}»</strong>? Se borrará su índice y el progreso
              de visionado asociado a sus títulos, pero <strong>los archivos de tu NAS no se modifican</strong>. Si el
              escaneo está en curso, se cancelará.
            </p>
          ) : null
        }
        confirmLabel="Eliminar biblioteca"
        busy={deleting}
        onConfirm={() => void confirmDelete()}
        onClose={() => {
          if (!deleting) setDeleteTarget(null);
        }}
      />
    </div>
  );
}
