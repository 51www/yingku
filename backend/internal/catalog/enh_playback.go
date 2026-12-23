package catalog

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type EnhMediaSkip struct {
	VideoID    string
	IntroEnd   float64
	OutroStart float64
	Source     string
	Enabled    bool
	UpdatedAt  int64
}

type EnhSeasonSkip struct {
	TMDBID     int
	Season     int
	IntroEnd   float64
	OutroStart float64
	UpdatedAt  int64
}

type EnhPlayProgress struct {
	UserID    int64
	VideoID   string
	PositionS float64
	DurationS float64
	UpdatedAt int64
}

type EnhDanmakuBind struct {
	VideoID      string
	Provider     string
	EpisodeID    string
	AnimeID      string
	AnimeTitle   string
	EpisodeTitle string
	BindType     string
	Status       string
	UpdatedAt    int64
}

func (c *Catalog) GetEnhMediaSkip(ctx context.Context, videoID string) (*EnhMediaSkip, error) {
	if c == nil || c.db == nil {
		return nil, fmt.Errorf("catalog: database is not open")
	}
	row := c.db.QueryRowContext(ctx, `SELECT video_id, COALESCE(intro_end, 0), COALESCE(outro_start, 0), source, enabled, updated_at FROM enh_media_skip WHERE video_id = ?`, videoID)
	item := &EnhMediaSkip{}
	var enabled int
	if err := row.Scan(&item.VideoID, &item.IntroEnd, &item.OutroStart, &item.Source, &enabled, &item.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("catalog: get enh media skip: %w", err)
	}
	item.Enabled = enabled != 0
	return item, nil
}

func (c *Catalog) UpsertEnhMediaSkip(ctx context.Context, item *EnhMediaSkip) error {
	if c == nil || c.db == nil {
		return fmt.Errorf("catalog: database is not open")
	}
	if item == nil || item.VideoID == "" {
		return fmt.Errorf("catalog: enh media skip requires video_id")
	}
	if item.Source == "" {
		item.Source = "manual"
	}
	enabled := 0
	if item.Enabled {
		enabled = 1
	}
	now := time.Now().UnixMilli()
	_, err := c.db.ExecContext(ctx, `
		INSERT INTO enh_media_skip (video_id, intro_end, outro_start, source, confidence, enabled, updated_at)
		VALUES (?, ?, ?, ?, NULL, ?, ?)
		ON CONFLICT(video_id) DO UPDATE SET
			intro_end = excluded.intro_end, outro_start = excluded.outro_start,
			source = excluded.source, enabled = excluded.enabled, updated_at = excluded.updated_at`,
		item.VideoID, nullableFloatValue(item.IntroEnd), nullableFloatValue(item.OutroStart), item.Source, enabled, now)
	if err != nil {
		return fmt.Errorf("catalog: upsert enh media skip: %w", err)
	}
	item.UpdatedAt = now
	return nil
}

func nullableFloatValue(v float64) any {
	if v <= 0 {
		return nil
	}
	return v
}

func (c *Catalog) GetEnhSeasonSkip(ctx context.Context, tmdbID, season int) (*EnhSeasonSkip, error) {
	if c == nil || c.db == nil {
		return nil, fmt.Errorf("catalog: database is not open")
	}
	row := c.db.QueryRowContext(ctx, `SELECT tmdb_id, season, COALESCE(intro_end, 0), COALESCE(outro_start, 0), updated_at FROM enh_season_skip WHERE tmdb_id = ? AND season = ?`, tmdbID, season)
	item := &EnhSeasonSkip{}
	if err := row.Scan(&item.TMDBID, &item.Season, &item.IntroEnd, &item.OutroStart, &item.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("catalog: get enh season skip: %w", err)
	}
	return item, nil
}

func (c *Catalog) UpsertEnhSeasonSkip(ctx context.Context, item *EnhSeasonSkip) error {
	if c == nil || c.db == nil {
		return fmt.Errorf("catalog: database is not open")
	}
	if item == nil || item.TMDBID <= 0 || item.Season <= 0 {
		return fmt.Errorf("catalog: enh season skip requires tmdb_id and season")
	}
	now := time.Now().UnixMilli()
	_, err := c.db.ExecContext(ctx, `
		INSERT INTO enh_season_skip (tmdb_id, season, intro_end, outro_start, updated_at)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(tmdb_id, season) DO UPDATE SET
			intro_end = excluded.intro_end, outro_start = excluded.outro_start, updated_at = excluded.updated_at`,
		item.TMDBID, item.Season, nullableFloatValue(item.IntroEnd), nullableFloatValue(item.OutroStart), now)
	if err != nil {
		return fmt.Errorf("catalog: upsert enh season skip: %w", err)
	}
	item.UpdatedAt = now
	return nil
}

func (c *Catalog) GetEnhPlayProgress(ctx context.Context, userID int64, videoID string) (*EnhPlayProgress, error) {
	if c == nil || c.db == nil {
		return nil, fmt.Errorf("catalog: database is not open")
	}
	row := c.db.QueryRowContext(ctx, `SELECT user_id, video_id, position_s, COALESCE(duration_s, 0), updated_at FROM enh_play_progress WHERE user_id = ? AND video_id = ?`, userID, videoID)
	item := &EnhPlayProgress{}
	if err := row.Scan(&item.UserID, &item.VideoID, &item.PositionS, &item.DurationS, &item.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("catalog: get enh play progress: %w", err)
	}
	return item, nil
}

func (c *Catalog) UpsertEnhPlayProgress(ctx context.Context, item *EnhPlayProgress) error {
	if c == nil || c.db == nil {
		return fmt.Errorf("catalog: database is not open")
	}
	if item == nil || item.UserID <= 0 || item.VideoID == "" {
		return fmt.Errorf("catalog: enh play progress requires user_id and video_id")
	}
	now := time.Now().UnixMilli()
	_, err := c.db.ExecContext(ctx, `
		INSERT INTO enh_play_progress (user_id, video_id, position_s, duration_s, updated_at)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(user_id, video_id) DO UPDATE SET
			position_s = excluded.position_s, duration_s = excluded.duration_s, updated_at = excluded.updated_at`,
		item.UserID, item.VideoID, item.PositionS, nullableFloatValue(item.DurationS), now)
	if err != nil {
		return fmt.Errorf("catalog: upsert enh play progress: %w", err)
	}
	item.UpdatedAt = now
	return nil
}

func (c *Catalog) GetEnhDanmakuBind(ctx context.Context, videoID string) (*EnhDanmakuBind, error) {
	if c == nil || c.db == nil {
		return nil, fmt.Errorf("catalog: database is not open")
	}
	row := c.db.QueryRowContext(ctx, `SELECT video_id, provider, episode_id, anime_id, anime_title, episode_title, bind_type, status, updated_at FROM enh_danmaku_bind WHERE video_id = ?`, videoID)
	item := &EnhDanmakuBind{}
	if err := row.Scan(&item.VideoID, &item.Provider, &item.EpisodeID, &item.AnimeID, &item.AnimeTitle, &item.EpisodeTitle, &item.BindType, &item.Status, &item.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("catalog: get enh danmaku bind: %w", err)
	}
	return item, nil
}
