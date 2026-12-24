package enh

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// TMDBCandidate is one TMDB search result reduced to the fields needed for
// matching and display.
type TMDBCandidate struct {
	TMDBID        int     `json:"tmdbId"`
	MediaType     string  `json:"mediaType"`
	Title         string  `json:"title"`
	OriginalTitle string  `json:"originalTitle"`
	Year          int     `json:"year"`
	Overview      string  `json:"overview"`
	PosterPath    string  `json:"posterPath"`
	BackdropPath  string  `json:"backdropPath"`
	VoteAverage   float64 `json:"voteAverage"`
	Popularity    float64 `json:"popularity"`
}

// TMDBDetails is the detail payload stored into enh_media_meta.
type TMDBDetails struct {
	TMDBID        int
	MediaType     string
	Title         string
	OriginalTitle string
	Year          int
	Overview      string
	PosterPath    string
	BackdropPath  string
	VoteAverage   float64
	RuntimeMin    int
	Genres        []string
}

// TMDBClient calls the TMDB v3 REST API with a v4 read-access token (Bearer).
// Calls share one QPS limiter and retry transient failures without holding any
// database transaction.
type TMDBClient struct {
	apiKey     string
	baseURL    string
	language   string
	httpClient *http.Client
	qps        int
	maxRetries int
	mu         sync.Mutex
	next       time.Time
	sleep      func(context.Context, time.Duration) error
}

// NewTMDBClient builds a client from runtime-tunable settings.
func NewTMDBClient(apiKey, baseURL, language string, qps int) *TMDBClient {
	if strings.TrimSpace(baseURL) == "" {
		baseURL = "https://api.themoviedb.org"
	}
	if strings.TrimSpace(language) == "" {
		language = "zh-CN"
	}
	if qps < 1 {
		qps = 3
	}
	return &TMDBClient{
		apiKey:     strings.TrimSpace(apiKey),
		baseURL:    strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		language:   strings.TrimSpace(language),
		httpClient: &http.Client{Timeout: 15 * time.Second},
		qps:        qps,
		maxRetries: 2,
	}
}

func (c *TMDBClient) wait(ctx context.Context) error {
	if c == nil {
		return fmt.Errorf("tmdb: client is nil")
	}
	c.mu.Lock()
	if c.qps < 1 {
		c.qps = 1
	}
	interval := time.Second / time.Duration(c.qps)
	now := time.Now()
	var wait time.Duration
	if c.next.After(now) {
		wait = c.next.Sub(now)
		c.next = c.next.Add(interval)
	} else {
		c.next = now.Add(interval)
	}
	c.mu.Unlock()
	if wait <= 0 {
		return nil
	}
	if c.sleep != nil {
		return c.sleep(ctx, wait)
	}
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func (c *TMDBClient) doJSON(ctx context.Context, path string, params url.Values, out any) error {
	if c == nil || c.apiKey == "" {
		return fmt.Errorf("tmdb: api key is not configured")
	}
	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		if err := c.wait(ctx); err != nil {
			return err
		}
		endpoint := c.baseURL + path
		if len(params) > 0 {
			endpoint += "?" + params.Encode()
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			return fmt.Errorf("tmdb: build request: %w", err)
		}
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
		req.Header.Set("Accept", "application/json")
		res, err := c.httpClient.Do(req)
		retryable := false
		if err != nil {
			retryable = true
		} else {
			body, readErr := io.ReadAll(io.LimitReader(res.Body, 8<<20))
			_ = res.Body.Close()
			if readErr != nil {
				err = readErr
				retryable = true
			} else if res.StatusCode >= 200 && res.StatusCode < 300 {
				if decodeErr := json.Unmarshal(body, out); decodeErr != nil {
					return fmt.Errorf("tmdb: decode response: %w", decodeErr)
				}
				return nil
			} else {
				snippet := strings.TrimSpace(string(body))
				if len(snippet) > 160 {
					snippet = snippet[:160]
				}
				err = fmt.Errorf("tmdb: %s status %d: %s", path, res.StatusCode, snippet)
				retryable = res.StatusCode == http.StatusTooManyRequests || res.StatusCode >= 500
			}
		}
		if !retryable || attempt == c.maxRetries {
			return err
		}
		backoff := time.Duration(300*(1<<attempt)) * time.Millisecond
		if c.sleep != nil {
			if sleepErr := c.sleep(ctx, backoff); sleepErr != nil {
				return sleepErr
			}
		} else {
			timer := time.NewTimer(backoff)
			select {
			case <-ctx.Done():
				timer.Stop()
				return ctx.Err()
			case <-timer.C:
			}
		}
	}
	return fmt.Errorf("tmdb: request failed")
}

