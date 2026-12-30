#!/bin/sh
set -e

# Ajustar permisos en /data si es necesario
if [ -n "$PUID" ] && [ -n "$PGID" ]; then
  chown -R "$PUID:$PGID" /data 2>/dev/null || true
  exec su-exec "$PUID:$PGID" matflix
else
  exec matflix
fi