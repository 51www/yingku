package enh

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/nianzhibai/91/backend/internal/catalog"
)

const (
	doubanMatchMinScore = 0.60
	doubanCooldown      = 2 * time.Minute
	doubanFailureLimit  = 3
)

var (
	reDoubanSeasonCN = regexp.MustCompile("第\\s*([0-9一二三四五六七八九十两]+)\\s*季")
	reDoubanSeasonEN = regexp.MustCompile("(?i)(?:season\\s*(\\d{1,2})|\\bs(\\d{1,2})\\b)")
	reDoubanSeason   = regexp.MustCompile("(?i)\\s*(?:第\\s*[0-9一二三四五六七八九十两]+\\s*季|season\\s*\\d{1,2}|s\\d{1,2})\\s*$")
)

func stripDoubanSeasonSuffix(title string) string {
	raw := strings.TrimSpace(title)
	clean := strings.TrimSpace(reDoubanSeason.ReplaceAllString(raw, ""))
	if clean == "" {
		return raw
	}
	return clean
}

func doubanQueries(parsed ParsedName) []string {
	q := strings.TrimSpace(parsed.Query)
	if q == "" {
		return nil
	}
	out := []string{}
	add := func(v string) {
		v = strings.TrimSpace(v)
		if v == "" {
			return
		}
		for _, existing := range out {
			if strings.EqualFold(existing, v) {
				return
			}
		}
		out = append(out, v)
	}
	if parsed.Season > 0 {
		add(q + " 第" + ChineseNumeral(parsed.Season) + "季")
	}
	add(q)
	if parsed.Year > 0 {
		add(q + " " + strconv.Itoa(parsed.Year))
	}
	if cleaned := CleanAnimeTitle(q); cleaned != "" && cleaned != q {
		add(cleaned)
	}
	if base := stripDoubanSeasonSuffix(q); base != "" && base != q {
		add(base)
	}
	return out
}

func doubanYear(value string) int {
	value = strings.TrimSpace(value)
	if len(value) > 4 {
		value = value[:4]
	}
	n, err := strconv.Atoi(value)
	if err != nil || n < 1900 || n > 2100 {
		return 0
	}
	return n
}

func doubanSeasonIn(title string) int {
	if m := reDoubanSeasonCN.FindStringSubmatch(title); m != nil {
		return parseSeasonNumber(m[1])
	}
	if m := reDoubanSeasonEN.FindStringSubmatch(title); m != nil {
		raw := m[1]
		if raw == "" {
			raw = m[2]
		}
		if n, err := strconv.Atoi(raw); err == nil {
			return n
		}
	}
	return 0
}

// ScoreDoubanCandidate scores one Douban suggest result. Douban covers Chinese
// TV series and documentaries much better than TMDB, so this mirrors the TMDB
// scoring model while additionally rewarding matching season numbers.
func ScoreDoubanCandidate(parsed ParsedName, candidate DoubanCandidate) float64 {
	title := strings.TrimSpace(candidate.Title)
	if title == "" {
		title = strings.TrimSpace(candidate.SubTitle)
	}
	if title == "" {
		return 0
	}
	similarity := math.Max(TitleSimilarity(parsed.Query, title), TitleSimilarity(parsed.Query, stripDoubanSeasonSuffix(title)))
	if sub := strings.TrimSpace(candidate.SubTitle); sub != "" {
		similarity = math.Max(similarity, TitleSimilarity(parsed.Query, sub))
		similarity = math.Max(similarity, TitleSimilarity(parsed.Query, stripDoubanSeasonSuffix(sub)))
	}
	year := doubanYear(candidate.Year)
	ys := yearScore(parsed.Year, year)
	gotTV := strings.EqualFold(strings.TrimSpace(candidate.Type), "tv") || strings.TrimSpace(candidate.Episode) != ""
	typeScore := 0.35
	if parsed.IsTV == gotTV {
		typeScore = 1
	}
	seasonAdjust := 0.0
	if parsed.Season > 0 {
		if season := doubanSeasonIn(title); season > 0 {
			if season == parsed.Season {
				seasonAdjust = 0.06
			} else {
				seasonAdjust = -0.4
			}
		}
	}
	score := 0.62*similarity + 0.23*ys + 0.10*typeScore + seasonAdjust
	// Douban's full-text search often returns the Chinese title for an English
	// query, so title similarity is zero even for a correct top hit. Trust the
	// search ranking when the text itself does not look alike.
	if candidate.SearchRank > 0 && similarity < 0.2 {
		switch candidate.SearchRank {
		case 1:
			score += 0.42
		case 2:
			score += 0.36
		case 3:
			score += 0.32
		default:
			score += 0.26
		}
	}
	if score < 0 {
		return 0
	}
	if score > 1 {
		return 1
	}
	return score
}

