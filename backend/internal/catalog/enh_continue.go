package catalog

import (
	"context"
	"fmt"
)

type EnhContinueItem struct {
	VideoID      string
	Title        string
	MediaType    string
	TMDBID       int
	Year         int
	Season       int
	Episode      int
	PosterPath   string
	BackdropPath string
	PositionS    float64
	DurationS    float64
	UpdatedAt    int64
}

// ListEnhContinueWatching returns unfinished playback progress for one user.
func (c *Catalog) ListEnhContinueWatching(ctx context.Context, userID int64, limit int) ([]EnhContinueItem, error) {
	if c == nil || c.db == nil {
		return nil, fmt.Errorf("catalog: database is not open")
	}
	if userID <= 0 {
		return []EnhContinueItem{}, nil
	}
	if limit <= 0 || limit > 50 {
		limit = 12
	}
	rows, err := c.db.QueryContext(ctx, `
		SELECT p.video_id, COALESCE(NULLIF(m.title_cn, ''), v.title, v.file_name, ''),
		       COALESCE(m.media_type, 'unknown'), COALESCE(m.tmdb_id, 0), COALESCE(m.year, 0),
		       COALESCE(m.season, 0), COALESCE(m.episode, 0),
		       COALESCE(m.poster_path, ''), COALESCE(m.backdrop_path, ''),
		       p.position_s, COALESCE(p.duration_s, 0), p.updated_at
		  FROM enh_play_progress p
		  JOIN videos v ON v.id = p.video_id
		  LEFT JOIN enh_media_meta m ON m.video_id = p.video_id
		 WHERE p.user_id = ? AND COALESCE(v.hidden, 0) = 0
		   AND p.position_s > 5
		   AND (p.duration_s IS NULL OR p.duration_s <= 0 OR p.position_s < p.duration_s - 15)
		 ORDER BY p.updated_at DESC
		 LIMIT ?`, userID, limit)
	if err != nil {
		return nil, fmt.Errorf("catalog: list enh continue watching: %w", err)
	}
	defer rows.Close()
	out := []EnhContinueItem{}
	for rows.Next() {
		var it EnhContinueItem
		if err := rows.Scan(&it.VideoID, &it.Title, &it.MediaType, &it.TMDBID, &it.Year, &it.Season, &it.Episode, &it.PosterPath, &it.BackdropPath, &it.PositionS, &it.DurationS, &it.UpdatedAt); err != nil {
			return nil, fmt.Errorf("catalog: scan enh continue: %w", err)
		}
		out = append(out, it)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("catalog: iterate enh continue: %w", err)
	}
	return out, nil
}
