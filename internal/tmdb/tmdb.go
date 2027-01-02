// Package tmdb wraps The Movie Database API for metadata lookup.
// Configuración opcional vía variables de entorno:
//   - TMDB_API_KEY: API key (requerido para usar el módulo)
//   - TMDB_LANG: Idioma preferido (por ejemplo "es-ES,en-US")
package tmdb

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

var (
	apiKey string
	client *http.Client
	once   sync.Once
)

// MovieInfo devuelve metadatos de TMDB para una película.
type Genre struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type MovieInfo struct {
	ID            int      `json:"id"`
	Title         string   `json:"title"`
	OriginalTitle string   `json:"original_title"`
	Overview      string   `json:"overview"`
	Tagline       string   `json:"tagline"`
	ReleaseDate   string   `json:"release_date"`
	PosterPath    string   `json:"poster_path"`
	BackdropPath  string   `json:"backdrop_path"`
	VoteAverage   float64  `json:"vote_average"`
	VoteCount     int      `json:"vote_count"`
	Runtime       int      `json:"runtime"`
	Genres        []Genre  `json:"genres"`
}

// SeriesInfo devuelve metadatos de TMDB para una serie.
type SeasonInfo struct {
	SeasonNumber int   `json:"season_number"`
	Name         string `json:"name"`
	EpisodeCount int   `json:"episode_count"`
}

type SeriesInfo struct {
	ID             int          `json:"id"`
	Name           string       `json:"name"`
	Overview       string       `json:"overview"`
	Tagline        string       `json:"tagline"`
	FirstAirDate   string       `json:"first_air_date"`
	LastAirDate    string       `json:"last_air_date"`
	PosterPath     string       `json:"poster_path"`
	BackdropPath   string       `json:"backdrop_path"`
	VoteAverage    float64      `json:"vote_average"`
	VoteCount      int          `json:"vote_count"`
	EpisodeRunTime []int        `json:"episode_run_time"`
	Seasons        []SeasonInfo `json:"seasons"`
}

// Init inicializa el cliente TMDB con la API key dada.
func Init(key string, timeoutMs int) {
	once.Do(func() {
		apiKey = key
		client = &http.Client{
			Timeout: 10_000 * time.Millisecond,
		}
	})
}

// IsAvailable indica si la API key está configurada.
func IsAvailable() bool {
	return strings.TrimSpace(apiKey) != ""
}

func get(base string) (*http.Response, error) {
	if !IsAvailable() {
		return nil, ErrNoAPIKey
	}
	req, err := http.NewRequest("GET", base, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	return client.Do(req)
}

func decode(body io.ReadCloser, dest any) error {
	defer body.Close()
	return json.NewDecoder(body).Decode(dest)
}

// LookupMovie busca una película por título y año aproximado.
func LookupMovie(title, year string) (*MovieInfo, error) {
	if !IsAvailable() {
		return nil, ErrNoAPIKey
	}
	q := url.Values{}
	q.Set("api_key", apiKey)
	q.Set("language", "es-ES,en-US")
	q.Set("query", title)
	if year != "" {
		q.Set("year", year)
	}
	resultsURL := fmt.Sprintf("https://api.themoviedb.org/3/search/movie?%s", q.Encode())
	resp, err := get(resultsURL)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("TMDB error %d", resp.StatusCode)
	}
	var results struct {
		Results []MovieInfo `json:"results"`
	}
	if err := decode(resp.Body, &results); err != nil {
		return nil, err
	}
	if len(results.Results) == 0 {
		return nil, ErrNotFound
	}
	// Usar el primer resultado
	movie := results.Results[0]
	posterURL, backdropURL := buildImageURLs(movie.PosterPath, movie.BackdropPath)
	movie.PosterPath = posterURL
	movie.BackdropPath = backdropURL
	return &movie, nil
}

