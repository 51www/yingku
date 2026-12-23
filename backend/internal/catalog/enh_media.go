package catalog

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// EnhMediaMeta is one row of enh_media_meta, keyed by videos.id.
type EnhMediaMeta struct {
	VideoID       string
	FilePath      string
	StorageID     string
	MediaType     string
	TMDBID        int
	TitleCN       string
	TitleOriginal string
	Year          int
	Overview      string
	PosterPath    string
	BackdropPath  string
	VoteAverage   float64
	RuntimeMin    int
	GenresJSON    string
	Season        int
	Episode       int
	MatchStatus   string
	MatchScore    float64
	Locked        bool
	CreatedAt     int64
	UpdatedAt     int64
}

// UpsertEnhMediaMeta inserts or updates metadata. Automatic updates never
// overwrite a manually locked row; incoming manual rows (Locked=true) always
// replace the existing row.
func (c *Catalog) UpsertEnhMediaMeta(ctx context.Context, meta *EnhMediaMeta) error {
	if c == nil || c.db == nil {
		return fmt.Errorf("catalog: database is not open")
	}
	if meta == nil || meta.VideoID == "" {
		return fmt.Errorf("catalog: enh media meta requires video_id")
	}
	if meta.MediaType == "" {
		meta.MediaType = "unknown"
	}
	if meta.MatchStatus == "" {
		meta.MatchStatus = "pending"
	}
	if meta.GenresJSON == "" {
		meta.GenresJSON = "[]"
	}
	now := time.Now().UnixMilli()
	if meta.CreatedAt == 0 {
		meta.CreatedAt = now
	}
	meta.UpdatedAt = now
	locked := 0
	if meta.Locked {
		locked = 1
	}
	_, err := c.db.ExecContext(ctx, `
		INSERT INTO enh_media_meta (
			video_id, file_path, storage_id, media_type, tmdb_id, title_cn, title_original,
			year, overview, poster_path, backdrop_path, vote_average, runtime_min,
			genres, season, episode, match_status, match_score, locked, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(video_id) DO UPDATE SET
			file_path = excluded.file_path,
			storage_id = excluded.storage_id,
			media_type = excluded.media_type,
			tmdb_id = excluded.tmdb_id,
			title_cn = excluded.title_cn,
			title_original = excluded.title_original,
			year = excluded.year,
			overview = excluded.overview,
			poster_path = excluded.poster_path,
			backdrop_path = excluded.backdrop_path,
			vote_average = excluded.vote_average,
			runtime_min = excluded.runtime_min,
			genres = excluded.genres,
			season = excluded.season,
			episode = excluded.episode,
			match_status = excluded.match_status,
			match_score = excluded.match_score,
			locked = excluded.locked,
			updated_at = excluded.updated_at
		WHERE enh_media_meta.locked = 0 OR excluded.locked = 1`,
		meta.VideoID, meta.FilePath, meta.StorageID, meta.MediaType, nullableInt(meta.TMDBID),
		meta.TitleCN, meta.TitleOriginal, nullableInt(meta.Year), meta.Overview,
		meta.PosterPath, meta.BackdropPath, nullableFloat(meta.VoteAverage), nullableInt(meta.RuntimeMin),
		meta.GenresJSON, nullableInt(meta.Season), nullableInt(meta.Episode), meta.MatchStatus,
		nullableFloat(meta.MatchScore), locked, meta.CreatedAt, meta.UpdatedAt)
	if err != nil {
		return fmt.Errorf("catalog: upsert enh media meta: %w", err)
	}
	return nil
}

func nullableInt(v int) any {
	if v == 0 {
		return nil
	}
	return v
}

func nullableFloat(v float64) any {
	if v == 0 {
		return nil
	}
	return v
}

// GetEnhMediaMeta loads one metadata row; sql.ErrNoRows when absent.
func (c *Catalog) GetEnhMediaMeta(ctx context.Context, videoID string) (*EnhMediaMeta, error) {
	if c == nil || c.db == nil {
		return nil, fmt.Errorf("catalog: database is not open")
	}
	row := c.db.QueryRowContext(ctx, `
		SELECT video_id, file_path, storage_id, media_type, COALESCE(tmdb_id, 0),
		       title_cn, title_original, COALESCE(year, 0), overview, poster_path,
		       backdrop_path, COALESCE(vote_average, 0), COALESCE(runtime_min, 0),
		       genres, COALESCE(season, 0), COALESCE(episode, 0), match_status,
		       COALESCE(match_score, 0), locked, created_at, updated_at
		  FROM enh_media_meta WHERE video_id = ?`, videoID)
	meta := &EnhMediaMeta{}
	var locked int
	if err := row.Scan(
		&meta.VideoID, &meta.FilePath, &meta.StorageID, &meta.MediaType, &meta.TMDBID,
		&meta.TitleCN, &meta.TitleOriginal, &meta.Year, &meta.Overview, &meta.PosterPath,
		&meta.BackdropPath, &meta.VoteAverage, &meta.RuntimeMin, &meta.GenresJSON,
		&meta.Season, &meta.Episode, &meta.MatchStatus, &meta.MatchScore, &locked,
		&meta.CreatedAt, &meta.UpdatedAt,
	); err != nil {
		if err == sql.ErrNoRows {
			return nil, sql.ErrNoRows
		}
		return nil, fmt.Errorf("catalog: get enh media meta: %w", err)
	}
	meta.Locked = locked != 0
	return meta, nil
}
