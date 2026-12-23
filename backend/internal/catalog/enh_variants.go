package catalog

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"strings"
)

type EnhVariant struct {
	VideoID   string
	Title     string
	FileName  string
	SizeBytes int64
	Quality   string
}

var (
	reQuality4K    = regexp.MustCompile(`(?i)(?:2160p|4k|uhd)`)
	reQuality1080  = regexp.MustCompile(`(?i)1080p?`)
	reQuality720   = regexp.MustCompile(`(?i)720p`)
	reQualityHDR   = regexp.MustCompile(`(?i)(?:hdr10\+|hdr10|hdr|dolby\s*vision|dv)`)
	reQualityRemux = regexp.MustCompile(`(?i)remux`)
)

func variantQuality(name string) string {
	parts := []string{}
	if reQuality4K.MatchString(name) {
		parts = append(parts, "4K")
	} else if reQuality1080.MatchString(name) {
		parts = append(parts, "1080P")
	} else if reQuality720.MatchString(name) {
		parts = append(parts, "720P")
	}
	if reQualityHDR.MatchString(name) {
		parts = append(parts, "HDR")
	}
	if reQualityRemux.MatchString(name) {
		parts = append(parts, "REMUX")
	}
	if len(parts) == 0 {
		return "默认线路"
	}
	return strings.Join(parts, " · ")
}

// ListEnhVariants finds other files representing the same movie or episode
// (same tmdb_id, or same normalized title in the same directory for unmatched).
func (c *Catalog) ListEnhVariants(ctx context.Context, videoID string) ([]EnhVariant, error) {
	if c == nil || c.db == nil {
		return nil, fmt.Errorf("catalog: database is not open")
	}
	var metaType string
	var tmdbID, season, episode int
	err := c.db.QueryRowContext(ctx, `SELECT COALESCE(media_type,''), COALESCE(tmdb_id,0), COALESCE(season,0), COALESCE(episode,0) FROM enh_media_meta WHERE video_id = ?`, videoID).Scan(&metaType, &tmdbID, &season, &episode)
	if err != nil && err != sql.ErrNoRows {
		return nil, fmt.Errorf("catalog: load variant meta: %w", err)
	}
	var rows *sql.Rows
	if tmdbID > 0 {
		if metaType == "tv" && season > 0 && episode > 0 {
			rows, err = c.db.QueryContext(ctx, `
				SELECT v.id, COALESCE(NULLIF(m.title_cn,''), v.title, v.file_name, ''), COALESCE(v.file_name,''), COALESCE(v.size_bytes,0)
				  FROM videos v JOIN enh_media_meta m ON m.video_id = v.id
				 WHERE COALESCE(v.hidden,0) = 0 AND m.tmdb_id = ? AND COALESCE(m.media_type,'') = 'tv'
				   AND COALESCE(m.season,0) = ? AND COALESCE(m.episode,0) = ?
				 ORDER BY COALESCE(v.size_bytes,0) DESC, v.id ASC`, tmdbID, season, episode)
		} else {
			rows, err = c.db.QueryContext(ctx, `
				SELECT v.id, COALESCE(NULLIF(m.title_cn,''), v.title, v.file_name, ''), COALESCE(v.file_name,''), COALESCE(v.size_bytes,0)
				  FROM videos v JOIN enh_media_meta m ON m.video_id = v.id
				 WHERE COALESCE(v.hidden,0) = 0 AND m.tmdb_id = ? AND COALESCE(m.media_type,'') = ?
				 ORDER BY COALESCE(v.size_bytes,0) DESC, v.id ASC`, tmdbID, metaType)
		}
		if err != nil {
			return nil, fmt.Errorf("catalog: list variants by tmdb: %w", err)
		}
	} else {
		var driveID, dirPath, fileName, title string
		if err := c.db.QueryRowContext(ctx, `SELECT COALESCE(drive_id,''), COALESCE(dir_path,''), COALESCE(file_name,''), COALESCE(title,'') FROM videos WHERE id = ?`, videoID).Scan(&driveID, &dirPath, &fileName, &title); err != nil {
			if err == sql.ErrNoRows {
				return []EnhVariant{}, nil
			}
			return nil, fmt.Errorf("catalog: load variant video: %w", err)
		}
		rows, err = c.db.QueryContext(ctx, `
			SELECT v.id, COALESCE(v.title, v.file_name, ''), COALESCE(v.file_name,''), COALESCE(v.size_bytes,0), COALESCE(NULLIF(m.title_cn,''), '')
			  FROM videos v LEFT JOIN enh_media_meta m ON m.video_id = v.id
			 WHERE COALESCE(v.hidden,0) = 0 AND COALESCE(v.drive_id,'') = ? AND COALESCE(v.dir_path,'') = ?
			 ORDER BY COALESCE(v.size_bytes,0) DESC, v.id ASC`, driveID, dirPath)
		if err != nil {
			return nil, fmt.Errorf("catalog: list variants by dir: %w", err)
		}
		base := normalizeWallTitle(wallBaseTitle(fileName, title))
		defer rows.Close()
		out := []EnhVariant{}
		for rows.Next() {
			var item EnhVariant
			var metaTitle string
			if err := rows.Scan(&item.VideoID, &item.Title, &item.FileName, &item.SizeBytes, &metaTitle); err != nil {
				return nil, err
			}
			if base != "" && normalizeWallTitle(wallBaseTitle(item.FileName, item.Title)) != base {
				continue
			}
			item.Quality = variantQuality(item.FileName)
			out = append(out, item)
		}
		return out, rows.Err()
	}
	defer rows.Close()
	out := []EnhVariant{}
	for rows.Next() {
		var item EnhVariant
		if err := rows.Scan(&item.VideoID, &item.Title, &item.FileName, &item.SizeBytes); err != nil {
			return nil, fmt.Errorf("catalog: scan variant: %w", err)
		}
		item.Quality = variantQuality(item.FileName)
		out = append(out, item)
	}
	return out, rows.Err()
}
