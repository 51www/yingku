package catalog

import (
	"context"
	"fmt"
	"sort"
	"strings"
)

// EnhFolderDrive describes one configured drive that can be browsed in folder mode.
type EnhFolderDrive struct {
	ID         string
	Kind       string
	Name       string
	VideoCount int
}

// EnhFolderEntry is one sub-directory shown inside a folder listing.
type EnhFolderEntry struct {
	Name          string
	Path          string
	VideoCount    int
	FolderCount   int
	SeriesVideoID string
}

// EnhFolderFile is one visible video inside the current folder.
type EnhFolderFile struct {
	VideoID         string
	FileName        string
	Title           string
	DirPath         string
	MediaType       string
	TMDBID          int
	TitleCN         string
	MatchStatus     string
	Season          int
	Episode         int
	PosterPath      string
	PublishedAt     int64
	SizeBytes       int64
	DurationSeconds int
}

// EnhFolderListing is the response for one drive folder.
type EnhFolderListing struct {
	Drives  []EnhFolderDrive
	DriveID string
	Path    string
	Folders []EnhFolderEntry
	Files   []EnhFolderFile
}

func cleanEnhFolderPath(value string) string {
	value = strings.TrimSpace(value)
	value = strings.ReplaceAll(value, "\\", "/")
	return strings.Trim(value, "/")
}

