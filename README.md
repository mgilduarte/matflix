# Matflix

**Matflix** es una alternativa ligera y altamente personalizable a Jellyfin, diseñada para ejecutarse en un contenedor Docker dentro de un NAS (ej. Ugreen DH2300). Prioriza el **Direct Play**, el bajo consumo de recursos y una experiencia visual moderna.

---

## Estado Actual

| Componente | Estado |
|------------|--------|
| Backend (API, scanner, streaming) | ✅ MVP funcional |
| Frontend (React + Vite) | ✅ MVP funcional |
| Docker (multi-stage) | ✅ Listo para compilar |
| TMDB Metadata | 🔄 En desarrollo |
| Transcoding (ARM Rockchip) | ⏳ Próximo módulo |
| Autenticación PIN | ⏳ Próximo módulo |

---

## Arquitectura y Stack

| Capa | Tecnología | Justificación |
|------|------------|---------------|
| Backend | **Go 1.22** (`net/http`) | Bajo consumo de RAM/CPU, binario estático para ARM64 |
| Base de datos | **SQLite (pure-Go)** | Sin daemon externa, caché local de metadatos + posters |
| Streaming | **Range/HEAD + Direct Play** | `http.ServeContent` gestiona encabezados HTTP 206 |
| Transcoding (futuro) | **FFmpeg + Rockchip-vcodec** | Hardware acceleration para ARM Cortex-A55 |
| Frontend | **React 19 + Vite** | SPA con temas, secciones personalizables |
| Seguridad | **Sin auth LAN** (PIN opcional en futuro) | Acceso local sin OAuth/services externos |

---

## Estructura del Repositorio

```
matflix/
├── cmd/
│   └── matflix/main.go          # Punto de entrada binario
├── internal/
│   ├── api/                     # Handlers HTTP REST
│   ├── config/                  # Carga de variables de entorno
│   ├── fsguard/                 # Protección de rutas (symlinks)
│   ├── jobs/                    # Jobs en background (escaneo)
│   ├── scanner/                 # Indexador con ffprobe
│   ├── store/                   # SQLite + ORM
│   └── tmdb/                    # Cliente TMDB (opcional)
├── frontend/
│   └── src/                     # React + TypeScript
├── web/
│   └── dist/                    # Build frontend → embed en Go
├── docker/
│   └── entrypoint.sh            # chown + PUID/PGID + su-exec
├── Dockerfile
├── docker-compose.yml
├── .env.example
├── .gitignore
├── .dockerignore
└── README.md
```

---

## Docker Compose

### Archivo `.env`

```bash
MATFLIX_PORT=8088
TZ=Europe/Madrid
PUID=1000
PGID=1000
MATFLIX_MEDIA_ROOTS=Cine=/media/Cine,Downloads=/media/Downloads
MATFLIX_MEDIA_PATH=/volume1/Cine
MATFLIX_DOWNLOADS_PATH=/volume1/Downloads
MATFLIX_DATA_PATH=./matflix-data
MATFLIX_SCAN_ON_START=true
MATFLIX_SCAN_INTERVAL=6h
TMDB_API_KEY=...               # opcional
```

### Archivo `docker-compose.yml`

```yaml
version: "3.9"
services:
  matflix:
    build: .
    container_name: matflix
    restart: unless-stopped
    ports:
      - "${MATFLIX_PORT:-8088}:8080"
    environment:
      - TZ=${TZ:-Europe/Madrid}
      - PUID=${PUID:-1000}
      - PGID=${PGID:-1000}
      - MATFLIX_MEDIA_ROOTS=${MATFLIX_MEDIA_ROOTS:-/media}
      - MATFLIX_DATA_DIR=/data
      - MATFLIX_SCAN_ON_START=${MATFLIX_SCAN_ON_START:-true}
      - MATFLIX_SCAN_INTERVAL=${MATFLIX_SCAN_INTERVAL:-6h}
      - MATFLIX_ADDR=:8080
      - MATFLIX_FFPROBE=ffprobe
      - MATFLIX_FFMPEG=ffmpeg
    volumes:
      - "${MATFLIX_MEDIA_PATH:-/volume1/Cine}:/media/Cine:ro"
      - "${MATFLIX_DOWNLOADS_PATH:-/volume1/Downloads}:/media/Downloads:ro"
      - "${MATFLIX_DATA_PATH:-./matflix-data}:/data"
      # - "/dev/dri:/dev/dri:rw"  # para transcoding futuro
    stop_grace_period: 30s
    healthcheck:
      test: ["CMD", "wget", "-q", "-O-", "http://localhost:8080/api/health"]
      interval: 30s
      timeout: 5s
     Retries: 3
```

