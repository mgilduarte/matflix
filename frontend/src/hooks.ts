import { useEffect, useState } from 'react';
import type { RefObject } from 'react';

/** Devuelve `value` tras `delay` ms sin cambios (para búsquedas). */
export function useDebouncedValue<T>(value: T, delay = 250): T {
  const [debounced, setDebounced] = useState(value);
  useEffect(() => {
    const id = window.setTimeout(() => setDebounced(value), delay);
    return () => window.clearTimeout(id);
  }, [value, delay]);
  return debounced;
}

/** Actualiza el título de la pestaña. */
export function useDocumentTitle(title: string) {
  useEffect(() => {
    document.title = title ? `${title} · Matflix` : 'Matflix';
  }, [title]);
}

/** Evita que el fondo haga scroll mientras un modal está abierto. */
export function useBodyScrollLock(locked: boolean) {
  useEffect(() => {
    if (!locked) return;
    const previous = document.body.style.overflow;
    document.body.style.overflow = 'hidden';
    return () => {
      document.body.style.overflow = previous;
    };
  }, [locked]);
}

/** Cierra al pulsar fuera de un contenedor (menús desplegables). */
export function useClickOutside<T extends HTMLElement>(
  ref: RefObject<T | null>,
  onOutside: () => void,
  active = true,
) {
  useEffect(() => {
    if (!active) return;
    const handler = (event: PointerEvent | MouseEvent) => {
      const el = ref.current;
      if (el && event.target instanceof Node && !el.contains(event.target)) onOutside();
    };
    const keyHandler = (event: KeyboardEvent) => {
      if (event.key === 'Escape') onOutside();
    };
    document.addEventListener('pointerdown', handler);
    document.addEventListener('keydown', keyHandler);
    return () => {
      document.removeEventListener('pointerdown', handler);
      document.removeEventListener('keydown', keyHandler);
    };
  }, [ref, onOutside, active]);
}
