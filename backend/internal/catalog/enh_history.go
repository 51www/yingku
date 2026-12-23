package catalog

import (
	"context"
	"fmt"
)

// ListEnhHistory returns all watch progress rows for a user, including finished items.
func (c *Catalog) ListEnhHistory(ctx context.Context, userID int64, limit int) ([]EnhContinueItem, error) {
	if c == nil || c.db == nil {
		return nil, fmt.Errorf("catalog: database is not open")
	}
	if userID <= 0 {
		return []EnhContinueItem{}, nil
	}
	if limit <= 0 || limit > 200 {
		limit = 100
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
		   AND (p.position_s > 1 OR COALESCE(p.duration_s, 0) > 0)
		 ORDER BY p.updated_at DESC
		 LIMIT ?`, userID, limit)
	if err != nil {
		return nil, fmt.Errorf("catalog: list enh history: %w", err)
	}
	defer rows.Close()
	out := []EnhContinueItem{}
	for rows.Next() {
		var it EnhContinueItem
		if err := rows.Scan(&it.VideoID, &it.Title, &it.MediaType, &it.TMDBID, &it.Year, &it.Season, &it.Episode, &it.PosterPath, &it.BackdropPath, &it.PositionS, &it.DurationS, &it.UpdatedAt); err != nil {
			return nil, fmt.Errorf("catalog: scan enh history: %w", err)
		}
		out = append(out, it)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("catalog: iterate enh history: %w", err)
	}
	return out, nil
}

func (c *Catalog) DeleteEnhPlayProgress(ctx context.Context, userID int64, videoID string) error {
	if c == nil || c.db == nil {
		return fmt.Errorf("catalog: database is not open")
	}
	_, err := c.db.ExecContext(ctx, `DELETE FROM enh_play_progress WHERE user_id = ? AND video_id = ?`, userID, videoID)
	if err != nil {
		return fmt.Errorf("catalog: delete enh play progress: %w", err)
	}
	return nil
}

func (c *Catalog) ClearEnhPlayHistory(ctx context.Context, userID int64) error {
	if c == nil || c.db == nil {
		return fmt.Errorf("catalog: database is not open")
	}
	_, err := c.db.ExecContext(ctx, `DELETE FROM enh_play_progress WHERE user_id = ?`, userID)
	if err != nil {
		return fmt.Errorf("catalog: clear enh play history: %w", err)
	}
	return nil
}