// LookupSeries busca una serie por título.
func LookupSeries(title string) (*SeriesInfo, error) {
	if !IsAvailable() {
		return nil, ErrNoAPIKey
	}
	q := url.Values{}
	q.Set("api_key", apiKey)
	q.Set("language", "es-ES,en-US")
	q.Set("query", title)
	resultsURL := fmt.Sprintf("https://api.themoviedb.org/3/search/tv?%s", q.Encode())
	resp, err := get(resultsURL)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("TMDB error %d", resp.StatusCode)
	}
	var results struct {
		Results []SeriesInfo `json:"results"`
	}
	if err := decode(resp.Body, &results); err != nil {
		return nil, err
	}
	if len(results.Results) == 0 {
		return nil, ErrNotFound
	}
	series := results.Results[0]
	posterURL, backdropURL := buildImageURLs(series.PosterPath, series.BackdropPath)
	series.PosterPath = posterURL
	series.BackdropPath = backdropURL
	return &series, nil
}

// GetEpisode busca un episodio específico dentro de una serie.
func GetEpisode(seriesID int, season, episode int) (*EpisodeInfo, error) {
	if !IsAvailable() {
		return nil, ErrNoAPIKey
	}
	epURL := fmt.Sprintf("https://api.themoviedb.org/3/tv/%d/season/%d/episode/%d?language=es-ES,en-US", seriesID, season, episode)
	resp, err := get(epURL)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("TMDB error %d", resp.StatusCode)
	}
	var ep EpisodeInfo
	if err := decode(resp.Body, &ep); err != nil {
		return nil, err
	}
	return &ep, nil
}

// EpisodeInfo contiene información de un episodio.
type EpisodeInfo struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Overview    string `json:"overview"`
	AirDate     string `json:"air_date"`
	Episode     int    `json:"episode"`
	Season      int    `json:"season"`
	Runtime     int    `json:"runtime"`
	StillPath   string `json:"still_path"`
	VoteAverage float64 `json:"vote_average"`
}

func buildImageURLs(posterPath, backdropPath string) (string, string) {
	posterURL := ""
	backdropURL := ""
	if posterPath != "" {
		posterURL = fmt.Sprintf("https://image.tmdb.org/t/p/w300%s", posterPath)
	}
	if backdropPath != "" {
		backdropURL = fmt.Sprintf("https://image.tmdb.org/t/p/w1280%s", backdropPath)
	}
	return posterURL, backdropURL
}

// buildStillURL builds a full URL for episode still_path.
func buildStillURL(stillPath string) string {
	if stillPath == "" {
		return ""
	}
	return fmt.Sprintf("https://image.tmdb.org/t/p/w300%s", stillPath)
}

// SearchMovieResult es un resultado individual de búsqueda.
type SearchMovieResult struct {
	ID            int     `json:"id"`
	Title         string  `json:"title"`
	OriginalTitle string  `json:"original_title"`
	Overview      string  `json:"overview"`
	ReleaseDate   string  `json:"release_date"`
	PosterPath    string  `json:"poster_path"`
	BackdropPath  string  `json:"backdrop_path"`
	VoteAverage   float64 `json:"vote_average"`
}

