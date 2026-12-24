package api

import (
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/nianzhibai/91/backend/internal/catalog"
)

var reSeasonSuffix = regexp.MustCompile("(?i)(?:第[0-9一二三四五六七八九十两]+季|season[\\s._-]*\\d{1,2}|s\\d{1,2})$")

type enhWallItemDTO struct {
	VideoID       string  `json:"videoId"`
	Title         string  `json:"title"`
	OriginalTitle string  `json:"originalTitle"`
	Year          int     `json:"year"`
	MediaType     string  `json:"mediaType"`
	TMDBID        int     `json:"tmdbId"`
	Overview      string  `json:"overview"`
	PosterURL     string  `json:"posterUrl"`
	BackdropURL   string  `json:"backdropUrl"`
	ThumbURL      string  `json:"thumbUrl"`
	VoteAverage   float64 `json:"voteAverage"`
	Season        int     `json:"season"`
	Episode       int     `json:"episode"`
	EpisodeCount  int     `json:"episodeCount"`
	MatchStatus   string  `json:"matchStatus"`
	MatchScore    float64 `json:"matchScore"`
	Locked        bool    `json:"locked"`
	FileName      string  `json:"fileName"`
	PublishedAt   int64   `json:"publishedAt"`
}

type enhWallResponse struct {
	Items []enhWallItemDTO `json:"items"`
	Total int              `json:"total"`
	Page  int              `json:"page"`
	Size  int              `json:"size"`
}

func (s *Server) handleEnhWall(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if s.EnhanceEnabled != nil && !s.EnhanceEnabled() {
		writeErr(w, r, http.StatusConflict, errors.New("enhancement is disabled"))
		return
	}
	values, err := s.currentEnhValues(r)
	if err != nil {
		writeServiceUnavailable(w, r, "read enhancement settings", err)
		return
	}
	params := catalogEnhWallParams(r.URL.Query())
	items, total, err := s.Catalog.ListEnhWall(r.Context(), params)
	if err != nil {
		writeServiceUnavailable(w, r, "list enhancement wall", err)
		return
	}
	resp := enhWallResponse{Items: make([]enhWallItemDTO, 0, len(items)), Total: total, Page: params.Page, Size: params.Size}
	for _, it := range items {
		title := strings.TrimSpace(it.TitleCN)
		if title == "" && it.MediaType == "tv" && strings.TrimSpace(it.DirPath) != "" {
			segments := strings.Split(strings.Trim(it.DirPath, "/"), "/")
			last := strings.TrimSpace(segments[len(segments)-1])
			last = strings.TrimSpace(reSeasonSuffix.ReplaceAllString(last, ""))
			if last != "" {
				title = last
			}
		}
		if title == "" {
			title = strings.TrimSpace(it.VideoTitle)
		}
		if title == "" {
			title = it.FileName
		}
		thumbURL := ""
		if it.ThumbReady {
			thumbURL = "/p/thumb/" + url.PathEscape(it.VideoID)
		}
		resp.Items = append(resp.Items, enhWallItemDTO{
			VideoID: it.VideoID, Title: title, OriginalTitle: it.TitleCN,
			Year: it.Year, MediaType: it.MediaType, TMDBID: it.TMDBID, Overview: it.Overview,
			PosterURL:   enhImageURL(values, "w500", it.PosterPath),
			BackdropURL: enhImageURL(values, "w1280", it.BackdropPath),
			ThumbURL:    thumbURL,
			VoteAverage: it.VoteAverage, Season: it.Season, Episode: it.Episode, EpisodeCount: it.EpisodeCount,
			MatchStatus: it.MatchStatus, MatchScore: it.MatchScore, Locked: it.Locked,
			FileName: it.FileName, PublishedAt: it.PublishedAt,
		})
	}
	writeJSON(w, http.StatusOK, resp)
}

func catalogEnhWallParams(q url.Values) catalog.EnhWallParams {
	params := catalog.EnhWallParams{Page: 1, Size: 50, Type: q.Get("type"), Genre: q.Get("genre"), Sort: q.Get("sort"), Query: q.Get("q")}
	if raw := strings.TrimSpace(q.Get("page")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			params.Page = n
		}
	}
	if raw := strings.TrimSpace(q.Get("size")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 && n <= 100 {
			params.Size = n
		}
	}
	return params
}
