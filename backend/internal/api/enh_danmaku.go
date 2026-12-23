package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/nianzhibai/91/backend/internal/catalog"
	"github.com/nianzhibai/91/backend/internal/enh"
)

type enhDanmakuSourceDTO struct {
	AnimeTitle   string `json:"animeTitle"`
	EpisodeTitle string `json:"episodeTitle"`
	EpisodeID    string `json:"episodeId"`
}

type enhDanmakuResponse struct {
	Bound    bool                 `json:"bound"`
	Items    []enh.DanmakuItem    `json:"items"`
	Count    int                  `json:"count"`
	CachedAt int64                `json:"cachedAt"`
	Stale    bool                 `json:"stale"`
	Source   *enhDanmakuSourceDTO `json:"source"`
}

type enhDanmakuSearchDTO struct {
	EpisodeID    string `json:"episodeId"`
	AnimeID      string `json:"animeId"`
	AnimeTitle   string `json:"animeTitle"`
	EpisodeTitle string `json:"episodeTitle"`
	Provider     string `json:"provider"`
	DanmakuCount int    `json:"danmakuCount"`
}

type enhDanmakuBindRequest struct {
	EpisodeID    string `json:"episodeId"`
	AnimeID      string `json:"animeId"`
	AnimeTitle   string `json:"animeTitle"`
	EpisodeTitle string `json:"episodeTitle"`
}

type enhDanmakuBindResponse struct {
	VideoID      string `json:"videoId"`
	EpisodeID    string `json:"episodeId"`
	AnimeID      string `json:"animeId"`
	AnimeTitle   string `json:"animeTitle"`
	EpisodeTitle string `json:"episodeTitle"`
	BindType     string `json:"bindType"`
	Status       string `json:"status"`
}

func (s *Server) logVarClient(values enh.Values) *enh.LogVarClient {
	return enh.NewLogVarClient(values.LogVarBaseURL, values.LogVarToken, values.LogVarTimeout)
}

func (s *Server) handleEnhDanmakuSearch(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if s.enhDisabled(w, r) {
		return
	}
	values, err := s.currentEnhValues(r)
	if err != nil {
		writeServiceUnavailable(w, r, "read enhancement settings", err)
		return
	}
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	if query == "" {
		writeErr(w, r, http.StatusBadRequest, errors.New("q is required"))
		return
	}
	candidates, err := s.logVarClient(values).SearchEpisodes(r.Context(), query)
	if err != nil {
		writeServiceUnavailable(w, r, "search logvar episodes", err)
		return
	}
	out := make([]enhDanmakuSearchDTO, 0, len(candidates))
	for _, c := range candidates {
		out = append(out, enhDanmakuSearchDTO{EpisodeID: c.EpisodeID, AnimeID: c.AnimeID, AnimeTitle: c.AnimeTitle, EpisodeTitle: c.EpisodeTitle, Provider: c.Provider, DanmakuCount: c.DanmakuCount})
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleEnhDanmakuBind(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if s.enhDisabled(w, r) {
		return
	}
	videoID := strings.TrimSpace(chi.URLParam(r, "videoId"))
	var req enhDanmakuBindRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, r, http.StatusBadRequest, err)
		return
	}
	if videoID == "" || strings.TrimSpace(req.EpisodeID) == "" {
		writeErr(w, r, http.StatusBadRequest, errors.New("videoId and episodeId are required"))
		return
	}
	bind := &catalog.EnhDanmakuBind{
		VideoID: videoID, Provider: "logvar", EpisodeID: strings.TrimSpace(req.EpisodeID),
		AnimeID: req.AnimeID, AnimeTitle: req.AnimeTitle, EpisodeTitle: req.EpisodeTitle,
		BindType: "manual", Status: "ready",
	}
	if err := s.Catalog.UpsertEnhDanmakuBind(r.Context(), bind); err != nil {
		writeServiceUnavailable(w, r, "save danmaku bind", err)
		return
	}
	writeJSON(w, http.StatusOK, enhDanmakuBindResponse{VideoID: bind.VideoID, EpisodeID: bind.EpisodeID, AnimeID: bind.AnimeID, AnimeTitle: bind.AnimeTitle, EpisodeTitle: bind.EpisodeTitle, BindType: bind.BindType, Status: bind.Status})
}

