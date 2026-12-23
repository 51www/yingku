package api

import (
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/nianzhibai/91/backend/internal/auth"
	"github.com/nianzhibai/91/backend/internal/enh"
)

func (s *Server) handleEnhHistory(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if s.enhDisabled(w, r) {
		return
	}
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok || userID <= 0 {
		writeErr(w, r, http.StatusUnauthorized, errors.New("unauthorized"))
		return
	}
	values, err := s.currentEnhValues(r)
	if err != nil {
		writeServiceUnavailable(w, r, "read enhancement settings", err)
		return
	}
	items, err := s.Catalog.ListEnhHistory(r.Context(), userID, 100)
	if err != nil {
		writeServiceUnavailable(w, r, "list watch history", err)
		return
	}
	out := make([]enhContinueItemDTO, 0, len(items))
	for _, it := range items {
		progress := 0.0
		if it.DurationS > 0 {
			progress = it.PositionS / it.DurationS
			if progress < 0 {
				progress = 0
			}
			if progress > 1 {
				progress = 1
			}
		}
		out = append(out, enhContinueItemDTO{
			VideoID: it.VideoID, Title: it.Title, MediaType: it.MediaType, TMDBID: it.TMDBID,
			Year: it.Year, Season: it.Season, Episode: it.Episode,
			PosterURL:   enh.TMDBImageURL(values.TMDBImageBase, "w500", it.PosterPath),
			BackdropURL: enh.TMDBImageURL(values.TMDBImageBase, "w780", it.BackdropPath),
			PositionS:   it.PositionS, DurationS: it.DurationS, Progress: progress, UpdatedAt: it.UpdatedAt,
		})
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleEnhHistoryDeleteOne(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if s.enhDisabled(w, r) {
		return
	}
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok || userID <= 0 {
		writeErr(w, r, http.StatusUnauthorized, errors.New("unauthorized"))
		return
	}
	videoID := strings.TrimSpace(chi.URLParam(r, "videoId"))
	if videoID == "" {
		writeErr(w, r, http.StatusBadRequest, errors.New("videoId is required"))
		return
	}
	if err := s.Catalog.DeleteEnhPlayProgress(r.Context(), userID, videoID); err != nil {
		writeServiceUnavailable(w, r, "delete watch history item", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleEnhHistoryClear(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if s.enhDisabled(w, r) {
		return
	}
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok || userID <= 0 {
		writeErr(w, r, http.StatusUnauthorized, errors.New("unauthorized"))
		return
	}
	if err := s.Catalog.ClearEnhPlayHistory(r.Context(), userID); err != nil {
		writeServiceUnavailable(w, r, "clear watch history", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
