package enh

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/nianzhibai/91/backend/internal/catalog"
)

// Scraper matches one video against TMDB and persists the result into
// enh_media_meta. Network calls always happen outside database transactions.
type Scraper struct {
	Catalog     *catalog.Catalog
	TMDB        *TMDBClient
	Douban      *DoubanClient
	MinScore    float64
	Concurrency int

	doubanMu        sync.Mutex
	doubanFailures  int
	doubanCooldown  time.Time
}

// ScrapeResult is the outcome of scraping one video.
type ScrapeResult struct {
	VideoID string  `json:"videoId"`
	Status  string  `json:"status"`
	Title   string  `json:"title"`
	TMDBID  int     `json:"tmdbId"`
	Score   float64 `json:"score"`
	Error   string  `json:"error,omitempty"`
}

func scrapeSources(src catalog.EnhVideoSource, parsed ParsedName, details TMDBDetails, candidate TMDBCandidate, score float64, status string) *catalog.EnhMediaMeta {
	meta := &catalog.EnhMediaMeta{
		VideoID: src.VideoID, FilePath: src.FileName, StorageID: src.DriveID,
		MediaType: candidate.MediaType, TMDBID: candidate.TMDBID,
		TitleCN: candidate.Title, TitleOriginal: candidate.OriginalTitle, Year: candidate.Year,
		Overview: candidate.Overview, PosterPath: candidate.PosterPath, BackdropPath: candidate.BackdropPath,
		VoteAverage: candidate.VoteAverage, GenresJSON: "[]",
		MatchStatus: status, MatchScore: score,
	}
	if parsed.IsTV {
		meta.MediaType = "tv"
		meta.Season = parsed.Season
		meta.Episode = parsed.Episode
	} else if meta.MediaType == "" {
		meta.MediaType = "movie"
	}
	if details.TMDBID > 0 {
		meta.TMDBID = details.TMDBID
		if details.MediaType != "" {
			meta.MediaType = details.MediaType
		}
		if details.Title != "" {
			meta.TitleCN = details.Title
		}
		if details.OriginalTitle != "" {
			meta.TitleOriginal = details.OriginalTitle
		}
		if details.Year > 0 {
			meta.Year = details.Year
		}
		if details.Overview != "" {
			meta.Overview = details.Overview
		}
		if details.PosterPath != "" {
			meta.PosterPath = details.PosterPath
		}
		if details.BackdropPath != "" {
			meta.BackdropPath = details.BackdropPath
		}
		if details.VoteAverage > 0 {
			meta.VoteAverage = details.VoteAverage
		}
		meta.RuntimeMin = details.RuntimeMin
		if len(details.Genres) > 0 {
			if data, err := json.Marshal(details.Genres); err == nil {
				meta.GenresJSON = string(data)
			}
		}
	}
	return meta
}

func (s *Scraper) searchCandidates(ctx context.Context, parsed ParsedName) ([]TMDBCandidate, []error) {
	var candidates []TMDBCandidate
	var errs []error
	searchTV := func() {
		if parsed.Query == "" {
			return
		}
		items, err := s.TMDB.SearchTV(ctx, parsed.Query, parsed.Year)
		if err != nil {
			errs = append(errs, err)
			return
		}
		candidates = append(candidates, items...)
	}
	searchMovie := func() {
		if parsed.Query == "" {
			return
		}
		items, err := s.TMDB.SearchMovie(ctx, parsed.Query, parsed.Year)
		if err != nil {
			errs = append(errs, err)
			return
		}
		candidates = append(candidates, items...)
	}
	if parsed.IsTV {
		searchTV()
		searchMovie()
	} else {
		searchMovie()
		searchTV()
	}
	return candidates, errs
}

// ScrapeVideo scrapes one video synchronously.
func (s *Scraper) ScrapeVideo(ctx context.Context, src catalog.EnhVideoSource) ScrapeResult {
	result := ScrapeResult{VideoID: src.VideoID, Status: "failed"}
	if s == nil || s.TMDB == nil || s.Catalog == nil {
		result.Error = "scraper is not configured"
		return result
	}
	fileName := strings.TrimSpace(src.FileName)
	if fileName == "" {
		fileName = src.Title
	}
	parsed := ParseVideoSource(fileName, src.Title, src.DirPath)
	candidates, searchErrs := s.searchCandidates(ctx, parsed)
	best, score, matched := BestCandidate(parsed, candidates, s.MinScore)
	if !matched {
		tryTMDB := len(searchErrs) == 0 || len(candidates) > 0
		if meta, fallback := s.scrapeWithDouban(ctx, src, parsed, tryTMDB); meta != nil && fallback != nil {
			if err := s.Catalog.UpsertEnhMediaMeta(ctx, meta); err != nil {
				result.Error = err.Error()
				return result
			}
			return *fallback
		}
	}
	if len(candidates) == 0 {
		meta := &catalog.EnhMediaMeta{
			VideoID: src.VideoID, FilePath: src.FileName, StorageID: src.DriveID,
			MediaType: guessMediaType(parsed), Season: parsed.Season, Episode: parsed.Episode,
			GenresJSON: "[]", MatchStatus: "failed",
		}
		if err := s.Catalog.UpsertEnhMediaMeta(ctx, meta); err != nil && result.Error == "" {
			result.Error = err.Error()
		}
		if len(searchErrs) > 0 && result.Error == "" {
			result.Error = searchErrs[0].Error()
		}
		result.Title = parsed.Query
		return result
	}
	result.TMDBID = best.TMDBID
	result.Score = score
	result.Title = best.Title
	status := "pending"
	if matched {
		status = "auto"
	}
	var details TMDBDetails
	if matched {
		var err error
		if best.MediaType == "tv" {
			details, err = s.TMDB.TVDetails(ctx, best.TMDBID)
		} else {
			details, err = s.TMDB.MovieDetails(ctx, best.TMDBID)
		}
		if err != nil {
			result.Error = err.Error()
		}
	}
	meta := scrapeSources(src, parsed, details, best, score, status)
	if err := s.Catalog.UpsertEnhMediaMeta(ctx, meta); err != nil {
		result.Status = "failed"
		result.Error = err.Error()
		return result
	}
	result.Status = status
	return result
}

func guessMediaType(parsed ParsedName) string {
	if parsed.IsTV {
		return "tv"
	}
	return "movie"
}

// ScrapeBatch scrapes sources with bounded concurrency and returns results in
// input order.
func (s *Scraper) ScrapeBatch(ctx context.Context, sources []catalog.EnhVideoSource) []ScrapeResult {
	if len(sources) == 0 {
		return []ScrapeResult{}
	}
	concurrency := s.Concurrency
	if concurrency <= 0 {
		concurrency = 1
	}
	if concurrency > 8 {
		concurrency = 8
	}
	results := make([]ScrapeResult, len(sources))
	sem := make(chan struct{}, concurrency)
	var wg sync.WaitGroup
	for i, src := range sources {
		wg.Add(1)
		go func(index int, source catalog.EnhVideoSource) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			results[index] = s.ScrapeVideo(ctx, source)
		}(i, src)
	}
	wg.Wait()
	return results
}

// FormatScrapeSummary is used in logs and errors when all searches fail.
func FormatScrapeSummary(results []ScrapeResult) string {
	var matched, pending, failed int
	for _, r := range results {
		switch r.Status {
		case "auto":
			matched++
		case "pending":
			pending++
		default:
			failed++
		}
	}
	return fmt.Sprintf("matched=%d pending=%d failed=%d", matched, pending, failed)
}