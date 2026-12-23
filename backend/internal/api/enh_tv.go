package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/nianzhibai/91/backend/internal/enh"
)

type enhTvEpisodeDTO struct {
	VideoID     string  `json:"videoId"`
	Season      int     `json:"season"`
	Episode     int     `json:"episode"`
	Title       string  `json:"title"`
	VideoTitle  string  `json:"videoTitle"`
	FileName    string  `json:"fileName"`
	Overview    string  `json:"overview"`
	MatchStatus string  `json:"matchStatus"`
	VoteAverage float64 `json:"voteAverage"`
}

type enhTvDetailDTO struct {
	TMDBID        int               `json:"tmdbId"`
	Title         string            `json:"title"`
	Year          int               `json:"year"`
	Overview      string            `json:"overview"`
	PosterURL     string            `json:"posterUrl"`
	BackdropURL   string            `json:"backdropUrl"`
	VoteAverage   float64           `json:"voteAverage"`
	Episodes      []enhTvEpisodeDTO `json:"episodes"`
	DoubanRating  float64           `json:"doubanRating"`
	DoubanURL     string            `json:"doubanUrl"`
	Genres        []string          `json:"genres"`
	Directors     []string          `json:"directors"`
	Actors        []string          `json:"actors"`
	DoubanSummary string            `json:"doubanSummary"`
}

func (s *Server) handleEnhTvDetail(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if s.enhDisabled(w, r) {
		return
	}
	tmdbID, err := strconv.Atoi(strings.TrimSpace(chi.URLParam(r, "tmdbId")))
	if err != nil || tmdbID <= 0 {
		writeErr(w, r, http.StatusBadRequest, errors.New("tmdbId must be a positive integer"))
		return
	}
	values, err := s.currentEnhValues(r)
	if err != nil {
		writeServiceUnavailable(w, r, "read enhancement settings", err)
		return
	}
	episodes, err := s.Catalog.ListEnhTvEpisodes(r.Context(), tmdbID)
	if err != nil {
		writeServiceUnavailable(w, r, "list tv episodes", err)
		return
	}
	if len(episodes) == 0 {
		writeErr(w, r, http.StatusNotFound, errors.New("series not found"))
		return
	}
	first := episodes[0]
	resp := enhTvDetailDTO{
		TMDBID: tmdbID, Title: first.Title, Year: first.Year, Overview: first.Overview,
		PosterURL:   enh.TMDBImageURL(values.TMDBImageBase, "w500", first.PosterPath),
		BackdropURL: enh.TMDBImageURL(values.TMDBImageBase, "w1280", first.BackdropPath),
		VoteAverage: first.VoteAverage, Episodes: make([]enhTvEpisodeDTO, 0, len(episodes)),
	}
	if resp.Title == "" {
		resp.Title = first.VideoTitle
	}
	for _, ep := range episodes {
		resp.Episodes = append(resp.Episodes, enhTvEpisodeDTO{
			VideoID: ep.VideoID, Season: ep.Season, Episode: ep.Episode,
			Title: ep.Title, VideoTitle: ep.VideoTitle, FileName: ep.FileName,
			Overview: ep.Overview, MatchStatus: ep.MatchStatus, VoteAverage: ep.VoteAverage,
		})
	}
	s.enrichTvDetail(r, &resp)
	writeJSON(w, http.StatusOK, resp)
}
