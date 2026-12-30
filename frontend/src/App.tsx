import { useEffect } from 'react';
import { BrowserRouter, Route, Routes, useLocation } from 'react-router-dom';
import { Layout } from './components/Layout';
import { MediaDetailModal } from './components/MediaDetailModal';
import { ToastViewport } from './components/ToastViewport';
import { AdminLibrariesPage } from './pages/AdminLibrariesPage';
import { CollectionDetailPage } from './pages/CollectionDetailPage';
import { CollectionsPage } from './pages/CollectionsPage';
import { HomePage } from './pages/HomePage';
import { LibraryPage } from './pages/LibraryPage';
import { NotFoundPage } from './pages/NotFoundPage';
import { PlayerPage } from './pages/PlayerPage';
import { SearchPage } from './pages/SearchPage';
import { SeriesPage } from './pages/SeriesPage';
import { SettingsPage } from './pages/SettingsPage';
import { AppProvider } from './state/AppContext';

/** Vuelve arriba al cambiar de ruta (salvo si solo cambian los parámetros de la misma página). */
function ScrollToTop() {
  const { pathname } = useLocation();
  useEffect(() => {
    window.scrollTo({ top: 0, left: 0, behavior: 'instant' as ScrollBehavior });
  }, [pathname]);
  return null;
}

export function App() {
  return (
    <BrowserRouter>
      <AppProvider>
        <ScrollToTop />
        <Routes>
          <Route path="/watch/:id" element={<PlayerPage />} />
          <Route element={<Layout />}>
            <Route index element={<HomePage />} />
            <Route path="library/:id" element={<LibraryPage />} />
            <Route path="series/:key" element={<SeriesPage />} />
            <Route path="search" element={<SearchPage />} />
            <Route path="collections" element={<CollectionsPage />} />
            <Route path="collections/:id" element={<CollectionDetailPage />} />
            <Route path="admin/libraries" element={<AdminLibrariesPage />} />
            <Route path="settings" element={<SettingsPage />} />
            <Route path="*" element={<NotFoundPage />} />
          </Route>
        </Routes>
        <MediaDetailModal />
        <ToastViewport />
      </AppProvider>
    </BrowserRouter>
  );
}
