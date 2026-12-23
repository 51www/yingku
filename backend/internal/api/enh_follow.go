package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
)

type enhFollowItemDTO struct {
	Key          string `json:"key"`
	Title        string `json:"title"`
	CurrentCount int    `json:"currentCount"`
	LastSeen     int    `json:"lastSeen"`
	NewCount     int    `json:"newCount"`
	UpdatedAt    int64  `json:"updatedAt"`
}

type enhFollowRequest struct {
	Key          string `json:"key"`
	Title        string `json:"title"`
	EpisodeCount int    `json:"episodeCount"`
	MarkSeen     bool   `json:"markSeen"`
}

func (s *Server) handleEnhFollowList(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if s.enhDisabled(w, r) {
		return
	}
	follows, err := s.Catalog.ListEnhFollows(r.Context())
	if err != nil {
		writeServiceUnavailable(w, r, "list follows", err)
		return
	}
	out := make([]enhFollowItemDTO, 0, len(follows))
	for _, f := range follows {
		count, liveTitle, err := s.Catalog.CountEnhFollowEpisodes(r.Context(), f.Key)
		if err != nil {
			continue
		}
		title := f.Title
		if title == "" {
			title = liveTitle
		}
		newCount := count - f.LastSeen
		if newCount < 0 {
			newCount = 0
		}
		out = append(out, enhFollowItemDTO{Key: f.Key, Title: title, CurrentCount: count, LastSeen: f.LastSeen, NewCount: newCount, UpdatedAt: f.UpdatedAt})
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleEnhFollowUpsert(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if s.enhDisabled(w, r) {
		return
	}
	var req enhFollowRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, r, http.StatusBadRequest, err)
		return
	}
	req.Key = strings.TrimSpace(req.Key)
	if req.Key == "" {
		writeErr(w, r, http.StatusBadRequest, errors.New("key is required"))
		return
	}
	if req.EpisodeCount <= 0 {
		if count, _, err := s.Catalog.CountEnhFollowEpisodes(r.Context(), req.Key); err == nil {
			req.EpisodeCount = count
		}
	}
	if err := s.Catalog.UpsertEnhFollow(r.Context(), req.Key, req.Title, req.EpisodeCount); err != nil {
		writeServiceUnavailable(w, r, "save follow", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "key": req.Key, "lastSeen": req.EpisodeCount})
}

func (s *Server) handleEnhFollowDelete(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if s.enhDisabled(w, r) {
		return
	}
	key := strings.TrimSpace(chi.URLParam(r, "key"))
	if err := s.Catalog.DeleteEnhFollow(r.Context(), key); err != nil {
		writeServiceUnavailable(w, r, "delete follow", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
