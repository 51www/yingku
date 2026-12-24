package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/nianzhibai/91/backend/internal/applog"
	"github.com/nianzhibai/91/backend/internal/catalog"
	"github.com/nianzhibai/91/backend/internal/enh"
)

type enhPendingItemDTO struct {
	VideoID     string  `json:"videoId"`
	VideoTitle  string  `json:"videoTitle"`
	FileName    string  `json:"fileName"`
	MatchStatus string  `json:"matchStatus"`
	MatchScore  float64 `json:"matchScore"`
	TMDBID      int     `json:"tmdbId"`
	MediaType   string  `json:"mediaType"`
	TitleCN     string  `json:"titleCn"`
	Year        int     `json:"year"`
}

type enhCandidateDTO struct {
	TMDBID        int     `json:"tmdbId"`
	MediaType     string  `json:"mediaType"`
	Title         string  `json:"title"`
	OriginalTitle string  `json:"originalTitle"`
	Year          int     `json:"year"`
	Overview      string  `json:"overview"`
	PosterURL     string  `json:"posterUrl"`
	BackdropURL   string  `json:"backdropUrl"`
	VoteAverage   float64 `json:"voteAverage"`
	Popularity    float64 `json:"popularity"`
}

type enhDoubanCandidateDTO struct {
	DoubanID      string  `json:"doubanId"`
	MediaType     string  `json:"mediaType"`
	Title         string  `json:"title"`
	OriginalTitle string  `json:"originalTitle"`
	Year          int     `json:"year"`
	PosterURL     string  `json:"posterUrl"`
	VoteAverage   float64 `json:"voteAverage"`
}

type enhScrapeRequest struct {
	Scope   string `json:"scope"`
	VideoID string `json:"videoId"`
	Limit   int    `json:"limit"`
}

type enhScrapeResultDTO struct {
	VideoID string  `json:"videoId"`
	Status  string  `json:"status"`
	Title   string  `json:"title"`
	TMDBID  int     `json:"tmdbId"`
	Score   float64 `json:"score"`
	Error   string  `json:"error,omitempty"`
}

type enhScrapeResponse struct {
	Results []enhScrapeResultDTO `json:"results"`
	Total   int                  `json:"total"`
	Matched int                  `json:"matched"`
	Pending int                  `json:"pending"`
	Failed  int                  `json:"failed"`
}

type enhBindRequest struct {
	DoubanID  string `json:"doubanId"`
	TMDBID    int    `json:"tmdbId"`
	MediaType string `json:"mediaType"`
	Season    int    `json:"season"`
	Episode   int    `json:"episode"`
}

type enhBindResultDTO struct {
	OK          bool   `json:"ok"`
	VideoID     string `json:"videoId"`
	TMDBID      int    `json:"tmdbId"`
	MediaType   string `json:"mediaType"`
	MatchStatus string `json:"matchStatus"`
}

func (s *Server) enhTMDBClient(r *http.Request) (*enh.TMDBClient, enh.Values, error) {
	values, err := s.currentEnhValues(r)
	if err != nil {
		return nil, enh.Values{}, err
	}
	if strings.TrimSpace(values.TMDBAPIKey) == "" {
		return nil, values, errors.New("tmdbApiKey is not configured")
	}
	return enh.NewTMDBClient(values.TMDBAPIKey, values.TMDBAPIBase, values.TMDBLanguage, values.TMDBQPSLimit), values, nil
}

