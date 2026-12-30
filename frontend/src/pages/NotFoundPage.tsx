import { Link } from 'react-router-dom';
import { Icon } from '../components/Icon';
import { useDocumentTitle } from '../hooks';

export function NotFoundPage() {
  useDocumentTitle('Página no encontrada');
  return (
    <div className="notfound-page">
      <div className="notfound-card">
        <p className="notfound-code" aria-hidden="true">
          4<span>0</span>4
        </p>
        <span className="empty-icon" aria-hidden="true">
          <Icon name="compass" size={30} />
        </span>
        <h1>Esta página no existe</h1>
        <p className="notfound-desc">
          Puede que el enlace esté mal escrito o que la biblioteca o colección que buscabas ya no esté disponible.
        </p>
        <div className="empty-actions">
          <Link to="/" className="btn btn-primary">
            <Icon name="home" size={17} />
            Volver al inicio
          </Link>
          <Link to="/search" className="btn btn-secondary">
            <Icon name="search" size={17} />
            Buscar en la biblioteca
          </Link>
        </div>
      </div>
    </div>
  );
}
