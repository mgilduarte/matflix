# Matflix

**Matflix** es una alternativa ligera y altamente personalizable a Jellyfin, diseñada para ejecutarse en un contenedor Docker dentro de un NAS (probado en **Ugreen DH2300 / ARM64**). Prioriza el **Direct Play**, el bajo consumo de recursos y una experiencia visual moderna.

---

## Estado Actual

| Componente | Estado |
|------------|--------|
| Backend (API, scanner, streaming) | ✅ MVP funcional |
| Frontend (React + Vite) | ✅ MVP funcional |
| Docker (multi-stage ARM64) | ✅ Funcional |
| TMDB Metadata (automático) | ✅ Funcional (configurando API Key) |
| Identificación manual (botón «Identificar») | ⏳ Próximo módulo |
| Transcoding (ARM Rockchip) | ⏳ Próximo módulo |
| Autenticación PIN | ⏳ Próximo módulo |

---

## Arquitectura y Stack

| Capa | Tecnología | Justificación |
|------|------------|---------------|
| Backend | **Go** (`net/http`) | Bajo consumo de RAM/CPU, binario estático para ARM64 |
| Base de datos | **SQLite (pure-Go)** | Sin daemon externo, caché local de metadatos y pósters |
| Streaming | **Range/HEAD + Direct Play** | `http.ServeContent` gestiona encabezados HTTP 206 |
| Transcoding (futuro) | **FFmpeg + Rockchip-vcodec** | Aceleración por hardware para ARM Cortex-A55 |
| Frontend | **React 19 + Vite** | SPA con temas, perfiles y secciones personalizables |
| Seguridad | **Sin auth LAN** (PIN opcional en futuro) | Acceso local sin OAuth ni servicios externos |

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
│   ├── store/                   # SQLite
│   └── tmdb/                    # Cliente TMDB (metadatos y pósters)
├── frontend/
│   └── src/                     # React + TypeScript
├── web/
│   └── dist/                    # Build frontend → embed en Go
├── docker/
│   └── entrypoint.sh            # Script auxiliar (opcional)
├── Dockerfile
├── docker-compose.yml
├── .env.example
├── .gitignore
├── .dockerignore
└── README.md
```

---

## Tutorial de Instalación Rápida

### Paso 1: Consigue tu clave de TMDB (opcional, pero recomendado)
Para que Matflix descargue pósters, fondos y sinopsis automáticamente:
1. Crea una cuenta gratuita en [themoviedb.org](https://www.themoviedb.org/).
2. Ve a **Configuración → API** y solicita una clave (**API Key v3 auth**).
3. Copia esa clave para usarla en el siguiente paso.

### Paso 2: Prepara los archivos en tu NAS

#### Opción A: Sin usar Git (ej. app Docker de Ugreen / UGOS)
1. Descarga o copia la carpeta `matflix` en tu carpeta de Docker del NAS (por ejemplo, `/volume1/docker/matflix`).
2. Abre la app **Docker** en tu NAS → **Proyecto** → **Crear**.
3. Selecciona la carpeta `docker/matflix` (cargará automáticamente el `docker-compose.yml`).
4. Sustituye `TMDB_API_KEY=${TMDB_API_KEY:-}` por `TMDB_API_KEY=tu_clave_aqui` (o crea un archivo `.env` en esa carpeta con tu clave).
5. Pulsa **Despliegue**. La primera vez tardará unos minutos en compilar el frontend y el binario de Go para ARM64.

#### Opción B: Con terminal / SSH
```bash
cd /volume1/docker
git clone [https://github.com/mgilduarte/matflix.git](https://github.com/mgilduarte/matflix.git)
cd matflix
cp .env.example .env
# Edita .env y añade tu TMDB_API_KEY
docker compose up -d --build
```

### Paso 3: Abre Matflix y añade tus bibliotecas
1. Entra en tu navegador a `http://IP_DE_TU_NAS:8088`.
2. En la pantalla de bienvenida, pulsa **«Añadir tu primera biblioteca»**.
3. Usa el explorador de carpetas para seleccionar `/media/Cine` (o `/media/Downloads`).
4. Elige el tipo: **Películas**, **Series** o **Otros**.
5. Guarda y espera a que termine el escaneo inicial y la descarga de metadatos de TMDB.

> **Consejo para los metadatos:** Para que la identificación automática acierte mejor, nombra tus archivos o carpetas de forma limpia, por ejemplo: `Interstellar (2014).mkv`.

---

## Docker Compose

### Archivo `.env` (ejemplo)

```bash
MATFLIX_PORT=8088
TZ=Europe/Madrid
PUID=1000
PGID=1000
MATFLIX_MEDIA_ROOTS=/media
MATFLIX_MEDIA_PATH=/volume1/Cine
MATFLIX_DOWNLOADS_PATH=/volume1/Downloads
MATFLIX_DATA_PATH=./matflix-data
MATFLIX_SCAN_ON_START=true
MATFLIX_SCAN_INTERVAL=6h
TMDB_API_KEY=
TMDB_LANG=es-ES,en-US
```

> ⚠️ **Seguridad:** No subas nunca tu archivo `.env` ni tu `TMDB_API_KEY` real a un repositorio público de GitHub.

### Archivo `docker-compose.yml`

```yaml
services:
  matflix:
    build: .
    container_name: matflix
    restart: unless-stopped
    user: "0:0"
    ports:
      - "${MATFLIX_PORT:-8088}:8080"
    environment:
      - TZ=${TZ:-Europe/Madrid}
      - PUID=${PUID:-1000}
      - PGID=${PGID:-1000} - MATFLIX_MEDIA_ROOTS=${MATFLIX_MEDIA_ROOTS:-/media}
      - MATFLIX_DATA_DIR=/data
      - MATFLIX_SCAN_ON_START=${MATFLIX_SCAN_ON_START:-true}
      - MATFLIX_SCAN_INTERVAL=${MATFLIX_SCAN_INTERVAL:-6h}
      - MATFLIX_ADDR=:8080
      - MATFLIX_FFPROBE=ffprobe
      - MATFLIX_FFMPEG=ffmpeg
      - MATFLIX_VAAPI_DEVICE=${MATFLIX_VAAPI_DEVICE:-/dev/dri/renderD128}
      - TMDB_API_KEY=${TMDB_API_KEY:-}
      - TMDB_LANG=${TMDB_LANG:-es-ES,en-US}
      # Transcodificación por hardware (ARM Rockchip)
      # - MATFLIX_HWACCEL=rockchip-vcodec
    volumes:
      - "${MATFLIX_MEDIA_PATH:-/volume1/Cine}:/media/Cine:ro"
      - "${MATFLIX_DOWNLOADS_PATH:-/volume1/Downloads}:/media/Downloads:ro"
      - "${MATFLIX_DATA_PATH:-./matflix-data}:/data"
      # Descomentar cuando haya transcoding y necesites hardware acceleration
      # - "/dev/dri:/dev/dri:rw"
    stop_grace_period: 30s
    healthcheck:
      test: ["CMD", "wget", "-q", "-O-", "http://localhost:8080/api/health"]
      interval: 30s
      timeout: 5s
      retries: 3
```

---

## Solución de Problemas Comunes

- **Error `unable to open database file (14)` en SQLite:** Asegúrate de mantener `user: "0:0"` en el `docker-compose.yml` para evitar conflictos de permisos al crear la carpeta `./matflix-data` en el NAS.
- **No se actualizan las carátulas tras añadir `TMDB_API_KEY`:** Revisa los logs del contenedor para confirmar que aparece `TMDB: configurado`. Luego haz una recarga forzada en el navegador (`Ctrl + F5`) para limpiar la caché local (`304`).
- **Cambios en el `Dockerfile` no surten efecto (ej. en Ugreen):** Borra la imagen anterior (`matflix-matflix`) desde la pestaña **Imagen** de Docker antes de volver a pulsar **Despliegue**, para forzar una reconstrucción limpia.

---

## API REST

| Endpoint | Método | Descripción |
|----------|--------|-------------|
| `/api/health` | GET | Health check con versión y estado |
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
- Cambia color principal, color secundario, fondo (oscuro/AMOLED/translúcido), tipografía, tamaño de carátulas, radio y blur.
- **CSS personalizado**: campo libre con variables disponibles (`--primary`, `--secondary`, `--radius`, `--blur`, `--bg-base`, `--poster-w`, `--font-sans`).

### Inicio (Home)
- **Ajustes → Inicio**: activa/desactiva secciones, cambia layout (carrusel/cuadrícula) y reordena con drag-and-drop o botones arriba/abajo.
- Secciones por defecto: Destacado, Continuar viendo, Añadidos recientemente, Bibliotecas, Colecciones, Películas, Series.

### Perfiles
- Cada perfil tiene su propio tema, secciones de inicio y progreso.
- El perfil activo se guarda en `localStorage` del navegador.
- El último perfil no se puede borrar (debe existir al menos uno).

---

## Roadmap

| Módulo | Prioridad | Estado |
|--------|-----------|--------|
| Identificación manual en TMDB (botón «Identificar») | Alta | Próximo |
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
npm ci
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