// ListEnhFolders lists drives, sub-directories and videos for one raw directory.
// It powers the folder browsing mode so resources that were not grouped into a
// wall card can still be reached and opened in the series page.
func (c *Catalog) ListEnhFolders(ctx context.Context, driveID, dirPath string) (*EnhFolderListing, error) {
	if c == nil || c.db == nil {
		return nil, fmt.Errorf("catalog: database is not open")
	}
	path := cleanEnhFolderPath(dirPath)
	driveID = strings.TrimSpace(driveID)

	driveRows, err := c.db.QueryContext(ctx, `
		SELECT id, COALESCE(kind, ''), COALESCE(name, '')
		  FROM drives
		 ORDER BY created_at ASC, id ASC`)
	if err != nil {
		return nil, fmt.Errorf("catalog: list enh folder drives: %w", err)
	}
	drives := []EnhFolderDrive{}
	for driveRows.Next() {
		var d EnhFolderDrive
		if err := driveRows.Scan(&d.ID, &d.Kind, &d.Name); err != nil {
			driveRows.Close()
			return nil, fmt.Errorf("catalog: scan enh folder drive: %w", err)
		}
		drives = append(drives, d)
	}
	if err := driveRows.Err(); err != nil {
		driveRows.Close()
		return nil, fmt.Errorf("catalog: iterate enh folder drives: %w", err)
	}
	driveRows.Close()

	countRows, err := c.db.QueryContext(ctx, `
		SELECT drive_id, COUNT(*)
		  FROM videos
		 WHERE COALESCE(hidden, 0) = 0
		 GROUP BY drive_id`)
	if err != nil {
		return nil, fmt.Errorf("catalog: count enh folder drive videos: %w", err)
	}
	driveCounts := map[string]int{}
	for countRows.Next() {
		var id string
		var n int
		if err := countRows.Scan(&id, &n); err != nil {
			countRows.Close()
			return nil, fmt.Errorf("catalog: scan enh folder drive count: %w", err)
		}
		driveCounts[id] = n
	}
	if err := countRows.Err(); err != nil {
		countRows.Close()
		return nil, fmt.Errorf("catalog: iterate enh folder drive counts: %w", err)
	}
	countRows.Close()
	for i := range drives {
		drives[i].VideoCount = driveCounts[drives[i].ID]
	}

	if driveID == "" {
		best := 0
		for _, d := range drives {
			if driveID == "" || d.VideoCount > best {
				driveID = d.ID
				best = d.VideoCount
			}
		}
	}

	listing := &EnhFolderListing{
		Drives:  drives,
		DriveID: driveID,
		Path:    path,
		Folders: []EnhFolderEntry{},
		Files:   []EnhFolderFile{},
	}
	if driveID == "" {
		return listing, nil
	}

	dirRows, err := c.db.QueryContext(ctx, `
		SELECT COALESCE(dir_path, ''), COUNT(*)
		  FROM videos
		 WHERE COALESCE(hidden, 0) = 0 AND drive_id = ?
		 GROUP BY COALESCE(dir_path, '')`, driveID)
	if err != nil {
		return nil, fmt.Errorf("catalog: list enh folder directories: %w", err)
	}
	dirCounts := map[string]int{}
	for dirRows.Next() {
		var raw string
		var count int
		if err := dirRows.Scan(&raw, &count); err != nil {
			dirRows.Close()
			return nil, fmt.Errorf("catalog: scan enh folder directory: %w", err)
		}
		clean := cleanEnhFolderPath(raw)
		dirCounts[clean] += count
	}
	if err := dirRows.Err(); err != nil {
		dirRows.Close()
		return nil, fmt.Errorf("catalog: iterate enh folder directories: %w", err)
	}
	dirRows.Close()

	prefix := ""
	if path != "" {
		prefix = path + "/"
	}
	folderMap := map[string]*EnhFolderEntry{}
	subfolders := map[string]map[string]bool{}
	for dirPathValue, count := range dirCounts {
		if dirPathValue == path || !strings.HasPrefix(dirPathValue, prefix) {
			continue
		}
		rest := strings.TrimPrefix(dirPathValue, prefix)
		if rest == "" {
			continue
		}
		parts := strings.Split(rest, "/")
		name := parts[0]
		if name == "" {
			continue
		}
		childPath := prefix + name
		entry, ok := folderMap[childPath]
		if !ok {
			entry = &EnhFolderEntry{Name: name, Path: childPath}
			folderMap[childPath] = entry
		}
		entry.VideoCount += count
		if len(parts) > 1 && parts[1] != "" {
			if subfolders[childPath] == nil {
				subfolders[childPath] = map[string]bool{}
			}
			subfolders[childPath][parts[1]] = true
		}
	}
	for childPath, entry := range folderMap {
		entry.FolderCount = len(subfolders[childPath])
		entry.SeriesVideoID = c.enhFolderRepresentativeVideo(ctx, driveID, childPath)
		listing.Folders = append(listing.Folders, *entry)
	}
	sort.SliceStable(listing.Folders, func(i, j int) bool {
		if cmp := naturalCompare(listing.Folders[i].Name, listing.Folders[j].Name); cmp != 0 {
			return cmp < 0
		}
		return listing.Folders[i].Path < listing.Folders[j].Path
	})

	fileRows, err := c.db.QueryContext(ctx, `
		SELECT v.id, COALESCE(v.file_name, ''), COALESCE(v.title, ''), COALESCE(v.dir_path, ''),
		       COALESCE(m.media_type, ''), COALESCE(m.tmdb_id, 0), COALESCE(m.title_cn, ''),
		       COALESCE(m.match_status, 'pending'), COALESCE(m.season, 0), COALESCE(m.episode, 0),
		       COALESCE(m.poster_path, ''), COALESCE(v.published_at, 0),
		       COALESCE(v.size_bytes, 0), COALESCE(v.duration_seconds, 0)
		  FROM videos v
		  LEFT JOIN enh_media_meta m ON m.video_id = v.id
		 WHERE COALESCE(v.hidden, 0) = 0 AND v.drive_id = ? AND COALESCE(v.dir_path, '') = ?`, driveID, path)
	if err != nil {
		return nil, fmt.Errorf("catalog: list enh folder files: %w", err)
	}
	for fileRows.Next() {
		var f EnhFolderFile
		if err := fileRows.Scan(&f.VideoID, &f.FileName, &f.Title, &f.DirPath,
			&f.MediaType, &f.TMDBID, &f.TitleCN, &f.MatchStatus, &f.Season, &f.Episode,
			&f.PosterPath, &f.PublishedAt, &f.SizeBytes, &f.DurationSeconds); err != nil {
			fileRows.Close()
			return nil, fmt.Errorf("catalog: scan enh folder file: %w", err)
		}
		listing.Files = append(listing.Files, f)
	}
	if err := fileRows.Err(); err != nil {
		fileRows.Close()
		return nil, fmt.Errorf("catalog: iterate enh folder files: %w", err)
	}
	fileRows.Close()

	sort.SliceStable(listing.Files, func(i, j int) bool {
		left, right := listing.Files[i], listing.Files[j]
		leftName := left.FileName
		if strings.TrimSpace(leftName) == "" {
			leftName = left.Title
		}
		rightName := right.FileName
		if strings.TrimSpace(rightName) == "" {
			rightName = right.Title
		}
		if cmp := naturalCompare(leftName, rightName); cmp != 0 {
			return cmp < 0
		}
		return left.VideoID < right.VideoID
	})

	return listing, nil
}

func (c *Catalog) enhFolderRepresentativeVideo(ctx context.Context, driveID, folderPath string) string {
	prefix := folderPath + "/"
	var id string
	err := c.db.QueryRowContext(ctx, `
		SELECT v.id
		  FROM videos v
		  LEFT JOIN enh_media_meta m ON m.video_id = v.id
		 WHERE COALESCE(v.hidden, 0) = 0 AND v.drive_id = ?
		   AND (COALESCE(v.dir_path, '') = ? OR substr(COALESCE(v.dir_path, ''), 1, length(?)) = ?)
		 ORDER BY CASE WHEN COALESCE(m.media_type, '') = 'tv' THEN 0 ELSE 1 END,
		          COALESCE(v.published_at, 0) ASC, v.id ASC
		 LIMIT 1`, driveID, folderPath, prefix, prefix).Scan(&id)
	if err != nil {
		return ""
	}
	return id
}
