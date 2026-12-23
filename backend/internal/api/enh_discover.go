package api

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/nianzhibai/91/backend/internal/enh"
)

type enhDiscoverCategory struct {
	ID    string
	Label string
}

var enhDiscoverCategories = map[string]enhDiscoverCategory{
	"movie_hot":     {ID: "movie_real_time_hotest", Label: "本周热门电影"},
	"movie_showing": {ID: "movie_showing", Label: "正在上映"},
	"movie_weekly":  {ID: "movie_weekly_best", Label: "一周口碑电影榜"},
	"movie_top250":  {ID: "movie_top250", Label: "豆瓣电影 Top250"},
	"tv_hot":        {ID: "tv_hot", Label: "近期热门剧集"},
	"tv_cn":         {ID: "tv_chinese_best_weekly", Label: "一周华语口碑剧集"},
	"tv_global":     {ID: "tv_global_best_weekly", Label: "一周全球口碑剧集"},
}

type enhDiscoverItemDTO struct {
	ID        string  `json:"id"`
	Title     string  `json:"title"`
	Subtitle  string  `json:"subtitle"`
	Year      string  `json:"year"`
	Type      string  `json:"type"`
	Rating    float64 `json:"rating"`
	PosterURL string  `json:"posterUrl"`
	URL       string  `json:"url"`
}

type enhDiscoverResponse struct {
	Category string               `json:"category"`
	Label    string               `json:"label"`
	Total    int                  `json:"total"`
	Items    []enhDiscoverItemDTO `json:"items"`
}

type discoverCacheEntry struct {
	items   []enhDiscoverItemDTO
	total   int
	expires time.Time
}

var enhDiscoverCache sync.Map

func (s *Server) handleEnhDiscover(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if s.enhDisabled(w, r) {
		return
	}
	category := strings.TrimSpace(r.URL.Query().Get("category"))
	meta, ok := enhDiscoverCategories[category]
	if !ok {
		category = "movie_hot"
		meta = enhDiscoverCategories[category]
	}
	start := 0
	if raw := strings.TrimSpace(r.URL.Query().Get("start")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			start = n
		}
	}
	cacheKey := category + ":" + strconv.Itoa(start)
	if cached, ok := enhDiscoverCache.Load(cacheKey); ok {
		if entry, ok := cached.(discoverCacheEntry); ok && time.Now().Before(entry.expires) {
			writeJSON(w, http.StatusOK, enhDiscoverResponse{Category: category, Label: meta.Label, Total: entry.total, Items: entry.items})
			return
		}
	}
	ctx, cancel := contextWithTimeout(r, 8*time.Second)
	defer cancel()
	items, total, err := enh.NewDoubanClient().Collection(ctx, meta.ID, start, 20)
	if err != nil {
		writeServiceUnavailable(w, r, "load douban discover", err)
		return
	}
	out := make([]enhDiscoverItemDTO, 0, len(items))
	for _, it := range items {
		poster := ""
		if it.PosterURL != "" {
			poster = "/api/enh/poster?u=" + url.QueryEscape(it.PosterURL)
		}
		out = append(out, enhDiscoverItemDTO{ID: it.ID, Title: it.Title, Subtitle: it.Subtitle, Year: it.Year, Type: it.Type, Rating: it.Rating, PosterURL: poster, URL: it.URL})
	}
	enhDiscoverCache.Store(cacheKey, discoverCacheEntry{items: out, total: total, expires: time.Now().Add(30 * time.Minute)})
	writeJSON(w, http.StatusOK, enhDiscoverResponse{Category: category, Label: meta.Label, Total: total, Items: out})
}

var enhPosterMu sync.Mutex

func allowedPosterHost(host string) bool {
	host = strings.ToLower(host)
	return strings.HasSuffix(host, ".doubanio.com") || host == "doubanio.com" || host == "image.tmdb.org" || strings.HasSuffix(host, ".tmdb.org")
}

// enhImageURL proxies remote TMDB/Douban cover URLs through the server so a
// browser that cannot reach the image host directly still gets posters.
func enhImageURL(values enh.Values, size, path string) string {
	raw := enh.TMDBImageURL(values.TMDBImageBase, size, path)
	if raw == "" {
		return ""
	}
	return "/api/enh/poster?u=" + url.QueryEscape(raw)
}

func (s *Server) handleEnhPoster(w http.ResponseWriter, r *http.Request) {
	target := strings.TrimSpace(r.URL.Query().Get("u"))
	parsed, err := url.Parse(target)
	allowed := err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") && allowedPosterHost(parsed.Hostname())
	if !allowed && err == nil {
		if values, valuesErr := s.currentEnhValues(r); valuesErr == nil {
			if base, baseErr := url.Parse(values.TMDBImageBase); baseErr == nil && strings.EqualFold(base.Hostname(), parsed.Hostname()) {
				allowed = true
			}
		}
	}
	if !allowed {
		writeErr(w, r, http.StatusBadRequest, errors.New("invalid poster url"))
		return
	}
	sum := sha256.Sum256([]byte(target))
	cacheDir := s.EnhCacheDir
	cacheFile := ""
	if cacheDir != "" {
		cacheFile = filepath.Join(cacheDir, "posters", hex.EncodeToString(sum[:])+".img")
		if data, err := os.ReadFile(cacheFile); err == nil && len(data) > 0 {
			w.Header().Set("Cache-Control", "public, max-age=86400")
			w.Header().Set("Content-Type", http.DetectContentType(data))
			_, _ = w.Write(data)
			return
		}
	}
	ctx, cancel := contextWithTimeout(r, 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		writeErr(w, r, http.StatusBadRequest, err)
		return
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X)")
	req.Header.Set("Referer", "https://movie.douban.com/")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		writeErr(w, r, http.StatusBadGateway, errors.New("poster fetch failed"))
		return
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		writeErr(w, r, http.StatusBadGateway, errors.New("poster fetch failed"))
		return
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if err != nil || len(data) == 0 {
		writeErr(w, r, http.StatusBadGateway, errors.New("poster fetch failed"))
		return
	}
	if cacheFile != "" {
		enhPosterMu.Lock()
		_ = os.MkdirAll(filepath.Dir(cacheFile), 0o755)
		_ = os.WriteFile(cacheFile, data, 0o644)
		enhPosterMu.Unlock()
	}
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.Header().Set("Content-Type", http.DetectContentType(data))
	_, _ = w.Write(data)
}

func contextWithTimeout(r *http.Request, d time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(r.Context(), d)
}
