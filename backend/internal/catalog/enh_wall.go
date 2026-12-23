package catalog

import (
	"context"
	"fmt"
	"strings"
)

type EnhWallItem struct {
	VideoID      string
	VideoTitle   string
	FileName     string
	MediaType    string
	TMDBID       int
	TitleCN      string
	Year         int
	Overview     string
	PosterPath   string
	BackdropPath string
	VoteAverage  float64
	Season       int
	Episode      int
	EpisodeCount int
	DirPath      string
	MatchStatus  string
	MatchScore   float64
	Locked       bool
	PublishedAt  int64
}

type EnhWallParams struct {
	Page  int
	Size  int
	Type  string
	Sort  string
	Query string
}

const enhWallBaseCTE = `
WITH base AS (
	SELECT v.id AS video_id, COALESCE(v.title, '') AS v_title, COALESCE(v.file_name, '') AS file_name,
	       COALESCE(m.media_type, 'unknown') AS media_type, COALESCE(m.tmdb_id, 0) AS tmdb_id,
	       COALESCE(m.title_cn, '') AS title_cn, COALESCE(m.title_original, '') AS title_original,
	       COALESCE(m.year, 0) AS year, COALESCE(m.overview, '') AS overview,
	       COALESCE(m.poster_path, '') AS poster_path, COALESCE(m.backdrop_path, '') AS backdrop_path,
	       COALESCE(m.vote_average, 0) AS vote_average, COALESCE(m.season, 0) AS season,
	       COALESCE(m.episode, 0) AS episode, COALESCE(m.match_status, 'pending') AS match_status,
	       COALESCE(m.match_score, 0) AS match_score, COALESCE(m.locked, 0) AS locked,
	       COALESCE(v.published_at, 0) AS published_at, COALESCE(v.dir_path, '') AS dir_path,
	       CASE WHEN COALESCE(m.media_type, '') = 'tv' AND COALESCE(m.tmdb_id, 0) > 0 THEN 'tv:' || m.tmdb_id
	            WHEN COALESCE(m.media_type, '') = 'tv' THEN 'dir:' || COALESCE(v.drive_id, '') || '|' || COALESCE(v.dir_path, '')
	            ELSE 'v:' || v.id END AS group_key
	  FROM videos v LEFT JOIN enh_media_meta m ON m.video_id = v.id
	 WHERE COALESCE(v.hidden, 0) = 0
), ranked AS (
	SELECT base.*, ROW_NUMBER() OVER (
	           PARTITION BY group_key
	           ORDER BY COALESCE(season, 0) DESC, COALESCE(episode, 0) DESC, published_at DESC, video_id DESC
	       ) AS rn, COUNT(*) OVER (PARTITION BY group_key) AS episode_count
	  FROM base
)
`

// ListEnhWall merges episodes of the same matched series (same tmdb_id) into one card.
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
	where := []string{"rn = 1"}
	args := []any{}
	switch strings.ToLower(strings.TrimSpace(p.Type)) {
	case "movie":
		where = append(where, "media_type = 'movie'")
	case "tv":
		where = append(where, "media_type = 'tv'")
	case "pending":
		where = append(where, "(media_type = 'unknown' OR (locked = 0 AND match_status IN ('pending', 'failed')))")
	}
	if q := strings.TrimSpace(p.Query); q != "" {
		like := "%" + q + "%"
		where = append(where, "(title_cn LIKE ? OR title_original LIKE ? OR v_title LIKE ? OR file_name LIKE ?)")
		args = append(args, like, like, like, like)
	}
	whereSQL := strings.Join(where, " AND ")
	var total int
	if err := c.db.QueryRowContext(ctx, enhWallBaseCTE+" SELECT COUNT(*) FROM ranked WHERE "+whereSQL, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("catalog: count enh wall: %w", err)
	}
	orderBy := "published_at DESC, video_id ASC"
	switch strings.ToLower(strings.TrimSpace(p.Sort)) {
	case "score":
		orderBy = "vote_average DESC, published_at DESC, video_id ASC"
	case "year":
		orderBy = "year DESC, published_at DESC, video_id ASC"
	case "title":
		orderBy = "COALESCE(NULLIF(title_cn, ''), v_title, file_name) COLLATE NOCASE ASC, video_id ASC"
	}
	args = append(args, p.Size, (p.Page-1)*p.Size)
	rows, err := c.db.QueryContext(ctx, enhWallBaseCTE+`
		SELECT video_id, v_title, file_name, media_type, tmdb_id, title_cn, year, overview,
		       poster_path, backdrop_path, vote_average, season, episode, episode_count,
		       dir_path, match_status, match_score, locked, published_at
		  FROM ranked WHERE `+whereSQL+`
		 ORDER BY `+orderBy+` LIMIT ? OFFSET ?`, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("catalog: list enh wall: %w", err)
	}
	defer rows.Close()
	items := []EnhWallItem{}
	for rows.Next() {
		var it EnhWallItem
		var locked int
		if err := rows.Scan(&it.VideoID, &it.VideoTitle, &it.FileName, &it.MediaType, &it.TMDBID, &it.TitleCN, &it.Year, &it.Overview, &it.PosterPath, &it.BackdropPath, &it.VoteAverage, &it.Season, &it.Episode, &it.EpisodeCount, &it.DirPath, &it.MatchStatus, &it.MatchScore, &locked, &it.PublishedAt); err != nil {
			return nil, 0, fmt.Errorf("catalog: scan enh wall: %w", err)
		}
		it.Locked = locked != 0
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("catalog: iterate enh wall: %w", err)
	}
	return items, total, nil
}
