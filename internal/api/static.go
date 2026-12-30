package api

import (
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strconv"
	"strings"
)

var staticMime = map[string]string{
	".html":        "text/html; charset=utf-8",
	".js":          "text/javascript; charset=utf-8",
	".mjs":         "text/javascript; charset=utf-8",
	".css":         "text/css; charset=utf-8",
	".json":        "application/json; charset=utf-8",
	".svg":         "image/svg+xml",
	".png":         "image/png",
	".jpg":         "image/jpeg",
	".jpeg":        "image/jpeg",
	".webp":        "image/webp",
	".ico":         "image/x-icon",
	".woff2":       "font/woff2",
	".woff":        "font/woff",
	".txt":         "text/plain; charset=utf-8",
	".webmanifest": "application/manifest+json",
}

func staticContentType(name string) string {
	ext := strings.ToLower(path.Ext(name))
	if ct, ok := staticMime[ext]; ok {
		return ct
	}
	if ct := mime.TypeByExtension(ext); ct != "" {
		return ct
	}
	return "application/octet-stream"
}

const frontendMissingPage = `<!doctype html><html lang="es"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Matflix · API activa</title>
<style>body{margin:0;min-height:100vh;display:grid;place-items:center;background:#080a12;color:#eef1ff;font:16px/1.6 system-ui,sans-serif}main{max-width:560px;padding:32px}code{background:#161a2c;padding:2px 6px;border-radius:6px}a{color:#8b7bff}</style></head>
<body><main><h1>Matflix API está funcionando</h1><p>El frontend no se ha compilado en este binario.</p>
<p>En desarrollo ejecuta <code>npm run dev</code> dentro de <code>frontend/</code>. En Docker la imagen multi-etapa lo compila y sirve automáticamente; la API está disponible en <a href="/api/health">/api/health</a>.</p></main></body></html>`

// handleStatic serves the embedded SPA. Hashed assets under /assets are cached
// forever; unknown extension-less routes fall back to index.html for the
// client-side router.
func (s *Server) handleStatic(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		writeError(w, http.StatusMethodNotAllowed, "Método no permitido")
		return
	}

	clean := path.Clean("/" + r.URL.Path)
	name := strings.TrimPrefix(clean, "/")
	if name == "" {
		name = "index.html"
	}

	var data []byte
	var err error
	if s.static != nil {
		data, err = fs.ReadFile(s.static, name)
	}
	servedName := name
	if err != nil {
		isAsset := strings.HasPrefix(name, "assets/") || path.Ext(name) != ""
		if isAsset {
			http.NotFound(w, r)
			return
		}
		servedName = "index.html"
		if s.static != nil {
			data, err = fs.ReadFile(s.static, "index.html")
		}
		if err != nil {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			w.WriteHeader(http.StatusServiceUnavailable)
			if r.Method != http.MethodHead {
				_, _ = w.Write([]byte(frontendMissingPage))
			}
			return
		}
	}

	switch {
	case strings.HasPrefix(servedName, "assets/"):
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	case servedName == "index.html":
		w.Header().Set("Cache-Control", "no-cache")
	default:
		w.Header().Set("Cache-Control", "public, max-age=3600")
	}
	w.Header().Set("Content-Type", staticContentType(servedName))
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	w.WriteHeader(http.StatusOK)
	if r.Method != http.MethodHead {
		_, _ = w.Write(data)
	}
}