func BestDoubanCandidate(parsed ParsedName, candidates []DoubanCandidate) (DoubanCandidate, float64, bool) {
	var best DoubanCandidate
	bestScore := 0.0
	for _, candidate := range candidates {
		if strings.TrimSpace(candidate.ID) == "" {
			continue
		}
		score := ScoreDoubanCandidate(parsed, candidate)
		if score > bestScore {
			best = candidate
			bestScore = score
		}
	}
	if best.ID == "" {
		return DoubanCandidate{}, 0, false
	}
	return best, bestScore, bestScore >= doubanMatchMinScore
}

func doubanTMDBQueries(parsed ParsedName, subject *DoubanSubject) []string {
	out := []string{}
	add := func(v string) {
		v = strings.TrimSpace(v)
		if v == "" || strings.EqualFold(v, parsed.Query) {
			return
		}
		for _, existing := range out {
			if strings.EqualFold(existing, v) {
				return
			}
		}
		out = append(out, v)
	}
	if subject != nil {
		add(stripDoubanSeasonSuffix(subject.Title))
		add(subject.OriginalTitle)
		for _, alias := range subject.Aka {
			add(alias)
			add(stripDoubanSeasonSuffix(alias))
		}
	}
	return out
}

// DoubanMetaFromSubject builds media metadata from a resolved Douban subject.
// It is shared by automatic scraping and manual bindings.
func DoubanMetaFromSubject(src catalog.EnhVideoSource, parsed ParsedName, subject *DoubanSubject, score float64) *catalog.EnhMediaMeta {
	mediaType := "movie"
	if parsed.IsTV || subject.IsTV || strings.EqualFold(subject.Type, "tv") {
		mediaType = "tv"
	}
	genres := subject.Genres
	if genres == nil {
		genres = []string{}
	}
	genresJSON := "[]"
	if data, err := json.Marshal(genres); err == nil {
		genresJSON = string(data)
	}
	title := strings.TrimSpace(subject.Title)
	if title != "" {
		title = stripDoubanSeasonSuffix(title)
	}
	if title == "" {
		title = strings.TrimSpace(parsed.Query)
	}
	if title == "" {
		title = strings.TrimSpace(src.FileName)
	}
	original := strings.TrimSpace(subject.OriginalTitle)
	if original == "" && len(subject.Aka) > 0 {
		original = strings.TrimSpace(subject.Aka[0])
	}
	// Prefer the TMDB-based year encoded in the library naming
	// (片名 (年份)) over Douban's year when available.
	year := parsed.Year
	if year == 0 {
		year = doubanYear(subject.Year)
	}
	meta := &catalog.EnhMediaMeta{
		VideoID: src.VideoID, FilePath: src.FileName, StorageID: src.DriveID,
		MediaType: mediaType, TMDBID: 0,
		TitleCN: title, TitleOriginal: original, Year: year,
		Overview: strings.TrimSpace(subject.Intro), PosterPath: strings.TrimSpace(subject.PosterURL),
		VoteAverage: subject.Rating, GenresJSON: genresJSON,
		MatchStatus: "auto", MatchScore: score,
	}
	if mediaType == "tv" {
		meta.Season = parsed.Season
		if meta.Season == 0 {
			meta.Season = 1
		}
		meta.Episode = parsed.Episode
	}
	return meta
}

func isNetworkLookupErr(err error) bool {
	if err == nil {
		return false
	}
	var netErr net.Error
	if errors.As(err, &netErr) {
		return true
	}
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return true
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "timeout") || strings.Contains(msg, "deadline") ||
		strings.Contains(msg, "no such host") || strings.Contains(msg, "connection") ||
		strings.Contains(msg, "eof") || strings.Contains(msg, "tls")
}

func (s *Scraper) doubanAllowed() bool {
	s.doubanMu.Lock()
	defer s.doubanMu.Unlock()
	return time.Now().After(s.doubanCooldown)
}

func (s *Scraper) noteDoubanFailure() {
	s.doubanMu.Lock()
	defer s.doubanMu.Unlock()
	s.doubanFailures++
	if s.doubanFailures >= doubanFailureLimit {
		s.doubanFailures = 0
		s.doubanCooldown = time.Now().Add(doubanCooldown)
	}
}

func (s *Scraper) noteDoubanSuccess() {
	s.doubanMu.Lock()
	defer s.doubanMu.Unlock()
	s.doubanFailures = 0
}

