package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/nianzhibai/91/backend/internal/auth"
	"github.com/nianzhibai/91/backend/internal/catalog"
	"github.com/nianzhibai/91/backend/internal/enh"
)

type enhMediaDetailDTO struct {
	VideoID      string  `json:"videoId"`
	Title        string  `json:"title"`
	FileName     string  `json:"fileName"`
	MediaType    string  `json:"mediaType"`
	TMDBID       int     `json:"tmdbId"`
	Year         int     `json:"year"`
	Season       int     `json:"season"`
	Episode      int     `json:"episode"`
	MatchStatus  string  `json:"matchStatus"`
	MatchScore   float64 `json:"matchScore"`
	PosterURL    string  `json:"posterUrl"`
	BackdropURL  string  `json:"backdropUrl"`
	IntroEnd     float64 `json:"introEnd"`
	OutroStart   float64 `json:"outroStart"`
	SkipSource   string  `json:"skipSource"`
	SkipEnabled  bool    `json:"skipEnabled"`
	PositionS    float64 `json:"positionS"`
	DurationS    float64 `json:"durationS"`
	DanmakuBound bool    `json:"danmakuBound"`
	EpisodeID    string  `json:"episodeId"`
}

type enhSkipDTO struct {
	VideoID    string  `json:"videoId"`
	IntroEnd   float64 `json:"introEnd"`
	OutroStart float64 `json:"outroStart"`
	Source     string  `json:"source"`
	Enabled    bool    `json:"enabled"`
	UpdatedAt  int64   `json:"updatedAt"`
}

type enhProgressDTO struct {
	VideoID   string  `json:"videoId"`
	PositionS float64 `json:"positionS"`
	DurationS float64 `json:"durationS"`
	UpdatedAt int64   `json:"updatedAt"`
}

func (s *Server) enhDisabled(w http.ResponseWriter, r *http.Request) bool {
	if s != nil && s.EnhanceEnabled != nil && !s.EnhanceEnabled() {
		writeErr(w, r, http.StatusConflict, errors.New("enhancement is disabled"))
		return true
	}
	return false
}

func (s *Server) effectiveSkip(r *http.Request, videoID string, meta *catalog.EnhMediaMeta) (*catalog.EnhMediaSkip, error) {
	own, err := s.Catalog.GetEnhMediaSkip(r.Context(), videoID)
	if err != nil {
		return nil, err
	}
	if own != nil {
		return own, nil
	}
	if meta == nil || meta.TMDBID <= 0 || meta.Season <= 0 {
		return nil, nil
	}
	seasonSkip, err := s.Catalog.GetEnhSeasonSkip(r.Context(), meta.TMDBID, meta.Season)
	if err != nil || seasonSkip == nil {
		return nil, err
	}
	return &catalog.EnhMediaSkip{VideoID: videoID, IntroEnd: seasonSkip.IntroEnd, OutroStart: seasonSkip.OutroStart, Source: "season_default", Enabled: true, UpdatedAt: seasonSkip.UpdatedAt}, nil
}

