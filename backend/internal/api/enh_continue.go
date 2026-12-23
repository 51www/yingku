package api

import (
	"errors"
	"net/http"

	"github.com/nianzhibai/91/backend/internal/auth"
	"github.com/nianzhibai/91/backend/internal/enh"
)

type enhContinueItemDTO struct {
	VideoID     string  `json:"videoId"`
	Title       string  `json:"title"`
	MediaType   string  `json:"mediaType"`
	TMDBID      int     `json:"tmdbId"`
	Year        int     `json:"year"`
	Season      int     `json:"season"`
	Episode     int     `json:"episode"`
	PosterURL   string  `json:"posterUrl"`
	BackdropURL string  `json:"backdropUrl"`
	PositionS   float64 `json:"positionS"`
	DurationS   float64 `json:"durationS"`
	Progress    float64 `json:"progress"`
	UpdatedAt   int64   `json:"updatedAt"`
}

func (s *Server) handleEnhContinueWatching(w http.ResponseWriter, r *http.Request) {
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
	items, err := s.Catalog.ListEnhContinueWatching(r.Context(), userID, 12)
	if err != nil {
		writeServiceUnavailable(w, r, "list continue watching", err)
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