// enrichFromTMDBByAlias tries TMDB with the title aliases returned by Douban so
// Douban-matched entries can still gain a TMDB id, backdrop and higher quality
// artwork when an English alias exists.
func (s *Scraper) enrichFromTMDBByAlias(ctx context.Context, meta *catalog.EnhMediaMeta, parsed ParsedName, subject *DoubanSubject) {
	if meta == nil || s.TMDB == nil || !s.tmdbAllowed() {
		return
	}
	for _, query := range doubanTMDBQueries(parsed, subject) {
		aliasParsed := parsed
		aliasParsed.Query = query
		if aliasParsed.Year == 0 {
			aliasParsed.Year = meta.Year
		}
		candidates, errs := s.searchCandidates(ctx, aliasParsed)
		if len(candidates) == 0 {
			if len(errs) > 0 {
				if isNetworkLookupErr(errs[0]) {
					s.noteTMDBFailure()
				}
				return
			}
			continue
		}
		minScore := s.MinScore
		if minScore < 0.7 {
			minScore = 0.7
		}
		best, score, matched := BestCandidate(aliasParsed, candidates, minScore)
		if !matched {
			continue
		}
		meta.TMDBID = best.TMDBID
		meta.MatchScore = score
		var details TMDBDetails
		var err error
		if best.MediaType == "tv" {
			details, err = s.TMDB.TVDetails(ctx, best.TMDBID)
		} else {
			details, err = s.TMDB.MovieDetails(ctx, best.TMDBID)
		}
		if err == nil && details.TMDBID > 0 {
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
			if len(details.Genres) > 0 {
				if data, err := json.Marshal(details.Genres); err == nil {
					meta.GenresJSON = string(data)
				}
			}
			if details.MediaType != "" && !parsed.IsTV {
				meta.MediaType = details.MediaType
			}
		}
		return
	}
}

// scrapeWithDouban resolves one video via Douban when TMDB has no confident
// match. It returns nil when Douban also cannot match the video.
func (s *Scraper) scrapeWithDouban(ctx context.Context, src catalog.EnhVideoSource, parsed ParsedName, tryTMDB bool) (*catalog.EnhMediaMeta, *ScrapeResult) {
	if s.Douban == nil || strings.TrimSpace(parsed.Query) == "" {
		return nil, nil
	}
	if !s.doubanAllowed() {
		return nil, nil
	}
	var candidates []DoubanCandidate
	for _, query := range doubanQueries(parsed) {
		if cached, ok := s.doubanSearchCache.Load(query); ok {
			if items, ok := cached.([]DoubanCandidate); ok {
				if len(items) > 0 {
					candidates = items
					break
				}
				continue
			}
		}
		items, err := s.Douban.Search(ctx, query)
		if err != nil {
			if isNetworkLookupErr(err) {
				s.noteDoubanFailure()
				return nil, nil
			}
			continue
		}
		if len(items) > 0 {
			s.doubanSearchCache.Store(query, items)
			candidates = items
			break
		}
		s.doubanSearchCache.Store(query, []DoubanCandidate{})
	}
	if len(candidates) == 0 {
		return nil, nil
	}
	best, score, matched := BestDoubanCandidate(parsed, candidates)
	if !matched {
		return nil, nil
	}
	var subject *DoubanSubject
	if cached, ok := s.doubanSubjectCache.Load(best.ID); ok {
		if cachedSubject, ok := cached.(*DoubanSubject); ok {
			subject = cachedSubject
		}
	}
	if subject == nil {
		fetched, err := s.Douban.Subject(ctx, best.ID)
		if err != nil || fetched == nil {
			if err != nil && isNetworkLookupErr(err) {
				s.noteDoubanFailure()
			}
			return nil, nil
		}
		s.noteDoubanSuccess()
		if strings.TrimSpace(fetched.Title) == "" {
			fetched.Title = best.Title
		}
		if fetched.Year == "" {
			fetched.Year = best.Year
		}
		if fetched.PosterURL == "" {
			fetched.PosterURL = best.PosterURL
		}
		if fetched.Type == "" {
			fetched.Type = best.Type
		}
		if !fetched.IsTV && (strings.EqualFold(strings.TrimSpace(best.Type), "tv") || strings.TrimSpace(best.Episode) != "") {
			fetched.IsTV = true
		}
		s.doubanSubjectCache.Store(best.ID, fetched)
		subject = fetched
	}
	meta := DoubanMetaFromSubject(src, parsed, subject, score)
	if tryTMDB {
		s.enrichFromTMDBByAlias(ctx, meta, parsed, subject)
	}
	return meta, &ScrapeResult{
		VideoID: src.VideoID,
		Status:  "auto",
		Title:   meta.TitleCN,
		TMDBID:  meta.TMDBID,
		Score:   meta.MatchScore,
	}
}