func (s *Server) handleEnhMediaDetail(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if s.enhDisabled(w, r) {
		return
	}
	videoID := strings.TrimSpace(chi.URLParam(r, "videoId"))
	if videoID == "" {
		writeErr(w, r, http.StatusBadRequest, errors.New("videoId is required"))
		return
	}
	values, err := s.currentEnhValues(r)
	if err != nil {
		writeServiceUnavailable(w, r, "read enhancement settings", err)
		return
	}
	meta, err := s.Catalog.GetEnhMediaMeta(r.Context(), videoID)
	if err != nil && err != sql.ErrNoRows {
		writeServiceUnavailable(w, r, "load enhancement metadata", err)
		return
	}
	sources, _ := s.Catalog.EnhScrapeSources(r.Context(), "video", videoID, 1)
	if meta == nil && len(sources) == 0 {
		writeErr(w, r, http.StatusNotFound, errors.New("video not found"))
		return
	}
	resp := enhMediaDetailDTO{VideoID: videoID, MediaType: "unknown", MatchStatus: "pending", SkipEnabled: true}
	if len(sources) > 0 {
		resp.Title = sources[0].Title
		resp.FileName = sources[0].FileName
	}
	if meta != nil {
		resp.MediaType = meta.MediaType
		resp.TMDBID = meta.TMDBID
		resp.Year = meta.Year
		resp.Season = meta.Season
		resp.Episode = meta.Episode
		resp.MatchStatus = meta.MatchStatus
		resp.MatchScore = meta.MatchScore
		resp.PosterURL = enh.TMDBImageURL(values.TMDBImageBase, "w500", meta.PosterPath)
		resp.BackdropURL = enh.TMDBImageURL(values.TMDBImageBase, "w1280", meta.BackdropPath)
		if strings.TrimSpace(meta.TitleCN) != "" {
			resp.Title = meta.TitleCN
		}
	}
	skip, err := s.effectiveSkip(r, videoID, meta)
	if err != nil {
		writeServiceUnavailable(w, r, "load skip settings", err)
		return
	}
	if skip != nil {
		resp.IntroEnd, resp.OutroStart, resp.SkipSource, resp.SkipEnabled = skip.IntroEnd, skip.OutroStart, skip.Source, skip.Enabled
	}
	if userID, ok := auth.UserIDFromContext(r.Context()); ok {
		if progress, err := s.Catalog.GetEnhPlayProgress(r.Context(), userID, videoID); err == nil && progress != nil {
			resp.PositionS, resp.DurationS = progress.PositionS, progress.DurationS
		}
	}
	if bind, err := s.Catalog.GetEnhDanmakuBind(r.Context(), videoID); err == nil && bind != nil {
		resp.DanmakuBound = true
		resp.EpisodeID = bind.EpisodeID
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleEnhPutSkip(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if s.enhDisabled(w, r) {
		return
	}
	videoID := strings.TrimSpace(chi.URLParam(r, "videoId"))
	var req struct {
		IntroEnd    float64 `json:"introEnd"`
		OutroStart  float64 `json:"outroStart"`
		ApplySeason bool    `json:"applySeason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, r, http.StatusBadRequest, err)
		return
	}
	if req.IntroEnd < 0 || req.OutroStart < 0 {
		writeErr(w, r, http.StatusBadRequest, errors.New("introEnd and outroStart must be non-negative"))
		return
	}
	if req.IntroEnd > 0 && req.OutroStart > 0 && req.IntroEnd >= req.OutroStart {
		writeErr(w, r, http.StatusBadRequest, errors.New("introEnd must be before outroStart"))
		return
	}
	item := &catalog.EnhMediaSkip{VideoID: videoID, IntroEnd: req.IntroEnd, OutroStart: req.OutroStart, Source: "manual", Enabled: true}
	if err := s.Catalog.UpsertEnhMediaSkip(r.Context(), item); err != nil {
		writeServiceUnavailable(w, r, "save skip settings", err)
		return
	}
	if req.ApplySeason {
		meta, err := s.Catalog.GetEnhMediaMeta(r.Context(), videoID)
		if err != nil && err != sql.ErrNoRows {
			writeServiceUnavailable(w, r, "load metadata for season skip", err)
			return
		}
		if meta == nil || meta.TMDBID <= 0 || meta.Season <= 0 {
			writeErr(w, r, http.StatusBadRequest, errors.New("applySeason requires matched series metadata"))
			return
		}
		if err := s.Catalog.UpsertEnhSeasonSkip(r.Context(), &catalog.EnhSeasonSkip{TMDBID: meta.TMDBID, Season: meta.Season, IntroEnd: req.IntroEnd, OutroStart: req.OutroStart}); err != nil {
			writeServiceUnavailable(w, r, "save season skip settings", err)
			return
		}
	}
	writeJSON(w, http.StatusOK, enhSkipDTO{VideoID: item.VideoID, IntroEnd: item.IntroEnd, OutroStart: item.OutroStart, Source: item.Source, Enabled: item.Enabled, UpdatedAt: item.UpdatedAt})
}

func (s *Server) handleEnhPutProgress(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if s.enhDisabled(w, r) {
		return
	}
	videoID := strings.TrimSpace(chi.URLParam(r, "videoId"))
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok || userID <= 0 {
		writeErr(w, r, http.StatusUnauthorized, errors.New("unauthorized"))
		return
	}
	var req struct {
		PositionS float64 `json:"positionS"`
		DurationS float64 `json:"durationS"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, r, http.StatusBadRequest, err)
		return
	}
	if req.PositionS < 0 || req.DurationS < 0 {
		writeErr(w, r, http.StatusBadRequest, errors.New("positionS and durationS must be non-negative"))
		return
	}
	if req.DurationS > 0 && req.PositionS > req.DurationS {
		req.PositionS = req.DurationS
	}
	item := &catalog.EnhPlayProgress{UserID: userID, VideoID: videoID, PositionS: req.PositionS, DurationS: req.DurationS}
	if err := s.Catalog.UpsertEnhPlayProgress(r.Context(), item); err != nil {
		writeServiceUnavailable(w, r, "save play progress", err)
		return
	}
	writeJSON(w, http.StatusOK, enhProgressDTO{VideoID: videoID, PositionS: item.PositionS, DurationS: item.DurationS, UpdatedAt: item.UpdatedAt})
}

// keep url import used if needed in future media URL construction
var _ = url.PathEscape
