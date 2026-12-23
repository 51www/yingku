package catalog

import (
	"context"
	"fmt"
)

type EnhTvEpisode struct {
	VideoID      string
	Season       int
	Episode      int
	Title        string
	VideoTitle   string
	FileName     string
	PosterPath   string
	BackdropPath string
	Overview     string
	Year         int
	VoteAverage  float64
	TMDBID       int
	MatchStatus  string
}

// ListEnhTvEpisodes returns every matched episode of one TMDB series ordered by
// season and episode.
func (c *Catalog) ListEnhTvEpisodes(ctx context.Context, tmdbID int) ([]EnhTvEpisode, error) {
	if c == nil || c.db == nil {
		return nil, fmt.Errorf("catalog: database is not open")
	}
	rows, err := c.db.QueryContext(ctx, `
		SELECT m.video_id, COALESCE(m.season, 0), COALESCE(m.episode, 0),
		       COALESCE(m.title_cn, ''), COALESCE(v.title, ''), COALESCE(v.file_name, ''),
		       COALESCE(m.poster_path, ''), COALESCE(m.backdrop_path, ''),
		       COALESCE(m.overview, ''), COALESCE(m.year, 0), COALESCE(m.vote_average, 0),
		       COALESCE(m.tmdb_id, 0), COALESCE(m.match_status, 'pending')
		  FROM enh_media_meta m
		  JOIN videos v ON v.id = m.video_id
		 WHERE m.media_type = 'tv' AND m.tmdb_id = ? AND COALESCE(m.locked, 0) >= 0 AND COALESCE(v.hidden, 0) = 0
		 ORDER BY COALESCE(m.season, 0) ASC, COALESCE(m.episode, 0) ASC, v.published_at ASC, m.video_id ASC`, tmdbID)
	if err != nil {
		return nil, fmt.Errorf("catalog: list enh tv episodes: %w", err)
	}
	defer rows.Close()
	out := []EnhTvEpisode{}
	for rows.Next() {
		var item EnhTvEpisode
		if err := rows.Scan(&item.VideoID, &item.Season, &item.Episode, &item.Title, &item.VideoTitle, &item.FileName, &item.PosterPath, &item.BackdropPath, &item.Overview, &item.Year, &item.VoteAverage, &item.TMDBID, &item.MatchStatus); err != nil {
			return nil, fmt.Errorf("catalog: scan enh tv episode: %w", err)
		}
		out = append(out, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("catalog: iterate enh tv episodes: %w", err)
	}
	return out, nil
}

// ListEnhVideosInDir returns visible videos in one drive directory so unmatched
// series episodes can be grouped for a detail page.
func (c *Catalog) ListEnhVideosInDir(ctx context.Context, driveID, dirPath string) ([]EnhVideoSource, error) {
	if c == nil || c.db == nil {
		return nil, fmt.Errorf("catalog: database is not open")
	}
	rows, err := c.db.QueryContext(ctx, `
		SELECT id, COALESCE(drive_id, ''), COALESCE(file_name, ''), COALESCE(title, ''), COALESCE(dir_path, ''), COALESCE(published_at, 0)
		  FROM videos WHERE COALESCE(hidden, 0) = 0 AND drive_id = ? AND COALESCE(dir_path, '') = ?
		 ORDER BY published_at ASC, id ASC`, driveID, dirPath)
	if err != nil {
		return nil, fmt.Errorf("catalog: list enh videos in dir: %w", err)
	}
	defer rows.Close()
	out := []EnhVideoSource{}
	for rows.Next() {
		var item EnhVideoSource
		if err := rows.Scan(&item.VideoID, &item.DriveID, &item.FileName, &item.Title, &item.DirPath, &item.Published); err != nil {
			return nil, fmt.Errorf("catalog: scan enh videos in dir: %w", err)
		}
		out = append(out, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("catalog: iterate enh videos in dir: %w", err)
	}
	return out, nil
}

// ListEnhVideosInDirPrefix returns visible videos under a directory prefix.
func (c *Catalog) ListEnhVideosInDirPrefix(ctx context.Context, driveID, dirPrefix string) ([]EnhVideoSource, error) {
	if c == nil || c.db == nil {
		return nil, fmt.Errorf("catalog: database is not open")
	}
	rows, err := c.db.QueryContext(ctx, `
		SELECT id, COALESCE(drive_id, ''), COALESCE(file_name, ''), COALESCE(title, ''), COALESCE(dir_path, ''), COALESCE(published_at, 0)
		  FROM videos WHERE COALESCE(hidden, 0) = 0 AND drive_id = ? AND COALESCE(dir_path, '') LIKE ? || '%'
		 ORDER BY published_at ASC, id ASC`, driveID, dirPrefix)
	if err != nil {
		return nil, fmt.Errorf("catalog: list enh videos in dir prefix: %w", err)
	}
	defer rows.Close()
	out := []EnhVideoSource{}
	for rows.Next() {
		var item EnhVideoSource
		if err := rows.Scan(&item.VideoID, &item.DriveID, &item.FileName, &item.Title, &item.DirPath, &item.Published); err != nil {
			return nil, fmt.Errorf("catalog: scan enh videos in prefix: %w", err)
		}
		out = append(out, item)
	}
	return out, rows.Err()
}
