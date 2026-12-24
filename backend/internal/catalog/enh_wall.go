package catalog

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

type EnhWallItem struct {
	VideoID      string
	VideoTitle   string
	FileName     string
	MediaType    string
	TMDBID       int
	TitleCN      string
	Overview     string
	PosterPath   string
	BackdropPath string
	VoteAverage  float64
	Year         int
	Season       int
	Episode      int
	EpisodeCount int
	MatchStatus  string
	MatchScore   float64
	Locked       bool
	PublishedAt  int64
	DirPath      string
	Pending      bool
	ThumbReady   bool
	Genres       []string
}

type EnhWallParams struct {
	Page  int
	Size  int
	Type  string
	Genre string
	Sort  string
	Query string
}

type enhWallRow struct {
	EnhWallItem
	DriveID      string
	TitleOrigRaw string
}

var reWallSeasonDir = regexp.MustCompile(`(?i)^(?:第[0-9一二三四五六七八九十两]+季|season[\s._-]*\d{1,2}|s\d{1,2})$`)

func normalizeWallTitle(value string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(value)) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func wallBaseTitle(fileName, title string) string {
	raw := strings.TrimSpace(fileName)
	if raw == "" {
		raw = strings.TrimSpace(title)
	}
	if idx := strings.LastIndex(raw, "."); idx > 0 {
		ext := strings.ToLower(raw[idx+1:])
		if len(ext) >= 2 && len(ext) <= 5 && !strings.ContainsAny(ext, " /") {
			raw = raw[:idx]
		}
	}
	if idx := strings.IndexAny(raw, ".[（("); idx > 0 {
		raw = raw[:idx]
	}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		raw = title
	}
	return raw
}

func normalizeWallDir(driveID, dirPath string) string {
	clean := strings.Trim(strings.TrimSpace(dirPath), "/")
	parts := strings.Split(clean, "/")
	if len(parts) > 0 && reWallSeasonDir.MatchString(strings.TrimSpace(parts[len(parts)-1])) {
		parts = parts[:len(parts)-1]
		clean = strings.Join(parts, "/")
	}
	return driveID + "|" + strings.ToLower(clean)
}

func wallRowPending(r enhWallRow) bool {
	// "auto" also covers Douban-matched rows (TMDB id stays 0) and
	// "manual" covers explicit user binds; both count as matched.
	if r.Locked || r.MatchStatus == "manual" || r.MatchStatus == "auto" {
		return false
	}
	return true
}

