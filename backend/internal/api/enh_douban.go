package api

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/nianzhibai/91/backend/internal/enh"
)

type doubanCacheEntry struct {
	subject *enh.DoubanSubject
	expires time.Time
}

var doubanCache sync.Map

func fetchDoubanSubject(ctx context.Context, title string, season int) *enh.DoubanSubject {
	title = enh.CleanAnimeTitle(title)
	if title == "" {
		return nil
	}
	cacheKey := title
	if season > 0 {
		cacheKey = title + "#" + string(rune('0'+season))
	}
	if cached, ok := doubanCache.Load(cacheKey); ok {
		if entry, ok := cached.(doubanCacheEntry); ok && time.Now().Before(entry.expires) {
			return entry.subject
		}
	}
	reqCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	client := enh.NewDoubanClient()
	query := title
	if season > 0 {
		query = title + " 第" + enh.ChineseNumeral(season) + "季"
	}
	candidates, err := client.Search(reqCtx, query)
	if (err != nil || len(candidates) == 0) && season > 0 {
		candidates, err = client.Search(reqCtx, title)
	}
	if err != nil || len(candidates) == 0 {
		doubanCache.Store(cacheKey, doubanCacheEntry{expires: time.Now().Add(5 * time.Minute)})
		return nil
	}
	best := candidates[0]
	bestScore := -1.0
	for _, candidate := range candidates {
		score := enh.TitleSimilarity(candidate.Title, query) * 100
		if season > 0 && (stringsContains(candidate.Title, "第") || stringsContains(candidate.Title, "季")) {
			score += 10
		}
		if stringsContains(candidate.Title, enh.ChineseNumeral(season)+"季") && season > 0 {
			score += 40
		}
		if score > bestScore {
			best, bestScore = candidate, score
		}
	}
	subject, err := client.Subject(reqCtx, best.ID)
	if err != nil || subject == nil {
		doubanCache.Store(cacheKey, doubanCacheEntry{expires: time.Now().Add(5 * time.Minute)})
		return nil
	}
	if subject.Title == "" {
		subject.Title = best.Title
	}
	doubanCache.Store(cacheKey, doubanCacheEntry{subject: subject, expires: time.Now().Add(24 * time.Hour)})
	return subject
}

func stringsContains(value, substr string) bool {
	if substr == "" {
		return false
	}
	for i := 0; i+len(substr) <= len(value); i++ {
		if value[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
func (s *Server) enrichTvDetail(r *http.Request, resp *enhTvDetailDTO) {
	if resp == nil {
		return
	}
	if resp.Genres == nil {
		resp.Genres = []string{}
	}
	if resp.Directors == nil {
		resp.Directors = []string{}
	}
	if resp.Actors == nil {
		resp.Actors = []string{}
	}
	season := 0
	if len(resp.Episodes) > 0 {
		season = resp.Episodes[0].Season
	}
	title := resp.Title
	if title == "" && len(resp.Episodes) > 0 {
		title = resp.Episodes[0].Title
	}
	subject := fetchDoubanSubject(r.Context(), title, season)
	if subject == nil {
		return
	}
	resp.DoubanRating = subject.Rating
	resp.DoubanURL = subject.URL
	if len(subject.Genres) > 0 {
		resp.Genres = subject.Genres
	}
	resp.Directors = subject.Directors
	resp.Actors = subject.Actors
	resp.DoubanSummary = subject.Intro
	if resp.Overview == "" {
		resp.Overview = subject.Intro
	}
}