func (s *Server) handleEnhPending(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if s == nil || s.Catalog == nil {
		writeErr(w, r, http.StatusServiceUnavailable, errors.New("enhancement settings are unavailable"))
		return
	}
	limit := 100
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			limit = n
		}
	}
	items, err := s.Catalog.ListEnhPending(r.Context(), limit)
	if err != nil {
		writeServiceUnavailable(w, r, "list enhancement pending items", err)
		return
	}
	out := make([]enhPendingItemDTO, 0, len(items))
	for _, item := range items {
		out = append(out, enhPendingItemDTO{
			VideoID: item.VideoID, VideoTitle: item.VideoTitle, FileName: item.FileName,
			MatchStatus: item.MatchStatus, MatchScore: item.MatchScore, TMDBID: item.TMDBID,
			MediaType: item.MediaType, TitleCN: item.TitleCN, Year: item.Year,
		})
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleEnhTMDBFrontSearch(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	client, values, err := s.enhTMDBClient(r)
	if err != nil {
		if strings.Contains(err.Error(), "not configured") {
			writeErr(w, r, http.StatusBadRequest, err)
		} else {
			writeServiceUnavailable(w, r, "prepare tmdb client", err)
		}
		return
	}
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	if query == "" {
		writeErr(w, r, http.StatusBadRequest, errors.New("q is required"))
		return
	}
	year := 0
	if raw := strings.TrimSpace(r.URL.Query().Get("year")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			year = n
		}
	}
	kind := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("type")))
	var candidates []enh.TMDBCandidate
	if kind == "" || kind == "both" {
		kind = "both"
	}
	if numericID, err := strconv.Atoi(query); err == nil && numericID > 0 {
		if kind == "movie" || kind == "both" {
			if details, err := client.MovieDetails(r.Context(), numericID); err == nil && details.TMDBID > 0 {
				candidates = append(candidates, enh.TMDBCandidate{TMDBID: details.TMDBID, MediaType: "movie", Title: details.Title, OriginalTitle: details.OriginalTitle, Year: details.Year, Overview: details.Overview, PosterPath: details.PosterPath, BackdropPath: details.BackdropPath, VoteAverage: details.VoteAverage})
			}
		}
		if kind == "tv" || (kind == "both" && len(candidates) == 0) {
			if details, err := client.TVDetails(r.Context(), numericID); err == nil && details.TMDBID > 0 {
				candidates = append(candidates, enh.TMDBCandidate{TMDBID: details.TMDBID, MediaType: "tv", Title: details.Title, OriginalTitle: details.OriginalTitle, Year: details.Year, Overview: details.Overview, PosterPath: details.PosterPath, BackdropPath: details.BackdropPath, VoteAverage: details.VoteAverage})
			}
		}
	} else if strings.HasPrefix(strings.ToLower(query), "tt") {
		if found, err := client.FindByIMDB(r.Context(), query); err == nil {
			for _, c := range found {
				if kind == "both" || kind == c.MediaType {
					candidates = append(candidates, c)
				}
			}
		}
	}
	if len(candidates) == 0 && (kind == "both" || kind == "movie") {
		items, err := client.SearchMovie(r.Context(), query, year)
		if err != nil {
			writeEnhTMDBFailure(w, r, "search tmdb movies", err)
			return
		}
		candidates = append(candidates, items...)
	}
	if len(candidates) == 0 && (kind == "both" || kind == "tv") {
		items, err := client.SearchTV(r.Context(), query, year)
		if err != nil {
			writeEnhTMDBFailure(w, r, "search tmdb tv", err)
			return
		}
		candidates = append(candidates, items...)
	}
	out := make([]enhCandidateDTO, 0, len(candidates))
	for _, c := range candidates {
		out = append(out, enhCandidateDTO{
			TMDBID: c.TMDBID, MediaType: c.MediaType, Title: c.Title, OriginalTitle: c.OriginalTitle,
			Year: c.Year, Overview: c.Overview,
			PosterURL:   enhImageURL(values, "w500", c.PosterPath),
			BackdropURL: enhImageURL(values, "w1280", c.BackdropPath),
			VoteAverage: c.VoteAverage, Popularity: c.Popularity,
		})
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleEnhDoubanSearch(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if s.enhDisabled(w, r) {
		return
	}
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	if query == "" {
		writeErr(w, r, http.StatusBadRequest, errors.New("q is required"))
		return
	}
	ctx, cancel := contextWithTimeout(r, 8*time.Second)
	defer cancel()
	items, err := enh.NewDoubanClient().Search(ctx, query)
	if err != nil {
		writeServiceUnavailable(w, r, "search douban", err)
		return
	}
	out := make([]enhDoubanCandidateDTO, 0, len(items))
	for _, item := range items {
		mediaType := "movie"
		if strings.EqualFold(strings.TrimSpace(item.Type), "tv") || strings.TrimSpace(item.Episode) != "" {
			mediaType = "tv"
		}
		year, _ := strconv.Atoi(strings.TrimSpace(item.Year))
		poster := ""
		if strings.TrimSpace(item.PosterURL) != "" {
			poster = "/api/enh/poster?u=" + url.QueryEscape(item.PosterURL)
		}
		out = append(out, enhDoubanCandidateDTO{
			DoubanID: item.ID, MediaType: mediaType, Title: item.Title, OriginalTitle: item.SubTitle,
			Year: year, PosterURL: poster,
		})
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleEnhScrapeBatch(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if s.EnhanceEnabled != nil && !s.EnhanceEnabled() {
		writeErr(w, r, http.StatusConflict, errors.New("enhancement is disabled"))
		return
	}
	values, err := s.currentEnhValues(r)
	if err != nil {
		writeServiceUnavailable(w, r, "load enhancement settings", err)
		return
	}
	var req enhScrapeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, r, http.StatusBadRequest, err)
		return
	}
	scope := strings.ToLower(strings.TrimSpace(req.Scope))
	if scope == "" {
		scope = "pending"
	}
	if scope != "all" && scope != "pending" && scope != "video" {
		writeErr(w, r, http.StatusBadRequest, errors.New("scope must be all, pending or video"))
		return
	}
	limit := req.Limit
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		writeErr(w, r, http.StatusBadRequest, errors.New("limit must be between 1 and 200"))
		return
	}
	sources, err := s.Catalog.EnhScrapeSources(r.Context(), scope, strings.TrimSpace(req.VideoID), limit)
	if err != nil {
		writeErr(w, r, http.StatusBadRequest, err)
		return
	}
	concurrency := 1
	if s.EnhanceWorkerConcurrency != nil {
		if n := s.EnhanceWorkerConcurrency(); n > 0 {
			concurrency = n
		}
	}
	// Scraping is Douban-only; TMDB is no longer contacted.
	scraper := &enh.Scraper{Catalog: s.Catalog, Douban: enh.NewDoubanClient(), MinScore: values.ScrapeMinScore, Concurrency: concurrency}
	results := scraper.ScrapeBatch(r.Context(), sources)
	resp := enhScrapeResponse{Results: make([]enhScrapeResultDTO, 0, len(results)), Total: len(results)}
	for _, item := range results {
		resp.Results = append(resp.Results, enhScrapeResultDTO{VideoID: item.VideoID, Status: item.Status, Title: item.Title, TMDBID: item.TMDBID, Score: item.Score, Error: item.Error})
		switch item.Status {
		case "auto":
			resp.Matched++
		case "pending":
			resp.Pending++
		default:
			resp.Failed++
		}
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleEnhBindMedia(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	videoID := strings.TrimSpace(chi.URLParam(r, "videoId"))
	if videoID == "" {
		writeErr(w, r, http.StatusBadRequest, errors.New("videoId is required"))
		return
	}
	var req enhBindRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, r, http.StatusBadRequest, err)
		return
	}
	doubanID := strings.TrimSpace(req.DoubanID)
	if doubanID == "" && (req.TMDBID <= 0 || (req.MediaType != "movie" && req.MediaType != "tv")) {
		writeErr(w, r, http.StatusBadRequest, errors.New("doubanId or tmdbId and mediaType (movie|tv) are required"))
		return
	}
	sources, _ := s.Catalog.EnhScrapeSources(r.Context(), "video", videoID, 1)
	var src catalog.EnhVideoSource
	if len(sources) > 0 {
		src = sources[0]
	} else {
		src = catalog.EnhVideoSource{VideoID: videoID}
	}
	if doubanID != "" {
		ctx, cancel := contextWithTimeout(r, 8*time.Second)
		defer cancel()
		subject, err := enh.NewDoubanClient().Subject(ctx, doubanID)
		if err != nil || subject == nil {
			writeErr(w, r, http.StatusBadGateway, errors.New("豆瓣条目加载失败"))
			return
		}
		parsed := enh.ParseVideoSource(src.FileName, src.Title, src.DirPath)
		meta := enh.DoubanMetaFromSubject(src, parsed, subject, 1)
		meta.MatchStatus = "manual"
		meta.MatchScore = 1
		meta.Locked = true
		if meta.MediaType == "tv" {
			if req.Season > 0 && parsed.Season == 0 {
				meta.Season = req.Season
			}
			if req.Episode > 0 && parsed.Episode == 0 {
				meta.Episode = req.Episode
			}
		}
		if err := s.Catalog.UpsertEnhMediaMeta(r.Context(), meta); err != nil {
			writeServiceUnavailable(w, r, "save manual match", err)
			return
		}
		writeJSON(w, http.StatusOK, enhBindResultDTO{OK: true, VideoID: videoID, TMDBID: 0, MediaType: meta.MediaType, MatchStatus: "manual"})
		return
	}
	client, _, err := s.enhTMDBClient(r)
	if err != nil {
		if strings.Contains(err.Error(), "not configured") {
			writeErr(w, r, http.StatusBadRequest, err)
		} else {
			writeServiceUnavailable(w, r, "prepare tmdb client", err)
		}
		return
	}
	var details enh.TMDBDetails
	if req.MediaType == "tv" {
		details, err = client.TVDetails(r.Context(), req.TMDBID)
	} else {
		details, err = client.MovieDetails(r.Context(), req.TMDBID)
	}
	if err != nil {
		writeEnhTMDBFailure(w, r, "load tmdb details", err)
		return
	}
	genresJSON := "[]"
	if data, err := json.Marshal(details.Genres); err == nil {
		genresJSON = string(data)
	}
	meta := &catalog.EnhMediaMeta{
		VideoID: videoID, FilePath: src.FileName, StorageID: src.DriveID,
		MediaType: req.MediaType, TMDBID: req.TMDBID, TitleCN: details.Title,
		TitleOriginal: details.OriginalTitle, Year: details.Year, Overview: details.Overview,
		PosterPath: details.PosterPath, BackdropPath: details.BackdropPath,
		VoteAverage: details.VoteAverage, RuntimeMin: details.RuntimeMin,
		GenresJSON: genresJSON, Season: req.Season, Episode: req.Episode,
		MatchStatus: "manual", MatchScore: 1, Locked: true,
	}
	if err := s.Catalog.UpsertEnhMediaMeta(r.Context(), meta); err != nil {
		writeServiceUnavailable(w, r, "save manual match", err)
		return
	}
	writeJSON(w, http.StatusOK, enhBindResultDTO{OK: true, VideoID: videoID, TMDBID: req.TMDBID, MediaType: req.MediaType, MatchStatus: "manual"})
}

