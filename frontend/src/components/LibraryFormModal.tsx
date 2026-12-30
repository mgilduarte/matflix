import { useEffect, useState } from 'react';
import type { FormEvent } from 'react';
import type { LibraryPayload } from '../api';
import type { Library, LibraryType } from '../types';
import { cn, errorMessage } from '../utils';
import { FolderBrowserModal } from './FolderBrowserModal';
import { Icon } from './Icon';
import type { IconName } from './Icon';
import { Modal } from './Modal';

interface LibraryFormModalProps {
  open: boolean;
  library?: Library | null;
  onClose: () => void;
  onSubmit: (payload: LibraryPayload, library: Library | null) => Promise<void>;
}

const TYPE_OPTIONS: { id: LibraryType; name: string; icon: IconName; description: string }[] = [
  { id: 'movies', name: 'Películas', icon: 'film', description: 'Se muestran como películas, con carátula y año.' },
  { id: 'series', name: 'Series', icon: 'tv', description: 'Episodios S01E02 agrupados por serie y temporada.' },
  { id: 'other', name: 'Otros', icon: 'folder', description: 'Conciertos, documentales, vídeos personales…' },
];

function baseName(path: string): string {
  const clean = path.replace(/[\\/]+$/, '');
  const parts = clean.split(/[\\/]/);
  return parts[parts.length - 1] || clean;
}

export function LibraryFormModal({ open, library = null, onClose, onSubmit }: LibraryFormModalProps) {
  const editing = Boolean(library);
  const [name, setName] = useState('');
  const [type, setType] = useState<LibraryType>('movies');
  const [path, setPath] = useState('');
  const [error, setError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [browserOpen, setBrowserOpen] = useState(false);

  useEffect(() => {
    if (!open) return;
    setName(library?.name ?? '');
    setType(library?.type ?? 'movies');
    setPath(library?.path ?? '');
    setError(null);
    setSubmitting(false);
    setBrowserOpen(false);
  }, [open, library]);

  const willReset = editing && library ? type !== library.type || path !== library.path : false;

  const handleFolderSelect = (selected: string) => {
    setBrowserOpen(false);
    setPath(selected);
    setError(null);
    if (!editing && !name.trim()) setName(baseName(selected));
  };

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    if (submitting) return;
    const trimmedName = name.trim();
    const trimmedPath = path.trim();
    if (!trimmedName) {
      setError('Ponle un nombre a la biblioteca.');
      return;
    }
    if (!trimmedPath) {
      setError('Elige la carpeta que quieres indexar.');
      return;
    }
    setSubmitting(true);
    setError(null);
    try {
      await onSubmit({ name: trimmedName, type, path: trimmedPath }, library);
    } catch (err) {
      setError(errorMessage(err, 'No se pudo guardar la biblioteca'));
      setSubmitting(false);
    }
  };

  return (
    <>
      <Modal
        open={open}
        title={editing ? 'Editar biblioteca' : 'Nueva biblioteca'}
        subtitle={editing ? 'Cambia el nombre, el tipo o la carpeta indexada.' : 'Elige una carpeta montada y cómo quieres ver su contenido.'}
        onClose={() => {
          if (!submitting) onClose();
        }}
        size="md"
        footer={
          <>
            <button type="button" className="btn btn-ghost" onClick={onClose} disabled={submitting}>
              Cancelar
            </button>
            <button type="submit" form="library-form" className="btn btn-primary" disabled={submitting}>
              {submitting ? <span className="spinner spinner-sm" aria-hidden="true" /> : <Icon name={editing ? 'check' : 'plus'} size={17} />}
              {submitting ? 'Guardando…' : editing ? 'Guardar cambios' : 'Crear y escanear'}
            </button>
          </>
        }
      >
        <form id="library-form" className="form" onSubmit={submit} noValidate>
          {error ? (
            <div className="inline-alert inline-alert-error" role="alert">
              <Icon name="alert" size={18} />
              <p>{error}</p>
            </div>
          ) : null}

          <div className="field">
            <label className="field-label" htmlFor="library-name">
              Nombre
            </label>
            <input
              id="library-name"
              className="input"
              type="text"
              value={name}
              maxLength={80}
              placeholder="Mi biblioteca de películas"
              onChange={(event) => setName(event.target.value)}
              autoFocus
            />
          </div>

          <fieldset className="field">
            <legend className="field-label">Tipo de contenido</legend>
            <div className="type-options" role="radiogroup" aria-label="Tipo de biblioteca">
              {TYPE_OPTIONS.map((option) => (
                <button
                  key={option.id}
                  type="button"
                  role="radio"
                  aria-checked={type === option.id}
                  className={cn('type-option', type === option.id && 'active')}
                  onClick={() => setType(option.id)}
                >
                  <span className="type-option-icon">
                    <Icon name={option.icon} size={20} />
                  </span>
                  <span className="type-option-text">
                    <span className="type-option-name">{option.name}</span>
                    <span className="type-option-desc">{option.description}</span>
                  </span>
                  <span className="type-option-check" aria-hidden="true">
                    {type === option.id ? <Icon name="check" size={14} /> : null}
                  </span>
                </button>
              ))}
            </div>
          </fieldset>

          <div className="field">
            <span className="field-label" id="library-path-label">
              Carpeta
            </span>
            <div className="path-picker" role="group" aria-labelledby="library-path-label">
              <div className={cn('input path-input', !path && 'is-placeholder')} title={path || undefined}>
                {path || 'Ninguna carpeta seleccionada'}
              </div>
              <button type="button" className="btn btn-secondary" onClick={() => setBrowserOpen(true)}>
                <Icon name="folderOpen" size={17} />
                Explorar
              </button>
            </div>
            <p className="field-hint">
              Se indexará esta carpeta y todas sus subcarpetas. Los archivos nunca se modifican ni se mueven.
            </p>
          </div>

          {willReset ? (
            <div className="inline-alert inline-alert-info">
              <Icon name="info" size={18} />
              <p>Al cambiar la carpeta o el tipo se vacía el índice de esta biblioteca y se vuelve a escanear desde cero.</p>
            </div>
          ) : (
            <div className="inline-alert inline-alert-info">
              <Icon name="scan" size={18} />
              <p>Al guardar se lanza un escaneo automático. También se revisarán cambios periódicamente.</p>
            </div>
          )}
        </form>
      </Modal>

      <FolderBrowserModal
        open={browserOpen}
        initialPath={path || undefined}
        onClose={() => setBrowserOpen(false)}
        onSelect={handleFolderSelect}
      />
    </>
  );
}