// ListEnhWall returns poster-wall cards. Matched series merge by tmdb_id;
// unmatched episode folders merge by parent show folder; unmatched movies
// merge by normalized title or directory.
func (c *Catalog) ListEnhWall(ctx context.Context, p EnhWallParams) ([]EnhWallItem, int, error) {
	if c == nil || c.db == nil {
		return nil, 0, fmt.Errorf("catalog: database is not open")
	}
	if p.Page < 1 {
		p.Page = 1
	}
	if p.Size <= 0 || p.Size > 100 {
		p.Size = 50
	}
	where := []string{"COALESCE(v.hidden, 0) = 0"}
	args := []any{}
	if q := strings.TrimSpace(p.Query); q != "" {
		like := "%" + q + "%"
		where = append(where, "(COALESCE(m.title_cn, '') LIKE ? OR COALESCE(m.title_original, '') LIKE ? OR COALESCE(v.title, '') LIKE ? OR COALESCE(v.file_name, '') LIKE ?)")
		args = append(args, like, like, like, like)
	}
	rows, err := c.db.QueryContext(ctx, `
		SELECT v.id, COALESCE(v.title, ''), COALESCE(v.file_name, ''),
		       COALESCE(v.drive_id, ''), COALESCE(v.dir_path, ''),
		       COALESCE(m.media_type, 'unknown'), COALESCE(m.tmdb_id, 0),
		       COALESCE(m.title_cn, ''), COALESCE(m.title_original, ''),
		       COALESCE(m.overview, ''), COALESCE(m.poster_path, ''), COALESCE(m.backdrop_path, ''),
		       COALESCE(m.vote_average, 0), COALESCE(m.year, 0),
		       COALESCE(m.season, 0), COALESCE(m.episode, 0),
		       COALESCE(m.match_status, 'pending'), COALESCE(m.match_score, 0),
		       COALESCE(m.locked, 0), COALESCE(v.published_at, 0), COALESCE(m.genres, '[]'),
		       CASE WHEN COALESCE(v.thumbnail_url, '') <> '' THEN 1 ELSE 0 END
		  FROM videos v LEFT JOIN enh_media_meta m ON m.video_id = v.id
		 WHERE `+strings.Join(where, " AND "), args...)
	if err != nil {
		return nil, 0, fmt.Errorf("catalog: list enh wall rows: %w", err)
	}
	var allRows []enhWallRow
	for rows.Next() {
		var r enhWallRow
		var locked int
		var thumbReady int
		var genresJSON string
		if err := rows.Scan(&r.VideoID, &r.VideoTitle, &r.FileName, &r.DriveID, &r.DirPath,
			&r.MediaType, &r.TMDBID, &r.TitleCN, &r.TitleOrigRaw, &r.Overview, &r.PosterPath, &r.BackdropPath,
			&r.VoteAverage, &r.Year, &r.Season, &r.Episode, &r.MatchStatus, &r.MatchScore, &locked, &r.PublishedAt, &genresJSON,
			&thumbReady); err != nil {
			rows.Close()
			return nil, 0, fmt.Errorf("catalog: scan enh wall rows: %w", err)
		}
		r.Locked = locked != 0
		r.ThumbReady = thumbReady != 0
		r.Pending = wallRowPending(r)
		r.Genres = parseWallGenres(genresJSON)
		allRows = append(allRows, r)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, 0, fmt.Errorf("catalog: iterate enh wall rows: %w", err)
	}
	rows.Close()

	matchedByTitle := map[string]string{}
	for _, r := range allRows {
		if r.TMDBID > 0 && r.MediaType != "tv" {
			key := fmt.Sprintf("movie:%d", r.TMDBID)
			for _, cand := range []string{r.TitleCN, r.TitleOrigRaw, wallBaseTitle(r.FileName, r.VideoTitle)} {
				if n := normalizeWallTitle(cand); n != "" {
					matchedByTitle[n] = key
				}
			}
		}
	}

	rowKey := func(r enhWallRow) string {
		if r.MediaType == "tv" && r.TMDBID > 0 {
			return fmt.Sprintf("tv:%d", r.TMDBID)
		}
		if r.MediaType == "tv" {
			return "tvdir:" + normalizeWallDir(r.DriveID, r.DirPath)
		}
		if r.TMDBID > 0 {
			return fmt.Sprintf("movie:%d", r.TMDBID)
		}
		base := normalizeWallTitle(wallBaseTitle(r.FileName, r.VideoTitle))
		if key, ok := matchedByTitle[base]; ok && base != "" {
			return key
		}
		if base == "" {
			return "video:" + r.VideoID
		}
		return "file:" + normalizeWallDir(r.DriveID, r.DirPath) + "|" + base
	}

	groups := map[string]*EnhWallItem{}
	order := []string{}
	betterRep := func(candidate enhWallRow, current *EnhWallItem) bool {
		curMatched := current.TMDBID > 0
		candMatched := candidate.TMDBID > 0
		if curMatched != candMatched {
			return candMatched
		}
		if current.MediaType == "tv" {
			if candidate.Season != current.Season {
				return candidate.Season > current.Season
			}
			if candidate.Episode != current.Episode {
				return candidate.Episode > current.Episode
			}
		}
		rank := map[string]int{"auto": 3, "manual": 3, "pending": 2, "failed": 1, "": 0}
		if rank[candidate.MatchStatus] != rank[current.MatchStatus] {
			return rank[candidate.MatchStatus] > rank[current.MatchStatus]
		}
		return candidate.PublishedAt > current.PublishedAt
	}
	for _, r := range allRows {
		key := rowKey(r)
		g, exists := groups[key]
		if !exists {
			g = &EnhWallItem{
				VideoID: r.VideoID, VideoTitle: r.VideoTitle, FileName: r.FileName,
				MediaType: r.MediaType, TMDBID: r.TMDBID, TitleCN: r.TitleCN,
				Overview: r.Overview, PosterPath: r.PosterPath, BackdropPath: r.BackdropPath,
				VoteAverage: r.VoteAverage, Year: r.Year, Season: r.Season, Episode: r.Episode,
				EpisodeCount: 1, MatchStatus: r.MatchStatus, MatchScore: r.MatchScore,
				Locked: r.Locked, PublishedAt: r.PublishedAt, DirPath: r.DirPath, Pending: r.Pending,
				ThumbReady: r.ThumbReady, Genres: r.Genres,
			}
			groups[key] = g
			order = append(order, key)
		} else {
			g.EpisodeCount++
			g.Pending = g.Pending || r.Pending
			if len(g.Genres) == 0 && len(r.Genres) > 0 {
				g.Genres = r.Genres
			}
			if betterRep(r, g) {
				g.VideoID = r.VideoID
				g.VideoTitle = r.VideoTitle
				g.FileName = r.FileName
				g.MediaType = r.MediaType
				g.TMDBID = r.TMDBID
				if r.TitleCN != "" {
					g.TitleCN = r.TitleCN
				}
				if r.Overview != "" {
					g.Overview = r.Overview
				}
				if r.PosterPath != "" {
					g.PosterPath = r.PosterPath
				}
				if r.BackdropPath != "" {
					g.BackdropPath = r.BackdropPath
				}
				if r.VoteAverage > 0 {
					g.VoteAverage = r.VoteAverage
				}
				if r.Year > 0 {
					g.Year = r.Year
				}
				if len(r.Genres) > 0 {
					g.Genres = r.Genres
				}
				g.Season = r.Season
				g.Episode = r.Episode
				g.MatchStatus = r.MatchStatus
				g.MatchScore = r.MatchScore
				g.Locked = g.Locked || r.Locked
				g.PublishedAt = r.PublishedAt
				g.DirPath = r.DirPath
				g.ThumbReady = r.ThumbReady
			}
		}
	}

	filterType := strings.ToLower(strings.TrimSpace(p.Type))
	filterGenre := canonicalWallGenre(p.Genre)
	items := make([]EnhWallItem, 0, len(groups))
	for _, key := range order {
		g := groups[key]
		switch filterType {
		case "movie":
			if g.MediaType != "movie" {
				continue
			}
		case "tv":
			if g.MediaType != "tv" {
				continue
			}
		case "pending":
			if !g.Pending {
				continue
			}
		}
		if filterGenre != "" && !enhWallMatchesGenre(g, filterGenre) {
			continue
		}
		items = append(items, *g)
	}
	switch strings.ToLower(strings.TrimSpace(p.Sort)) {
	case "score":
		sort.SliceStable(items, func(i, j int) bool {
			if items[i].VoteAverage != items[j].VoteAverage {
				return items[i].VoteAverage > items[j].VoteAverage
			}
			return items[i].PublishedAt > items[j].PublishedAt
		})
	case "year":
		sort.SliceStable(items, func(i, j int) bool {
			if items[i].Year != items[j].Year {
				return items[i].Year > items[j].Year
			}
			return items[i].PublishedAt > items[j].PublishedAt
		})
	case "title":
		sort.SliceStable(items, func(i, j int) bool {
			ti := items[i].TitleCN
			if ti == "" {
				ti = items[i].VideoTitle
			}
			tj := items[j].TitleCN
			if tj == "" {
				tj = items[j].VideoTitle
			}
			return strings.ToLower(ti) < strings.ToLower(tj)
		})
	default:
		sort.SliceStable(items, func(i, j int) bool { return items[i].PublishedAt > items[j].PublishedAt })
	}
	total := len(items)
	start := (p.Page - 1) * p.Size
	if start >= total {
		return []EnhWallItem{}, total, nil
	}
	end := start + p.Size
	if end > total {
		end = total
	}
	return items[start:end], total, nil
}

