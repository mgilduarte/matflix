package store

// migrations are applied in order inside a transaction each. Never edit an
// existing migration; append a new one so existing NAS databases upgrade.
var migrations = []string{
	`
CREATE TABLE profiles (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL,
	avatar_color TEXT NOT NULL DEFAULT '#7c5cff',
	is_admin INTEGER NOT NULL DEFAULT 0,
	preferences TEXT NOT NULL DEFAULT '{}',
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL
);

CREATE TABLE libraries (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL,
	type TEXT NOT NULL CHECK (type IN ('movies', 'series', 'other')),
	path TEXT NOT NULL UNIQUE,
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL,
	last_scan_at TEXT NOT NULL DEFAULT '',
	last_scan_status TEXT NOT NULL DEFAULT 'idle',
	last_scan_error TEXT NOT NULL DEFAULT ''
);

CREATE TABLE media (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	library_id INTEGER NOT NULL REFERENCES libraries(id) ON DELETE CASCADE,
	path TEXT NOT NULL UNIQUE,
	rel_path TEXT NOT NULL DEFAULT '',
	title TEXT NOT NULL,
	sort_title TEXT NOT NULL DEFAULT '',
	year INTEGER,
	season INTEGER,
	episode INTEGER,
	kind TEXT NOT NULL CHECK (kind IN ('movie', 'episode', 'other')),
	series_key TEXT NOT NULL DEFAULT '',
	series_title TEXT NOT NULL DEFAULT '',
	overview TEXT NOT NULL DEFAULT '',
	duration_sec REAL NOT NULL DEFAULT 0,
	width INTEGER NOT NULL DEFAULT 0,
	height INTEGER NOT NULL DEFAULT 0,
	video_codec TEXT NOT NULL DEFAULT '',
	audio_codec TEXT NOT NULL DEFAULT '',
	container TEXT NOT NULL DEFAULT '',
	size_bytes INTEGER NOT NULL DEFAULT 0,
	mtime INTEGER NOT NULL DEFAULT 0,
	fingerprint TEXT NOT NULL DEFAULT '',
	added_at TEXT NOT NULL,
	updated_at TEXT NOT NULL
);
CREATE INDEX idx_media_library ON media(library_id);
CREATE INDEX idx_media_series ON media(series_key);
CREATE INDEX idx_media_kind ON media(kind);
CREATE INDEX idx_media_added ON media(added_at DESC);
CREATE INDEX idx_media_sort ON media(sort_title);

CREATE TABLE artworks (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	cache_key TEXT NOT NULL UNIQUE,
	source_path TEXT NOT NULL DEFAULT '',
	etag TEXT NOT NULL DEFAULT '',
	mime TEXT NOT NULL DEFAULT 'image/jpeg',
	width INTEGER NOT NULL DEFAULT 0,
	height INTEGER NOT NULL DEFAULT 0,
	data BLOB NOT NULL,
	updated_at TEXT NOT NULL
);

CREATE TABLE media_artwork (
	media_id INTEGER NOT NULL REFERENCES media(id) ON DELETE CASCADE,
	kind TEXT NOT NULL CHECK (kind IN ('poster', 'backdrop')),
	artwork_id INTEGER NOT NULL REFERENCES artworks(id) ON DELETE CASCADE,
	PRIMARY KEY (media_id, kind)
);
CREATE INDEX idx_media_artwork_artwork ON media_artwork(artwork_id);

CREATE TABLE playback_progress (
	profile_id INTEGER NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
	media_id INTEGER NOT NULL REFERENCES media(id) ON DELETE CASCADE,
	position_sec REAL NOT NULL DEFAULT 0,
	duration_sec REAL NOT NULL DEFAULT 0,
	played INTEGER NOT NULL DEFAULT 0,
	updated_at TEXT NOT NULL,
	PRIMARY KEY (profile_id, media_id)
);
CREATE INDEX idx_progress_profile_updated ON playback_progress(profile_id, updated_at DESC);

CREATE TABLE collections (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL,
	description TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL
);

CREATE TABLE collection_items (
	collection_id INTEGER NOT NULL REFERENCES collections(id) ON DELETE CASCADE,
	media_id INTEGER NOT NULL REFERENCES media(id) ON DELETE CASCADE,
	position INTEGER NOT NULL DEFAULT 0,
	added_at TEXT NOT NULL,
	PRIMARY KEY (collection_id, media_id)
);
CREATE INDEX idx_collection_items_media ON collection_items(media_id);

-- Migración para identificación manual de metadatos TMDB
ALTER TABLE media ADD COLUMN tmdb_id INTEGER DEFAULT NULL;
ALTER TABLE media ADD COLUMN poster_path_local TEXT DEFAULT '';
ALTER TABLE media ADD COLUMN backdrop_path_local TEXT DEFAULT '';
ALTER TABLE media ADD COLUMN vote_average REAL DEFAULT 0;
`,
}

// defaultPreferencesJSON is duplicated in the frontend defaults; the frontend
// always normalizes missing fields so future sections can be added safely.
const defaultPreferencesJSON = `{
  "theme": {
    "preset": "midnight",
    "primary": "#7c5cff",
    "secondary": "#22d3ee",
    "bgMode": "dark",
    "bgColor": "#0a0c14",
    "posterSize": "md",
    "radius": 18,
    "fontFamily": "inter",
    "blur": 18,
    "customCss": ""
  },
  "home": {
    "sections": [
      {"id": "featured", "enabled": true, "layout": "hero"},
      {"id": "continue-watching", "enabled": true, "layout": "carousel"},
      {"id": "recently-added", "enabled": true, "layout": "carousel"},
      {"id": "libraries", "enabled": true, "layout": "grid"},
      {"id": "collections", "enabled": true, "layout": "carousel"},
      {"id": "movies", "enabled": true, "layout": "carousel"},
      {"id": "series", "enabled": true, "layout": "carousel"}
    ]
  }
}`
