package catalog

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

type EnhFollow struct {
	Key       string
	Title     string
	LastSeen  int
	CreatedAt int64
	UpdatedAt int64
}

func (c *Catalog) ListEnhFollows(ctx context.Context) ([]EnhFollow, error) {
	if c == nil || c.db == nil {
		return nil, fmt.Errorf("catalog: database is not open")
	}
	rows, err := c.db.QueryContext(ctx, `SELECT follow_key, title, last_seen, created_at, updated_at FROM enh_follow ORDER BY updated_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("catalog: list enh follows: %w", err)
	}
	defer rows.Close()
	out := []EnhFollow{}
	for rows.Next() {
		var f EnhFollow
		if err := rows.Scan(&f.Key, &f.Title, &f.LastSeen, &f.CreatedAt, &f.UpdatedAt); err != nil {
			return nil, fmt.Errorf("catalog: scan enh follow: %w", err)
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

func (c *Catalog) UpsertEnhFollow(ctx context.Context, key, title string, lastSeen int) error {
	if c == nil || c.db == nil {
		return fmt.Errorf("catalog: database is not open")
	}
	if strings.TrimSpace(key) == "" {
		return fmt.Errorf("catalog: follow key is required")
	}
	now := time.Now().UnixMilli()
	_, err := c.db.ExecContext(ctx, `
		INSERT INTO enh_follow (follow_key, title, last_seen, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(follow_key) DO UPDATE SET
			title = CASE WHEN excluded.title != '' THEN excluded.title ELSE enh_follow.title END,
			last_seen = MAX(enh_follow.last_seen, excluded.last_seen),
			updated_at = excluded.updated_at`, key, title, lastSeen, now, now)
	if err != nil {
		return fmt.Errorf("catalog: upsert enh follow: %w", err)
	}
	return nil
}

func (c *Catalog) DeleteEnhFollow(ctx context.Context, key string) error {
	if c == nil || c.db == nil {
		return fmt.Errorf("catalog: database is not open")
	}
	_, err := c.db.ExecContext(ctx, `DELETE FROM enh_follow WHERE follow_key = ?`, key)
	if err != nil {
		return fmt.Errorf("catalog: delete enh follow: %w", err)
	}
	return nil
}

// CountEnhFollowEpisodes counts current episodes for a follow key
// ("tmdb:<id>" or "video:<videoID>").
func (c *Catalog) CountEnhFollowEpisodes(ctx context.Context, key string) (int, string, error) {
	if c == nil || c.db == nil {
		return 0, "", fmt.Errorf("catalog: database is not open")
	}
	if strings.HasPrefix(key, "tmdb:") {
		var tmdbID int
		fmt.Sscanf(key, "tmdb:%d", &tmdbID)
		if tmdbID <= 0 {
			return 0, "", nil
		}
		var count int
		var title string
		err := c.db.QueryRowContext(ctx, `
			SELECT COUNT(*), COALESCE(MAX(title_cn), '')
			  FROM enh_media_meta m JOIN videos v ON v.id = m.video_id
			 WHERE m.media_type = 'tv' AND m.tmdb_id = ? AND COALESCE(v.hidden, 0) = 0`, tmdbID).Scan(&count, &title)
		if err != nil && err != sql.ErrNoRows {
			return 0, "", err
		}
		return count, title, nil
	}
	if strings.HasPrefix(key, "video:") {
		videoID := strings.TrimPrefix(key, "video:")
		var driveID, dirPath string
		if err := c.db.QueryRowContext(ctx, `SELECT COALESCE(drive_id,''), COALESCE(dir_path,'') FROM videos WHERE id = ?`, videoID).Scan(&driveID, &dirPath); err != nil {
			if err == sql.ErrNoRows {
				return 0, "", nil
			}
			return 0, "", err
		}
		var count int
		var title string
		err := c.db.QueryRowContext(ctx, `
			SELECT COUNT(*), COALESCE(MAX(title), '')
			  FROM videos WHERE COALESCE(hidden,0) = 0 AND COALESCE(drive_id,'') = ? AND COALESCE(dir_path,'') = ?`, driveID, dirPath).Scan(&count, &title)
		return count, title, err
	}
	return 0, "", nil
}