---

## Uso

### 1. Construye e inicia el contenedor

```bash
docker compose up -d --build
```

### 2. Accede a la interfaz

Abre `http://NAS_IP:8088` en tu navegador.

### 3. Añade bibliotecas

1. En la pantalla de bienvenida, pulsa **«Añadir tu primera biblioteca»**.
2. Usa el explorador de carpetas para navegar a `/media/Cine` (o la ruta que configures).
3. Elige el tipo: **Películas**, **Series** o **Otros**.
4. Guarda → el escaneo comenzará automáticamente.

---

## API REST

| Endpoint | Método | Descripción |
|----------|--------|-------------|
| `/api/health` | GET | Health check con versión y soporte Direct Play/Transcoding |
| `/api/system/info` | GET | Información del servidor (CPU, RAM, ffmpeg/ffprobe, hardware) |
| `/api/fs/roots` | GET | Lista de rutas de media configuradas |
| `/api/fs/browse?path=` | GET | Navegación por carpetas (solo directorios) |
| `/api/libraries` | POST | Crear nueva biblioteca |
| `/api/libraries/{id}` | PATCH | Editar nombre/tipo/ruta |
| `/api/libraries/{id}` | DELETE | Eliminar biblioteca |
| `/api/libraries/{id}/scan` | POST | Escaneo forzado a una biblioteca |
| `/api/libraries/scan-all` | POST | Escaneo de todas las bibliotecas |
| `/api/libraries/{id}/items` | GET | Listar títulos indexados (paginado) |
| `/api/media/{id}/stream` | GET | Video file con Range streaming |
| `/api/media/{id}` | GET | Metadatos del medio |
| `/api/series/{key}` | GET | Detalles de serie con temporadas |
| `/api/search?q=` | GET | Búsqueda global |
| `/api/profiles` | GET | Listar perfiles |
| `/api/profiles` | POST | Crear perfil nuevo |
| `/api/profiles/{id}` | PATCH | Editar nombre/color/avatar |
| `/api/progress` | PUT | Guardar progreso de reproducción |
| `/api/collections` | POST | Crear colección |
| `/api/collections/{id}/items` | POST | Añadir medio a colección |

---

## Personalización

### Apariencia

- Accede a **Ajustes → Apariencia**.
- Cambia: color principal, color secundario, fondo (oscuro/AMOLED/translúcido), tipografía, tamaño de carátulas, radio y blur.
- **CSS personalizado**: campo libre con variables disponibles (`--primary`, `--secondary`, `--radius`, `--blur`, `--bg-base`, `--poster-w`, `--font-sans`).

### Inicio (Home)

- **Ajustes → Inicio**: activa/desactiva secciones, cambia layout (carrusel/cuadrícula), reordena con drag-and-drop o botones arriba/abajo.
- Secciones por defecto: Destacado, Continuar viendo, Añadidos recientemente, Bibliotecas, Colecciones, Películas, Series.

### Perfiles

- Cada perfil tiene su propio tema, secciones de inicio y progreso.
- El perfil activo se guarda en localStorage del navegador.
- El último perfil no se puede borrar (debe existir al menos uno).

---

## Roadmap

| Módulo | Prioridad | Estado |
|--------|-----------|--------|
| TMDB Metadata | Media | En desarrollo |
| Transcoding (ARM Rockchip) | Alta | Próximo |
| PIN de acceso / Invitados | Media | Próximo |
| Descarga automática (downloads manager) | Baja | Futuro |
| Sincronización multi-ubicación | Baja | Futuro |

---

## Desarrollo Local

### Requisitos

- Go 1.22+
- Node.js 24+
- Docker (opcional para testing)

### Build frontend

```bash
cd frontend
npm install
npm run build
```

Los assets se copian a `web/dist/`.

### Build backend

```bash
go build ./cmd/matflix
```

### Ejecutar localmente

```bash
MATFLIX_MEDIA_ROOTS="C:\media\Peliculas" \
MATFLIX_DATA_DIR=./data \
MATFLIX_FFPROBE="" \
MATFLIX_FFMPEG="" \
MATFLIX_SCAN_ON_START=false \
MATFLIX_SCAN_INTERVAL=0 \
go run ./cmd/matflix
```

---

## Licencia

MIT – libre para uso personal y comercial en NAS domésticos.