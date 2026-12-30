import { createPortal } from 'react-dom';
import { useApp } from '../state/AppContext';
import { Icon } from './Icon';
import type { IconName } from './Icon';

const ICONS: Record<string, IconName> = { success: 'check', error: 'alert', info: 'info' };

export function ToastViewport() {
  const { toasts, dismissToast } = useApp();
  if (toasts.length === 0) return null;
  return createPortal(
    <div className="toast-viewport" aria-live="polite" aria-atomic="false">
      {toasts.map((toast) => (
        <div key={toast.id} className={`toast toast-${toast.kind}`} role={toast.kind === 'error' ? 'alert' : 'status'}>
          <span className="toast-icon">
            <Icon name={ICONS[toast.kind] ?? 'info'} size={17} />
          </span>
          <div className="toast-content">
            <p className="toast-title">{toast.title}</p>
            {toast.message ? <p className="toast-message">{toast.message}</p> : null}
          </div>
          <button type="button" className="icon-btn toast-close" onClick={() => dismissToast(toast.id)} aria-label="Descartar aviso">
            <Icon name="x" size={16} />
          </button>
        </div>
      ))}
    </div>,
    document.body,
  );
}