// SearchMovies busca películas en TMDB y devuelve una lista de candidatos.
func SearchMovies(ctx context.Context, query, year string) ([]SearchMovieResult, error) {
	if !IsAvailable() {
		return nil, ErrNoAPIKey
	}
	q := url.Values{}
	q.Set("api_key", apiKey)
	q.Set("language", "es-ES,en-US")
	q.Set("query", query)
	q.Set("include_adult", "false")
	q.Set("page", "1")
	if year != "" {
		q.Set("year", year)
	}
	resultsURL := fmt.Sprintf("https://api.themoviedb.org/3/search/movie?%s", q.Encode())
	req, err := http.NewRequestWithContext(ctx, "GET", resultsURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("TMDB error %d", resp.StatusCode)
	}
	var results struct {
		Results []SearchMovieResult `json:"results"`
		Total   int                 `json:"total_results"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&results); err != nil {
		return nil, err
	}
	for i := range results.Results {
		results.Results[i].PosterPath, results.Results[i].BackdropPath = buildImageURLs(results.Results[i].PosterPath, results.Results[i].BackdropPath)
		results.Results[i].OriginalTitle = results.Results[i].Title // fallback
	}
	return results.Results, nil
}

// GetMovieDetails obtiene detalles completos de una película por su ID TMDB.
func GetMovieDetails(ctx context.Context, tmdbID int) (*MovieInfo, error) {
	if !IsAvailable() {
		return nil, ErrNoAPIKey
	}
	movieURL := fmt.Sprintf("https://api.themoviedb.org/3/movie/%d?api_key=%s&language=es-ES,en-US&append_to_response=images", tmdbID, apiKey)
	req, err := http.NewRequestWithContext(ctx, "GET", movieURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == 404 {
		return nil, ErrNotFound
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("TMDB error %d", resp.StatusCode)
	}
	var movie MovieInfo
	if err := json.NewDecoder(resp.Body).Decode(&movie); err != nil {
		return nil, err
	}
	posterURL, backdropURL := buildImageURLs(movie.PosterPath, movie.BackdropPath)
	movie.PosterPath = posterURL
	movie.BackdropPath = backdropURL
	return &movie, nil
}

// ErrNoAPIKey se devuelve cuando la API key no está configurada.
var ErrNoAPIKey = fmt.Errorf("TMDB API key no configurada")

// ErrNotFound se devuelve cuando no se encuentra el título.
var ErrNotFound = fmt.Errorf("no encontrado en TMDB")

// SearchSeriesResult es un resultado individual de búsqueda de series.
type SearchSeriesResult struct {
	ID            int    `json:"id"`
	Name          string `json:"name"`
	Overview      string `json:"overview"`
	FirstAirDate  string `json:"first_air_date"`
	PosterPath    string `json:"poster_path"`
	BackdropPath  string `json:"backdrop_path"`
	VoteAverage   float64 `json:"vote_average"`
}

// SearchSeries busca series en TMDB y devuelve una lista de candidatos.
func SearchSeries(ctx context.Context, query, year string) ([]SearchSeriesResult, error) {
	if !IsAvailable() {
		return nil, ErrNoAPIKey
	}
	q := url.Values{}
	q.Set("api_key", apiKey)
	q.Set("language", "es-ES,en-US")
	q.Set("query", query)
	q.Set("include_adult", "false")
	q.Set("page", "1")
	if year != "" {
		q.Set("year", year)
	}
	resultsURL := fmt.Sprintf("https://api.themoviedb.org/3/search/tv?%s", q.Encode())
	req, err := http.NewRequestWithContext(ctx, "GET", resultsURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("TMDB error %d", resp.StatusCode)
	}
	var results struct {
		Results []SearchSeriesResult `json:"results"`
		Total   int                  `json:"total_results"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&results); err != nil {
		return nil, err
	}
	for i := range results.Results {
		results.Results[i].PosterPath, results.Results[i].BackdropPath = buildImageURLs(results.Results[i].PosterPath, results.Results[i].BackdropPath)
	}
	return results.Results, nil
}

// GetSeriesDetails obtiene detalles completos de una serie por su ID TMDB.
func GetSeriesDetails(ctx context.Context, tmdbID int) (*SeriesInfo, error) {
	if !IsAvailable() {
		return nil, ErrNoAPIKey
	}
	seriesURL := fmt.Sprintf("https://api.themoviedb.org/3/tv/%d?api_key=%s&language=es-ES,en-US", tmdbID, apiKey)
	req, err := http.NewRequestWithContext(ctx, "GET", seriesURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == 404 {
		return nil, ErrNotFound
	}
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("TMDB error %d", resp.StatusCode)
	}
	var series SeriesInfo
	if err := json.NewDecoder(resp.Body).Decode(&series); err != nil {
		return nil, err
	}
	posterURL, backdropURL := buildImageURLs(series.PosterPath, series.BackdropPath)
	series.PosterPath = posterURL
	series.BackdropPath = backdropURL
	return &series, nil
}

// GetSeasonEpisodes obtiene los episodios de una temporada específica.
func GetSeasonEpisodes(ctx context.Context, seriesID, seasonNumber int) ([]EpisodeInfo, error) {
	if !IsAvailable() {
		return nil, ErrNoAPIKey
	}
	seasonURL := fmt.Sprintf("https://api.themoviedb.org/3/tv/%d/season/%d?api_key=%s&language=es-ES,en-US", seriesID, seasonNumber, apiKey)
	req, err := http.NewRequestWithContext(ctx, "GET", seasonURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("TMDB error %d", resp.StatusCode)
	}
	var season struct {
		Episodes []EpisodeInfo `json:"episodes"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&season); err != nil {
		return nil, err
	}
	return season.Episodes, nil
}