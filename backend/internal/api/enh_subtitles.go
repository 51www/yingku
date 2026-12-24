package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/nianzhibai/91/backend/internal/catalog"
	"github.com/nianzhibai/91/backend/internal/enh"
	"github.com/nianzhibai/91/backend/internal/subtitles"
)

type manualSubtitleEntry struct {
	subs    []subtitles.Subtitle
	expires time.Time
}

// enhSubtitleLookupAliases builds human readable search names for the online
// subtitle provider from the canonical library naming (show name + season +
// episode) when no AV code can be extracted.
func enhSubtitleLookupAliases(v *catalog.Video) []string {
	if v == nil {
		return nil
	}
	parsed := enh.ParseVideoSource(v.FileName, v.Title, v.DirPath)
	out := make([]string, 0, 4)
	seen := map[string]bool{}
	add := func(value string) {
		value = strings.TrimSpace(value)
		if value == "" || len(out) >= 4 {
			return
		}
		key := strings.ToLower(value)
		if seen[key] {
			return
		}
		seen[key] = true
		out = append(out, value)
	}
	title := strings.TrimSpace(parsed.Query)
	if title == "" {
		title = strings.TrimSpace(v.Title)
	}
	if title == "" {
		return out
	}
	if parsed.IsTV {
		add(title)
		if parsed.Season > 0 && parsed.Episode > 0 {
			add(fmt.Sprintf("%s 第%d季 第%d集", title, parsed.Season, parsed.Episode))
		}
		if parsed.Episode > 0 {
			add(fmt.Sprintf("%s 第%d集", title, parsed.Episode))
		}
		if parsed.Season > 0 && parsed.Episode > 0 {
			add(fmt.Sprintf("%s S%02dE%02d", title, parsed.Season, parsed.Episode))
		}
		return out
	}
	add(title)
	return out
}

func (s *Server) searchManualSubtitles(ctx context.Context, v *catalog.Video, name string) []subtitles.Subtitle {
	if s == nil || v == nil || s.SubtitleClient == nil {
		return []subtitles.Subtitle{}
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return []subtitles.Subtitle{}
	}
	req := subtitles.Request{
		FileID: v.FileID, LookupNames: []string{name},
		ContentHash: v.ContentHash, SampledSHA256: v.SampledSHA256,
		DurationSeconds: v.DurationSeconds,
	}
	cacheKey := subtitleCacheKey(v, req)
	if subs, ok := s.cachedSubtitles(cacheKey); ok {
		s.rememberManualSubtitles(v.ID, subs)
		return subs
	}
	subs, err := s.SubtitleClient.Subtitles(ctx, req)
	if err != nil {
		subs = []subtitles.Subtitle{}
	}
	subs = filterSupportedSubtitles(subs, v.DurationSeconds)
	s.cacheSubtitles(cacheKey, v.ID, subs)
	s.rememberManualSubtitles(v.ID, subs)
	return subs
}

func (s *Server) rememberManualSubtitles(videoID string, subs []subtitles.Subtitle) {
	if s == nil || videoID == "" {
		return
	}
	now := s.subtitleNow()
	s.manualSubtitleMu.Lock()
	defer s.manualSubtitleMu.Unlock()
	if s.manualSubtitles == nil {
		s.manualSubtitles = make(map[string]manualSubtitleEntry)
	}
	for key, entry := range s.manualSubtitles {
		if !now.Before(entry.expires) {
			delete(s.manualSubtitles, key)
		}
	}
	s.manualSubtitles[videoID] = manualSubtitleEntry{
		subs:    cloneSubtitles(subs),
		expires: now.Add(30 * time.Minute),
	}
}

func (s *Server) handleEnhSubtitleSearch(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if s.enhDisabled(w, r) {
		return
	}
	videoID := strings.TrimSpace(chi.URLParam(r, "videoId"))
	name := strings.TrimSpace(r.URL.Query().Get("q"))
	if videoID == "" || name == "" {
		writeErr(w, r, http.StatusBadRequest, errors.New("videoId and q are required"))
		return
	}
	v, ok := s.visibleVideo(w, r, videoID)
	if !ok {
		return
	}
	subs := s.searchManualSubtitles(r.Context(), v, name)
	writeJSON(w, http.StatusOK, mapSubtitlesWithPrefix(subs, "/p/subtitle/"+pathSegment(v.ID)+"/manual"))
}

func (s *Server) handleManualSubtitleFile(w http.ResponseWriter, r *http.Request) {
	v, ok := s.visibleVideo(w, r, routeParam(r, "id"))
	if !ok {
		return
	}
	index, err := strconv.Atoi(routeParam(r, "index"))
	if err != nil || index < 0 {
		writeErr(w, r, http.StatusBadRequest, errors.New("invalid subtitle index"))
		return
	}
	now := s.subtitleNow()
	s.manualSubtitleMu.Lock()
	entry, found := s.manualSubtitles[v.ID]
	if found && !now.Before(entry.expires) {
		delete(s.manualSubtitles, v.ID)
		found = false
	}
	var subs []subtitles.Subtitle
	if found {
		subs = cloneSubtitles(entry.subs)
	}
	s.manualSubtitleMu.Unlock()
	if !found || index >= len(subs) {
		writeErr(w, r, http.StatusNotFound, errors.New("subtitle not found"))
		return
	}
	resp, err := s.openSubtitleResponse(r.Context(), subs[index])
	if err != nil {
		writeErr(w, r, http.StatusBadGateway, err)
		return
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		status := resp.StatusCode
		_ = resp.Body.Close()
		writeErr(w, r, http.StatusBadGateway, fmt.Errorf("subtitle upstream status=%d", status))
		return
	}
	s.writeSubtitleResponse(w, r, subs[index], resp)
}