func (s *Server) handleEnhUnbindMedia(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	videoID := strings.TrimSpace(chi.URLParam(r, "videoId"))
	if videoID == "" {
		writeErr(w, r, http.StatusBadRequest, errors.New("videoId is required"))
		return
	}
	if err := s.Catalog.DeleteEnhMediaMeta(r.Context(), videoID); err != nil {
		writeServiceUnavailable(w, r, "delete manual match", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
func writeEnhTMDBFailure(w http.ResponseWriter, r *http.Request, operation string, err error) {
	msg := strings.ToLower(err.Error())
	applog.Error(r.Context(), "TMDB request failed", err, "component", applog.ComponentAPI, "stage", operation)
	switch {
	case strings.Contains(msg, "401") || strings.Contains(msg, "unauthorized") || strings.Contains(msg, "invalid api key"):
		writeErr(w, r, http.StatusBadGateway, errors.New("TMDB API Key 无效或已过期"))
	case strings.Contains(msg, "timeout") || strings.Contains(msg, "deadline") || strings.Contains(msg, "no such host") ||
		strings.Contains(msg, "connect") || strings.Contains(msg, "eof") || strings.Contains(msg, "tls") ||
		strings.Contains(msg, "proxy") || strings.Contains(msg, "network") || strings.Contains(msg, "refused"):
		writeErr(w, r, http.StatusBadGateway, errors.New("无法连接 TMDB 接口，请检查服务器外网或配置 TMDB API 地址"))
	default:
		clean := strings.TrimSpace(err.Error())
		if len(clean) > 160 {
			clean = clean[:160]
		}
		writeErr(w, r, http.StatusBadGateway, errors.New("TMDB 请求失败："+clean))
	}
}