func parseWallGenres(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "[]" {
		return nil
	}
	var genres []string
	if err := json.Unmarshal([]byte(raw), &genres); err != nil {
		return nil
	}
	out := make([]string, 0, len(genres))
	for _, g := range genres {
		if s := strings.TrimSpace(g); s != "" {
			out = append(out, s)
		}
	}
	return out
}

var wallGenreKeywords = []struct {
	Key      string
	Keywords []string
}{
	{"documentary", []string{"纪录", "纪录片", "记录片", "documentary"}},
	{"animation", []string{"动画", "动漫", "animation", "anime"}},
	{"variety", []string{"综艺", "真人秀", "脱口秀", "reality", "talk show", "variety"}},
	{"scifi", []string{"科幻", "奇幻", "sci-fi", "scifi", "science fiction", "fantasy"}},
	{"comedy", []string{"喜剧", "comedy"}},
	{"action", []string{"动作", "冒险", "action", "adventure"}},
	{"romance", []string{"爱情", "恋爱", "romance"}},
	{"mystery", []string{"悬疑", "惊悚", "神秘", "mystery", "thriller", "suspense"}},
	{"crime", []string{"犯罪", "警匪", "crime"}},
	{"horror", []string{"恐怖", "horror"}},
	{"drama", []string{"剧情", "肥皂剧", "drama", "soap"}},
	{"family", []string{"家庭", "儿童", "family", "kids"}},
	{"war", []string{"战争", "历史", "政治", "war", "history", "politics"}},
	{"music", []string{"音乐", "歌舞", "music", "musical"}},
}

func canonicalWallGenre(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	if value == "" {
		return ""
	}
	for _, entry := range wallGenreKeywords {
		for _, keyword := range entry.Keywords {
			if value == keyword || strings.Contains(value, keyword) {
				return entry.Key
			}
		}
	}
	return value
}

func wallMatchGenreKeyword(text, want string) bool {
	text = strings.ToLower(strings.TrimSpace(text))
	for _, entry := range wallGenreKeywords {
		if entry.Key != want {
			continue
		}
		for _, keyword := range entry.Keywords {
			if strings.Contains(text, keyword) {
				return true
			}
		}
	}
	return false
}

func enhWallMatchesGenre(item *EnhWallItem, want string) bool {
	if item == nil || want == "" {
		return true
	}
	for _, genre := range item.Genres {
		if wallMatchGenreKeyword(genre, want) {
			return true
		}
	}
	if len(item.Genres) == 0 {
		// Older metadata rows may predate genre persistence; infer the broad
		// categories from title/overview/folder text when possible.
		text := strings.Join([]string{item.TitleCN, item.Overview, item.FileName, item.DirPath}, " ")
		return wallMatchGenreKeyword(text, want)
	}
	return false
}
