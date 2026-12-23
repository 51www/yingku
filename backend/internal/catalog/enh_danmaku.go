package catalog

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type EnhDanmakuCache struct {
	EpisodeID string
	ItemsJSON string
	ItemCount int
	FetchedAt int64
	ExpireAt  int64
}

func (c *Catalog) UpsertEnhDanmakuBind(ctx context.Context, item *EnhDanmakuBind) error {
	if c == nil || c.db == nil {
		return fmt.Errorf("catalog: database is not open")
	}
	if item == nil || item.VideoID == "" || item.EpisodeID == "" {
		return fmt.Errorf("catalog: enh danmaku bind requires video_id and episode_id")
	}
	if item.Provider == "" {
		item.Provider = "logvar"
	}
	if item.BindType == "" {
		item.BindType = "manual"
	}
	if item.Status == "" {
		item.Status = "ready"
	}
	now := time.Now().UnixMilli()
	_, err := c.db.ExecContext(ctx, `
		INSERT INTO enh_danmaku_bind (video_id, provider, episode_id, anime_id, anime_title, episode_title, bind_type, status, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(video_id) DO UPDATE SET
			provider = excluded.provider, episode_id = excluded.episode_id, anime_id = excluded.anime_id,
			anime_title = excluded.anime_title, episode_title = excluded.episode_title,
			bind_type = excluded.bind_type, status = excluded.status, updated_at = excluded.updated_at`,
		item.VideoID, item.Provider, item.EpisodeID, item.AnimeID, item.AnimeTitle, item.EpisodeTitle, item.BindType, item.Status, now)
	if err != nil {
		return fmt.Errorf("catalog: upsert enh danmaku bind: %w", err)
	}
	item.UpdatedAt = now
	return nil
}

func (c *Catalog) DeleteEnhDanmakuBind(ctx context.Context, videoID string) error {
	if c == nil || c.db == nil {
		return fmt.Errorf("catalog: database is not open")
	}
	if _, err := c.db.ExecContext(ctx, `DELETE FROM enh_danmaku_bind WHERE video_id = ?`, videoID); err != nil {
		return fmt.Errorf("catalog: delete enh danmaku bind: %w", err)
	}
	return nil
}

func (c *Catalog) GetEnhDanmakuCache(ctx context.Context, episodeID string) (*EnhDanmakuCache, error) {
	if c == nil || c.db == nil {
		return nil, fmt.Errorf("catalog: database is not open")
	}
	row := c.db.QueryRowContext(ctx, `SELECT episode_id, items_json, item_count, fetched_at, expire_at FROM enh_danmaku_cache WHERE episode_id = ?`, episodeID)
	item := &EnhDanmakuCache{}
	if err := row.Scan(&item.EpisodeID, &item.ItemsJSON, &item.ItemCount, &item.FetchedAt, &item.ExpireAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("catalog: get enh danmaku cache: %w", err)
	}
	return item, nil
}

func (c *Catalog) UpsertEnhDanmakuCache(ctx context.Context, item *EnhDanmakuCache) error {
	if c == nil || c.db == nil {
		return fmt.Errorf("catalog: database is not open")
	}
	if item == nil || item.EpisodeID == "" {
		return fmt.Errorf("catalog: enh danmaku cache requires episode_id")
	}
	now := time.Now().UnixMilli()
	if item.FetchedAt == 0 {
		item.FetchedAt = now
	}
	_, err := c.db.ExecContext(ctx, `
		INSERT INTO enh_danmaku_cache (episode_id, items_json, item_count, fetched_at, expire_at)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(episode_id) DO UPDATE SET
			items_json = excluded.items_json, item_count = excluded.item_count,
			fetched_at = excluded.fetched_at, expire_at = excluded.expire_at`,
		item.EpisodeID, item.ItemsJSON, item.ItemCount, item.FetchedAt, item.ExpireAt)
	if err != nil {
		return fmt.Errorf("catalog: upsert enh danmaku cache: %w", err)
	}
	return nil
}

func (c *Catalog) DeleteExpiredEnhDanmakuCache(ctx context.Context, nowMillis int64) (int64, error) {
	if c == nil || c.db == nil {
		return 0, fmt.Errorf("catalog: database is not open")
	}
	if nowMillis <= 0 {
		nowMillis = time.Now().UnixMilli()
	}
	res, err := c.db.ExecContext(ctx, `DELETE FROM enh_danmaku_cache WHERE expire_at < ?`, nowMillis)
	if err != nil {
		return 0, fmt.Errorf("catalog: delete expired enh danmaku cache: %w", err)
	}
	n, _ := res.RowsAffected()
	return n, nil
}
