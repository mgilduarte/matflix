import { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { api, waitForJob } from '../api';
import { CollectionCard } from '../components/CollectionCard';
import { EmptyState } from '../components/EmptyState';
import { FeaturedHero } from '../components/FeaturedHero';
import { Icon } from '../components/Icon';
import { LibraryCard } from '../components/LibraryCard';
import { MediaCard } from '../components/MediaCard';
import { SectionRow } from '../components/SectionRow';
import { SeriesCard } from '../components/SeriesCard';
import { useDocumentTitle } from '../hooks';
import { useApp } from '../state/AppContext';
import type { Collection, HomeResponse, Library, Media, SeriesCard as SeriesCardType } from '../types';
import { errorMessage } from '../utils';

function HomeSkeleton() {
  return (
    <div className="home-skeleton" aria-label="Cargando inicio" aria-busy="true">
      <div className="skeleton home-skeleton-hero" />
      <div className="home-skeleton-row">
        <div className="skeleton skeleton-line skeleton-line-lg" />
        <div className="home-skeleton-cards">
          {Array.from({ length: 6 }).map((_, i) => (
            <div key={i} className="home-skeleton-card">
              <div className="skeleton home-skeleton-poster" />
              <div className="skeleton skeleton-line" />
              <div className="skeleton skeleton-line skeleton-line-sm" />
            </div>
          ))}
        </div>
      </div>
    </div>
  );
}

export function HomePage() {
  const { activeProfile, refreshKey, libraries, librariesLoaded, refresh, openMedia, pushToast } = useApp();
  useDocumentTitle('');
  const profileId = activeProfile?.id ?? 0;

  const [home, setHome] = useState<HomeResponse | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [reloadTick, setReloadTick] = useState(0);
  const [scanningAll, setScanningAll] = useState(false);

  useEffect(() => {
    if (!profileId) return;
    let ignore = false;
    setLoading(true);
    setError(null);
    setHome((prev) => (prev && prev.profile_id !== profileId ? null : prev));
    api
      .home(profileId)
      .then((res) => {
        if (ignore) return;
        setHome(res);
        setLoading(false);
      })
      .catch((err: unknown) => {
        if (ignore) return;
        setError(errorMessage(err, 'No se pudo cargar el inicio'));
        setLoading(false);
      });
    return () => {
      ignore = true;
    };
  }, [profileId, refreshKey, reloadTick]);

  const scanAll = async () => {
    if (scanningAll) return;
    setScanningAll(true);
    try {
      const { jobs } = await api.libraries.scanAll();
      if (jobs.length === 0) {
        pushToast('info', 'No hay bibliotecas que escanear', 'Añade una biblioteca para empezar.');
        return;
      }
      pushToast('info', 'Escaneando bibliotecas…', `${jobs.length} ${jobs.length === 1 ? 'biblioteca en curso' : 'bibliotecas en curso'}`);
      const finished = await Promise.all(jobs.map((job) => waitForJob(job.id).catch(() => null)));
      const valid = finished.filter((j): j is NonNullable<typeof j> => j !== null);
      const failed = valid.filter((j) => j.status !== 'success');
      const added = valid.reduce((sum, j) => sum + j.stats.added, 0);
      const updated = valid.reduce((sum, j) => sum + j.stats.updated, 0);
      if (failed.length > 0) {
        pushToast('error', 'Algún escaneo ha fallado', failed.map((j) => `${j.library_name}: ${j.error ?? j.status}`).join(' · '));
      } else {
        pushToast('success', 'Escaneo completado', `${added} añadidos · ${updated} actualizados`);
      }
      refresh();
      setReloadTick((t) => t + 1);
    } catch (err) {
      pushToast('error', 'No se pudo iniciar el escaneo', errorMessage(err));
    } finally {
      setScanningAll(false);
    }
  };

  // Primera vez: sin bibliotecas configuradas.
  if (librariesLoaded && libraries.length === 0) {
    return (
      <div className="onboarding">
        <div className="onboarding-copy">
          <p className="eyebrow">
            <Icon name="sparkles" size={15} />
            Bienvenido, {activeProfile?.name}
          </p>
          <h1>
            Tu cine en casa, <span className="text-gradient">ligero y a tu manera</span>
          </h1>
          <p className="onboarding-lead">
            Matflix indexa las carpetas de tu NAS y las presenta como una mediateca moderna. Sin transcodificar, sin
            sobrecarga: tus archivos se reproducen tal cual están.
          </p>
          <ol className="onboarding-steps">
            <li>
              <span className="step-num">1</span>
              <div>
                <strong>Explora tus medios</strong>
                <p>Elige una carpeta dentro de <code>/media</code>, montada en solo lectura.</p>
              </div>
            </li>
            <li>
              <span className="step-num">2</span>
              <div>
                <strong>Elige el tipo</strong>
                <p>Películas, Series u Otros. Matflix detecta títulos, años y episodios automáticamente.</p>
              </div>
            </li>
            <li>
              <span className="step-num">3</span>
              <div>
                <strong>Disfruta con Direct Play</strong>
                <p>Streaming con soporte de Range, progreso por perfil y un aspecto 100 % configurable.</p>
              </div>
            </li>
          </ol>
          <div className="onboarding-actions">
            <Link to="/admin/libraries" className="btn btn-primary btn-lg">
              <Icon name="plus" size={18} />
              Añadir tu primera biblioteca
            </Link>
            <Link to="/settings" className="btn btn-glass btn-lg">
              <Icon name="palette" size={18} />
              Personalizar aspecto
            </Link>
          </div>
        </div>
        <div className="onboarding-art" aria-hidden="true">
          <div className="poster-stack">
            <div className="poster-ghost poster-ghost-1">
              <Icon name="tv" size={30} />
            </div>
            <div className="poster-ghost poster-ghost-2">
              <Icon name="film" size={30} />
            </div>
            <div className="poster-ghost poster-ghost-3">
              <span className="poster-ghost-play">
                <Icon name="play" size={26} />
              </span>
            </div>
          </div>
        </div>
      </div>
    );
  }

  const showSkeleton = (!librariesLoaded && !home) || (loading && (!home || home.profile_id !== profileId));

  if (showSkeleton) return <HomeSkeleton />;

  if (error) {
    return (
      <EmptyState
        icon="alert"
        title="No se pudo cargar el inicio"
        description={error}
        actions={
          <>
            <button type="button" className="btn btn-primary" onClick={() => setReloadTick((t) => t + 1)}>
              <Icon name="refresh" size={17} />
              Reintentar
            </button>
            <button type="button" className="btn btn-ghost" onClick={refresh}>
              Recargar todo
            </button>
          </>
        }
      />
    );
  }

  const sections = home?.sections ?? [];

  if (sections.length === 0) {
    return (
      <EmptyState
        icon="film"
        title="Todavía no hay nada que mostrar"
        description={
          <p>
            Matflix puede estar escaneando tus bibliotecas o las carpetas aún no contienen vídeos compatibles (.mkv, .mp4,
            .avi, .webm…). También puedes revisar las secciones activas en los ajustes de inicio.
          </p>
        }
        actions={
          <>
            <button type="button" className="btn btn-primary" onClick={() => void scanAll()} disabled={scanningAll}>
              {scanningAll ? <span className="spinner spinner-sm" aria-hidden="true" /> : <Icon name="scan" size={17} />}
              {scanningAll ? 'Escaneando…' : 'Escanear todas las bibliotecas'}
            </button>
            <Link to="/admin/libraries" className="btn btn-secondary">
              <Icon name="library" size={17} />
              Gestionar bibliotecas
            </Link>
            <Link to="/settings?tab=inicio" className="btn btn-ghost">
              <Icon name="layout" size={17} />
              Secciones de inicio
            </Link>
          </>
        }
      />
    );
  }

  return (
    <div className="home-page">
      {sections.map((section) => {
        switch (section.id) {
          case 'featured': {
            const items = section.items as Media[];
            if (!items.length) return null;
            return <FeaturedHero key={section.id} media={items[0]} onOpen={() => openMedia(items[0].id)} />;
          }
          case 'libraries': {
            const items = section.items as Library[];
            return (
              <SectionRow key={section.id} title={section.title} layout="grid">
                {items.map((lib) => (
                  <LibraryCard key={lib.id} library={lib} />
                ))}
              </SectionRow>
            );
          }
          case 'collections': {
            const items = section.items as Collection[];
            return (
              <SectionRow key={section.id} title={section.title} layout={section.layout === 'grid' ? 'grid' : 'carousel'}>
                {items.map((col) => (
                  <CollectionCard key={col.id} collection={col} />
                ))}
              </SectionRow>
            );
          }
          case 'series': {
            const items = section.items as SeriesCardType[];
            return (
              <SectionRow key={section.id} title={section.title} layout={section.layout === 'grid' ? 'grid' : 'carousel'}>
                {items.map((series) => (
                  <SeriesCard key={series.key} series={series} />
                ))}
              </SectionRow>
            );
          }
          default: {
            // continue-watching, recently-added, movies
            const items = section.items as Media[];
            return (
              <SectionRow key={section.id} title={section.title} layout={section.layout === 'grid' ? 'grid' : 'carousel'}>
                {items.map((media) => (
                  <MediaCard key={media.id} media={media} onOpen={openMedia} />
                ))}
              </SectionRow>
            );
          }
        }
      })}
    </div>
  );
}
