package catalog

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// EnhVideoSource is the minimal video record needed to scrape metadata.
type EnhVideoSource struct {
	VideoID   string
	DriveID   string
	FileName  string
	Title     string
	DirPath   string
	Published int64
}

// EnhPendingItem is a pending/failed metadata row joined with its video.
type EnhPendingItem struct {
	VideoID     string
	VideoTitle  string
	FileName    string
	MatchStatus string
	MatchScore  float64
	TMDBID      int
	MediaType   string
	TitleCN     string
	Year        int
	UpdatedAt   int64
}

// EnhScrapeSources returns videos to scrape for the given scope:
// "all", "pending" (no metadata yet or pending/failed and unlocked), or one video.
func (c *Catalog) EnhScrapeSources(ctx context.Context, scope, videoID string, limit int) ([]EnhVideoSource, error) {
	if c == nil || c.db == nil {
		return nil, fmt.Errorf("catalog: database is not open")
	}
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	var rows *sql.Rows
	var err error
	switch scope {
	case "video":
		if videoID == "" {
			return nil, fmt.Errorf("catalog: video scope requires a video id")
		}
		rows, err = c.db.QueryContext(ctx, `
			SELECT v.id, v.drive_id, COALESCE(v.file_name, ''), COALESCE(v.title, ''), COALESCE(v.dir_path, ''), COALESCE(v.published_at, 0)
			  FROM videos v WHERE v.id = ?`, videoID)
	case "pending":
		rows, err = c.db.QueryContext(ctx, `
			SELECT v.id, v.drive_id, COALESCE(v.file_name, ''), COALESCE(v.title, ''), COALESCE(v.dir_path, ''), COALESCE(v.published_at, 0)
			  FROM videos v
			  LEFT JOIN enh_media_meta m ON m.video_id = v.id
			 WHERE COALESCE(v.hidden, 0) = 0
			   AND (m.video_id IS NULL OR (m.locked = 0 AND m.match_status IN ('pending', 'failed')))
			 ORDER BY v.published_at DESC LIMIT ?`, limit)
	default:
		scope = "all"
		rows, err = c.db.QueryContext(ctx, `
			SELECT v.id, v.drive_id, COALESCE(v.file_name, ''), COALESCE(v.title, ''), COALESCE(v.dir_path, ''), COALESCE(v.published_at, 0)
			  FROM videos v
			  LEFT JOIN enh_media_meta m ON m.video_id = v.id
			 WHERE COALESCE(v.hidden, 0) = 0
			 ORDER BY CASE WHEN m.video_id IS NULL OR (m.locked = 0 AND m.match_status IN ('pending', 'failed')) THEN 0 ELSE 1 END,
			          v.published_at DESC
			 LIMIT ?`, limit)
	}
	if err != nil {
		return nil, fmt.Errorf("catalog: list enh scrape sources: %w", err)
	}
	defer rows.Close()
	out := []EnhVideoSource{}
	for rows.Next() {
		var item EnhVideoSource
		if err := rows.Scan(&item.VideoID, &item.DriveID, &item.FileName, &item.Title, &item.DirPath, &item.Published); err != nil {
			return nil, fmt.Errorf("catalog: scan enh scrape source: %w", err)
		}
		out = append(out, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("catalog: iterate enh scrape sources: %w", err)
	}
	return out, nil
}

// ListEnhPending returns unlocked pending/failed metadata rows for review.
func (c *Catalog) ListEnhPending(ctx context.Context, limit int) ([]EnhPendingItem, error) {
	if c == nil || c.db == nil {
		return nil, fmt.Errorf("catalog: database is not open")
	}
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	rows, err := c.db.QueryContext(ctx, `
		SELECT m.video_id, COALESCE(v.title, ''), COALESCE(v.file_name, ''), m.match_status,
		       COALESCE(m.match_score, 0), COALESCE(m.tmdb_id, 0), m.media_type,
		       m.title_cn, COALESCE(m.year, 0), m.updated_at
		  FROM enh_media_meta m
		  LEFT JOIN videos v ON v.id = m.video_id
		 WHERE m.locked = 0 AND m.match_status IN ('pending', 'failed')
		 ORDER BY m.updated_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, fmt.Errorf("catalog: list enh pending: %w", err)
	}
	defer rows.Close()
	out := []EnhPendingItem{}
	for rows.Next() {
		var item EnhPendingItem
		if err := rows.Scan(&item.VideoID, &item.VideoTitle, &item.FileName, &item.MatchStatus, &item.MatchScore, &item.TMDBID, &item.MediaType, &item.TitleCN, &item.Year, &item.UpdatedAt); err != nil {
			return nil, fmt.Errorf("catalog: scan enh pending: %w", err)
		}
		out = append(out, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("catalog: iterate enh pending: %w", err)
	}
	return out, nil
}

// DeleteEnhMediaMeta removes metadata for a video (unbind / re-scrape).
func (c *Catalog) DeleteEnhMediaMeta(ctx context.Context, videoID string) error {
	if c == nil || c.db == nil {
		return fmt.Errorf("catalog: database is not open")
	}
	if _, err := c.db.ExecContext(ctx, `DELETE FROM enh_media_meta WHERE video_id = ?`, videoID); err != nil {
		return fmt.Errorf("catalog: delete enh media meta: %w", err)
	}
	return nil
}

// TouchEnhMediaUpdated is a helper for tests and maintenance when only the
// timestamp changes.
func (c *Catalog) TouchEnhMediaUpdated(ctx context.Context, videoID string) error {
	if c == nil || c.db == nil {
		return fmt.Errorf("catalog: database is not open")
	}
	_, err := c.db.ExecContext(ctx, `UPDATE enh_media_meta SET updated_at = ? WHERE video_id = ?`, time.Now().UnixMilli(), videoID)
	return err
}
