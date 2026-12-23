package api

import (
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
)

type enhVariantDTO struct {
	VideoID   string `json:"videoId"`
	Title     string `json:"title"`
	FileName  string `json:"fileName"`
	SizeBytes int64  `json:"sizeBytes"`
	Quality   string `json:"quality"`
}

func (s *Server) handleEnhVariants(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if s.enhDisabled(w, r) {
		return
	}
	videoID := strings.TrimSpace(chi.URLParam(r, "videoId"))
	if videoID == "" {
		writeErr(w, r, http.StatusBadRequest, errors.New("videoId is required"))
		return
	}
	items, err := s.Catalog.ListEnhVariants(r.Context(), videoID)
	if err != nil {
		writeServiceUnavailable(w, r, "list variants", err)
		return
	}
	out := make([]enhVariantDTO, 0, len(items))
	for _, it := range items {
		out = append(out, enhVariantDTO{VideoID: it.VideoID, Title: it.Title, FileName: it.FileName, SizeBytes: it.SizeBytes, Quality: it.Quality})
	}
	writeJSON(w, http.StatusOK, out)
}
