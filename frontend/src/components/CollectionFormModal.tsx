import { useEffect, useState } from 'react';
import type { FormEvent } from 'react';
import type { Collection } from '../types';
import { errorMessage } from '../utils';
import { Icon } from './Icon';
import { Modal } from './Modal';

interface CollectionFormModalProps {
  open: boolean;
  collection?: Collection | null;
  onClose: () => void;
  onSubmit: (payload: { name: string; description: string }) => Promise<void>;
}

export function CollectionFormModal({ open, collection = null, onClose, onSubmit }: CollectionFormModalProps) {
  const editing = Boolean(collection);
  const [name, setName] = useState('');
  const [description, setDescription] = useState('');
  const [error, setError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);

  useEffect(() => {
    if (!open) return;
    setName(collection?.name ?? '');
    setDescription(collection?.description ?? '');
    setError(null);
    setSubmitting(false);
  }, [open, collection]);

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    if (submitting) return;
    const trimmed = name.trim();
    if (!trimmed) {
      setError('Ponle un nombre a la colección.');
      return;
    }
    if (description.length > 500) {
      setError('La descripción no puede superar 500 caracteres.');
      return;
    }
    setSubmitting(true);
    setError(null);
    try {
      await onSubmit({ name: trimmed, description: description.trim() });
    } catch (err) {
      setError(errorMessage(err, 'No se pudo guardar la colección'));
      setSubmitting(false);
    }
  };

  return (
    <Modal
      open={open}
      title={editing ? 'Editar colección' : 'Nueva colección'}
      subtitle={editing ? 'Cambia el nombre o la descripción.' : 'Agrupa los títulos que quieras y añádelos después.'}
      onClose={() => {
        if (!submitting) onClose();
      }}
      size="md"
      footer={
        <>
          <button type="button" className="btn btn-ghost" onClick={onClose} disabled={submitting}>
            Cancelar
          </button>
          <button type="submit" form="collection-form" className="btn btn-primary" disabled={submitting}>
            {submitting ? <span className="spinner spinner-sm" aria-hidden="true" /> : <Icon name={editing ? 'check' : 'plus'} size={17} />}
            {submitting ? 'Guardando…' : editing ? 'Guardar cambios' : 'Crear colección'}
          </button>
        </>
      }
    >
      <form id="collection-form" className="form" onSubmit={submit} noValidate>
        {error ? (
          <div className="inline-alert inline-alert-error" role="alert">
            <Icon name="alert" size={18} />
            <p>{error}</p>
          </div>
        ) : null}
        <div className="field">
          <label className="field-label" htmlFor="collection-name">
            Nombre
          </label>
          <input
            id="collection-name"
            className="input"
            type="text"
            value={name}
            maxLength={80}
            placeholder="Maratón de ciencia ficción"
            onChange={(event) => setName(event.target.value)}
            autoFocus
          />
        </div>
        <div className="field">
          <div className="field-label-row">
            <label className="field-label" htmlFor="collection-description">
              Descripción <span className="optional">(opcional)</span>
            </label>
            <span className="char-count">{description.length}/500</span>
          </div>
          <textarea
            id="collection-description"
            className="input textarea"
            rows={4}
            value={description}
            maxLength={500}
            placeholder="¿Qué tienen en común estos títulos?"
            onChange={(event) => setDescription(event.target.value)}
          />
        </div>
      </form>
    </Modal>
  );
}
