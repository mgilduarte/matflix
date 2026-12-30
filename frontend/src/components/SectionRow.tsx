import { useCallback, useEffect, useRef, useState } from 'react';
import type { ReactNode } from 'react';
import { Icon } from './Icon';

interface SectionRowProps {
  title: string;
  subtitle?: string;
  layout: 'carousel' | 'grid';
  children: ReactNode;
  className?: string;
}

export function SectionRow({ title, subtitle, layout, children, className }: SectionRowProps) {
  const trackRef = useRef<HTMLDivElement>(null);
  const [canLeft, setCanLeft] = useState(false);
  const [canRight, setCanRight] = useState(false);

  const update = useCallback(() => {
    const el = trackRef.current;
    if (!el) return;
    const max = el.scrollWidth - el.clientWidth;
    setCanLeft(el.scrollLeft > 4);
    setCanRight(max > 4 && el.scrollLeft < max - 4);
  }, []);

  useEffect(() => {
    if (layout !== 'carousel') return;
    const el = trackRef.current;
    if (!el) return;
    update();
    el.addEventListener('scroll', update, { passive: true });
    const observer = new ResizeObserver(update);
    observer.observe(el);
    window.addEventListener('resize', update);
    return () => {
      el.removeEventListener('scroll', update);
      observer.disconnect();
      window.removeEventListener('resize', update);
    };
  }, [layout, update]);

  const scrollByDir = (dir: -1 | 1) => {
    const el = trackRef.current;
    if (!el) return;
    el.scrollBy({ left: dir * Math.max(260, el.clientWidth * 0.8), behavior: 'smooth' });
  };

  return (
    <section className={`home-section ${className ?? ''}`} aria-label={title}>
      <div className="section-head">
        <div>
          <h2 className="section-title">{title}</h2>
          {subtitle ? <p className="section-subtitle">{subtitle}</p> : null}
        </div>
        {layout === 'carousel' && (canLeft || canRight) ? (
          <div className="section-arrows">
            <button
              type="button"
              className="icon-btn section-arrow"
              onClick={() => scrollByDir(-1)}
              disabled={!canLeft}
              aria-label={`Desplazar ${title} a la izquierda`}
            >
              <Icon name="chevronLeft" size={19} />
            </button>
            <button
              type="button"
              className="icon-btn section-arrow"
              onClick={() => scrollByDir(1)}
              disabled={!canRight}
              aria-label={`Desplazar ${title} a la derecha`}
            >
              <Icon name="chevronRight" size={19} />
            </button>
          </div>
        ) : null}
      </div>
      {layout === 'carousel' ? (
        <div className="carousel" ref={trackRef}>
          {children}
        </div>
      ) : (
        <div className="card-grid">{children}</div>
      )}
    </section>
  );
}