type tmdbSearchEnvelope[T any] struct {
	Results []T `json:"results"`
}

type tmdbMovieSearchRaw struct {
	ID            int     `json:"id"`
	Title         string  `json:"title"`
	OriginalTitle string  `json:"original_title"`
	Overview      string  `json:"overview"`
	PosterPath    string  `json:"poster_path"`
	BackdropPath  string  `json:"backdrop_path"`
	ReleaseDate   string  `json:"release_date"`
	VoteAverage   float64 `json:"vote_average"`
	Popularity    float64 `json:"popularity"`
}

type tmdbTVSearchRaw struct {
	ID           int     `json:"id"`
	Name         string  `json:"name"`
	OriginalName string  `json:"original_name"`
	Overview     string  `json:"overview"`
	PosterPath   string  `json:"poster_path"`
	BackdropPath string  `json:"backdrop_path"`
	FirstAirDate string  `json:"first_air_date"`
	VoteAverage  float64 `json:"vote_average"`
	Popularity   float64 `json:"popularity"`
}

func yearFromDate(value string) int {
	if len(value) < 4 {
		return 0
	}
	year, err := strconv.Atoi(value[:4])
	if err != nil {
		return 0
	}
	return year
}

// SearchMovie searches TMDB movies.
func (c *TMDBClient) SearchMovie(ctx context.Context, query string, year int) ([]TMDBCandidate, error) {
	params := url.Values{}
	params.Set("query", query)
	params.Set("language", c.language)
	params.Set("include_adult", "false")
	if year > 0 {
		params.Set("year", strconv.Itoa(year))
	}
	var raw tmdbSearchEnvelope[tmdbMovieSearchRaw]
	if err := c.doJSON(ctx, "/3/search/movie", params, &raw); err != nil {
		return nil, fmt.Errorf("tmdb: search movie: %w", err)
	}
	out := make([]TMDBCandidate, 0, len(raw.Results))
	for _, item := range raw.Results {
		out = append(out, TMDBCandidate{
			TMDBID: item.ID, MediaType: "movie", Title: item.Title, OriginalTitle: item.OriginalTitle,
			Year: yearFromDate(item.ReleaseDate), Overview: item.Overview,
			PosterPath: item.PosterPath, BackdropPath: item.BackdropPath,
			VoteAverage: item.VoteAverage, Popularity: item.Popularity,
		})
	}
	return out, nil
}

// SearchTV searches TMDB TV shows.
func (c *TMDBClient) SearchTV(ctx context.Context, query string, year int) ([]TMDBCandidate, error) {
	params := url.Values{}
	params.Set("query", query)
	params.Set("language", c.language)
	params.Set("include_adult", "false")
	if year > 0 {
		params.Set("first_air_date_year", strconv.Itoa(year))
	}
	var raw tmdbSearchEnvelope[tmdbTVSearchRaw]
	if err := c.doJSON(ctx, "/3/search/tv", params, &raw); err != nil {
		return nil, fmt.Errorf("tmdb: search tv: %w", err)
	}
	out := make([]TMDBCandidate, 0, len(raw.Results))
	for _, item := range raw.Results {
		out = append(out, TMDBCandidate{
			TMDBID: item.ID, MediaType: "tv", Title: item.Name, OriginalTitle: item.OriginalName,
			Year: yearFromDate(item.FirstAirDate), Overview: item.Overview,
			PosterPath: item.PosterPath, BackdropPath: item.BackdropPath,
			VoteAverage: item.VoteAverage, Popularity: item.Popularity,
		})
	}
	return out, nil
}

type tmdbGenreRaw struct {
	Name string `json:"name"`
}

type tmdbMovieDetailRaw struct {
	ID            int            `json:"id"`
	Title         string         `json:"title"`
	OriginalTitle string         `json:"original_title"`
	Overview      string         `json:"overview"`
	PosterPath    string         `json:"poster_path"`
	BackdropPath  string         `json:"backdrop_path"`
	ReleaseDate   string         `json:"release_date"`
	VoteAverage   float64        `json:"vote_average"`
	Runtime       int            `json:"runtime"`
	Genres        []tmdbGenreRaw `json:"genres"`
}

type tmdbTVDetailRaw struct {
	ID           int            `json:"id"`
	Name         string         `json:"name"`
	OriginalName string         `json:"original_name"`
	Overview     string         `json:"overview"`
	PosterPath   string         `json:"poster_path"`
	BackdropPath string         `json:"backdrop_path"`
	FirstAirDate string         `json:"first_air_date"`
	VoteAverage  float64        `json:"vote_average"`
	EpisodeRuns  []int          `json:"episode_run_time"`
	Genres       []tmdbGenreRaw `json:"genres"`
}