func (s *Server) handleEnhDanmakuUnbind(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if s.enhDisabled(w, r) {
		return
	}
	videoID := strings.TrimSpace(chi.URLParam(r, "videoId"))
	if err := s.Catalog.DeleteEnhDanmakuBind(r.Context(), videoID); err != nil {
		writeServiceUnavailable(w, r, "delete danmaku bind", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func decodeDanmakuCache(cache *catalog.EnhDanmakuCache) []enh.DanmakuItem {
	if cache == nil || strings.TrimSpace(cache.ItemsJSON) == "" {
		return []enh.DanmakuItem{}
	}
	items := []enh.DanmakuItem{}
	if err := json.Unmarshal([]byte(cache.ItemsJSON), &items); err != nil || items == nil {
		return []enh.DanmakuItem{}
	}
	return items
}

func (s *Server) handleEnhDanmakuGet(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if s.enhDisabled(w, r) {
		return
	}
	videoID := strings.TrimSpace(chi.URLParam(r, "videoId"))
	values, err := s.currentEnhValues(r)
	if err != nil {
		writeServiceUnavailable(w, r, "read enhancement settings", err)
		return
	}
	bind, err := s.Catalog.GetEnhDanmakuBind(r.Context(), videoID)
	if err != nil {
		writeServiceUnavailable(w, r, "load danmaku bind", err)
		return
	}
	if bind == nil {
		// Auto-resolve by matched metadata (or parsed file name) so the player
		// can load danmaku without manual binding when LogVar is configured.
		if strings.TrimSpace(values.LogVarBaseURL) != "" {
			title := ""
			season := 0
			episode := 0
			if meta, err := s.Catalog.GetEnhMediaMeta(r.Context(), videoID); err == nil && meta != nil {
				title = strings.TrimSpace(meta.TitleCN)
				if title == "" {
					title = strings.TrimSpace(meta.TitleOriginal)
				}
				season = meta.Season
				episode = meta.Episode
			}
			if sources, err := s.Catalog.EnhScrapeSources(r.Context(), "video", videoID, 1); err == nil && len(sources) > 0 {
				rawName := strings.TrimSpace(sources[0].FileName)
				if rawName == "" {
					rawName = strings.TrimSpace(sources[0].Title)
				}
				parsed := enh.ParseFileName(rawName)
				if season == 0 {
					season = parsed.Season
				}
				if episode == 0 {
					episode = parsed.Episode
				}
				if title == "" && strings.TrimSpace(sources[0].DirPath) != "" {
					title = seriesTitleFromDir(sources[0].DirPath)
				}
				if title == "" {
					title = parsed.Query
				}
			}
			if title != "" {
				if resolved, resolveErr := s.logVarClient(values).ResolveByTitle(r.Context(), title, season, episode); resolveErr == nil && len(resolved.Items) > 0 {
					now := time.Now().UnixMilli()
					items := enh.NormalizeDanmaku(resolved.Items, values.DanmakuMaxItems)
					bind = &catalog.EnhDanmakuBind{
						VideoID: videoID, Provider: "logvar", EpisodeID: resolved.EpisodeID,
						AnimeID: resolved.AnimeID, AnimeTitle: resolved.AnimeTitle,
						EpisodeTitle: resolved.EpisodeTitle, BindType: "auto", Status: "ready",
					}
					if err := s.Catalog.UpsertEnhDanmakuBind(r.Context(), bind); err == nil {
						if encoded, err := json.Marshal(items); err == nil {
							_ = s.Catalog.UpsertEnhDanmakuCache(r.Context(), &catalog.EnhDanmakuCache{
								EpisodeID: bind.EpisodeID, ItemsJSON: string(encoded), ItemCount: len(items),
								FetchedAt: now, ExpireAt: now + int64(values.DanmakuCacheTTL)*1000,
							})
						}
						source := &enhDanmakuSourceDTO{AnimeTitle: bind.AnimeTitle, EpisodeTitle: bind.EpisodeTitle, EpisodeID: bind.EpisodeID}
						writeJSON(w, http.StatusOK, enhDanmakuResponse{Bound: true, Items: items, Count: len(items), CachedAt: now, Stale: false, Source: source})
						return
					}
				}
			}
		}
		writeJSON(w, http.StatusOK, enhDanmakuResponse{Bound: false, Items: []enh.DanmakuItem{}})
		return
	}
	source := &enhDanmakuSourceDTO{AnimeTitle: bind.AnimeTitle, EpisodeTitle: bind.EpisodeTitle, EpisodeID: bind.EpisodeID}
	now := time.Now().UnixMilli()
	cache, err := s.Catalog.GetEnhDanmakuCache(r.Context(), bind.EpisodeID)
	if err != nil {
		writeServiceUnavailable(w, r, "load danmaku cache", err)
		return
	}
	refresh := r.URL.Query().Get("refresh") == "1"
	if cache != nil && cache.ExpireAt > now && !refresh {
		items := decodeDanmakuCache(cache)
		writeJSON(w, http.StatusOK, enhDanmakuResponse{Bound: true, Items: items, Count: len(items), CachedAt: cache.FetchedAt, Stale: false, Source: source})
		return
	}
	items, fetchErr := s.logVarClient(values).FetchDanmaku(r.Context(), bind.EpisodeID)
	if fetchErr == nil {
		items = enh.NormalizeDanmaku(items, values.DanmakuMaxItems)
		encoded, err := json.Marshal(items)
		if err == nil {
			cacheItem := &catalog.EnhDanmakuCache{
				EpisodeID: bind.EpisodeID, ItemsJSON: string(encoded), ItemCount: len(items),
				FetchedAt: now, ExpireAt: now + int64(values.DanmakuCacheTTL)*1000,
			}
			_ = s.Catalog.UpsertEnhDanmakuCache(r.Context(), cacheItem)
			writeJSON(w, http.StatusOK, enhDanmakuResponse{Bound: true, Items: items, Count: len(items), CachedAt: now, Stale: false, Source: source})
			return
		}
	}
	if cache != nil {
		items := decodeDanmakuCache(cache)
		writeJSON(w, http.StatusOK, enhDanmakuResponse{Bound: true, Items: items, Count: len(items), CachedAt: cache.FetchedAt, Stale: true, Source: source})
		return
	}
	writeJSON(w, http.StatusOK, enhDanmakuResponse{Bound: true, Items: []enh.DanmakuItem{}, Count: 0, CachedAt: 0, Stale: true, Source: source})
}

func (s *Server) handleEnhCacheClean(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if s == nil || s.Catalog == nil {
		writeErr(w, r, http.StatusServiceUnavailable, errors.New("enhancement settings are unavailable"))
		return
	}
	deleted, err := s.Catalog.DeleteExpiredEnhDanmakuCache(r.Context(), time.Now().UnixMilli())
	if err != nil {
		writeServiceUnavailable(w, r, "clean danmaku cache", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deleted": deleted})
}

var _ = strconv.Itoa