// MovieDetails fetches one movie's metadata.
func (c *TMDBClient) MovieDetails(ctx context.Context, id int) (TMDBDetails, error) {
	params := url.Values{}
	params.Set("language", c.language)
	var raw tmdbMovieDetailRaw
	if err := c.doJSON(ctx, "/3/movie/"+strconv.Itoa(id), params, &raw); err != nil {
		return TMDBDetails{}, fmt.Errorf("tmdb: movie details: %w", err)
	}
	genres := make([]string, 0, len(raw.Genres))
	for _, g := range raw.Genres {
		if strings.TrimSpace(g.Name) != "" {
			genres = append(genres, g.Name)
		}
	}
	return TMDBDetails{
		TMDBID: raw.ID, MediaType: "movie", Title: raw.Title, OriginalTitle: raw.OriginalTitle,
		Year: yearFromDate(raw.ReleaseDate), Overview: raw.Overview,
		PosterPath: raw.PosterPath, BackdropPath: raw.BackdropPath,
		VoteAverage: raw.VoteAverage, RuntimeMin: raw.Runtime, Genres: genres,
	}, nil
}

// TVDetails fetches one TV show's metadata.
func (c *TMDBClient) TVDetails(ctx context.Context, id int) (TMDBDetails, error) {
	params := url.Values{}
	params.Set("language", c.language)
	var raw tmdbTVDetailRaw
	if err := c.doJSON(ctx, "/3/tv/"+strconv.Itoa(id), params, &raw); err != nil {
		return TMDBDetails{}, fmt.Errorf("tmdb: tv details: %w", err)
	}
	genres := make([]string, 0, len(raw.Genres))
	for _, g := range raw.Genres {
		if strings.TrimSpace(g.Name) != "" {
			genres = append(genres, g.Name)
		}
	}
	runtime := 0
	if len(raw.EpisodeRuns) > 0 {
		runtime = raw.EpisodeRuns[0]
	}
	return TMDBDetails{
		TMDBID: raw.ID, MediaType: "tv", Title: raw.Name, OriginalTitle: raw.OriginalName,
		Year: yearFromDate(raw.FirstAirDate), Overview: raw.Overview,
		PosterPath: raw.PosterPath, BackdropPath: raw.BackdropPath,
		VoteAverage: raw.VoteAverage, RuntimeMin: runtime, Genres: genres,
	}, nil
}

// TMDBImageURL joins a TMDB image base (e.g. https://image.tmdb.org/t/p),
// a size segment (w500/w1280) and a TMDB path.
func TMDBImageURL(base, size, path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return ""
	}
	lower := strings.ToLower(path)
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") {
		return path
	}
	base = strings.TrimRight(strings.TrimSpace(base), "/")
	if base == "" {
		base = "https://image.tmdb.org/t/p"
	}
	size = strings.Trim(strings.TrimSpace(size), "/")
	if size == "" {
		size = "w500"
	}
	return base + "/" + size + "/" + strings.TrimLeft(path, "/")
}

type tmdbFindRaw struct {
	MovieResults []tmdbMovieSearchRaw `json:"movie_results"`
	TVResults    []tmdbTVSearchRaw    `json:"tv_results"`
}

// FindByIMDB looks up TMDB candidates by an IMDb id (tt...).
func (c *TMDBClient) FindByIMDB(ctx context.Context, imdbID string) ([]TMDBCandidate, error) {
	params := url.Values{}
	params.Set("external_source", "imdb_id")
	params.Set("language", c.language)
	var raw tmdbFindRaw
	if err := c.doJSON(ctx, "/3/find/"+url.PathEscape(strings.TrimSpace(imdbID)), params, &raw); err != nil {
		return nil, fmt.Errorf("tmdb: find by imdb: %w", err)
	}
	out := make([]TMDBCandidate, 0, len(raw.MovieResults)+len(raw.TVResults))
	for _, item := range raw.MovieResults {
		out = append(out, TMDBCandidate{TMDBID: item.ID, MediaType: "movie", Title: item.Title, OriginalTitle: item.OriginalTitle, Year: yearFromDate(item.ReleaseDate), Overview: item.Overview, PosterPath: item.PosterPath, BackdropPath: item.BackdropPath, VoteAverage: item.VoteAverage, Popularity: item.Popularity})
	}
	for _, item := range raw.TVResults {
		out = append(out, TMDBCandidate{TMDBID: item.ID, MediaType: "tv", Title: item.Name, OriginalTitle: item.OriginalName, Year: yearFromDate(item.FirstAirDate), Overview: item.Overview, PosterPath: item.PosterPath, BackdropPath: item.BackdropPath, VoteAverage: item.VoteAverage, Popularity: item.Popularity})
	}
	return out, nil
}
