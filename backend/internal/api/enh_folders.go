package api

import (
	"net/http"
	"net/url"

	"github.com/nianzhibai/91/backend/internal/enh"
)

type enhFolderDriveDTO struct {
	ID         string `json:"id"`
	Kind       string `json:"kind"`
	Name       string `json:"name"`
	VideoCount int    `json:"videoCount"`
}

type enhFolderEntryDTO struct {
	Name          string `json:"name"`
	Path          string `json:"path"`
	VideoCount    int    `json:"videoCount"`
	FolderCount   int    `json:"folderCount"`
	SeriesVideoID string `json:"seriesVideoId"`
}

type enhFolderFileDTO struct {
	VideoID         string `json:"videoId"`
	FileName        string `json:"fileName"`
	Title           string `json:"title"`
	DirPath         string `json:"dirPath"`
	MediaType       string `json:"mediaType"`
	TMDBID          int    `json:"tmdbId"`
	TitleCN         string `json:"titleCn"`
	MatchStatus     string `json:"matchStatus"`
	Season          int    `json:"season"`
	Episode         int    `json:"episode"`
	PosterURL       string `json:"posterUrl"`
	ThumbURL        string `json:"thumbUrl"`
	PublishedAt     int64  `json:"publishedAt"`
	SizeBytes       int64  `json:"sizeBytes"`
	DurationSeconds int    `json:"durationSeconds"`
}

type enhFolderResponse struct {
	Drives  []enhFolderDriveDTO `json:"drives"`
	DriveID string              `json:"driveId"`
	Path    string              `json:"path"`
	Folders []enhFolderEntryDTO `json:"folders"`
	Files   []enhFolderFileDTO  `json:"files"`
}

func (s *Server) handleEnhFolders(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if s.enhDisabled(w, r) {
		return
	}
	values, err := s.currentEnhValues(r)
	if err != nil {
		writeServiceUnavailable(w, r, "read enhancement settings", err)
		return
	}
	q := r.URL.Query()
	listing, err := s.Catalog.ListEnhFolders(r.Context(), q.Get("drive"), q.Get("path"))
	if err != nil {
		writeServiceUnavailable(w, r, "list enhancement folders", err)
		return
	}
	resp := enhFolderResponse{
		Drives:  make([]enhFolderDriveDTO, 0, len(listing.Drives)),
		DriveID: listing.DriveID,
		Path:    listing.Path,
		Folders: make([]enhFolderEntryDTO, 0, len(listing.Folders)),
		Files:   make([]enhFolderFileDTO, 0, len(listing.Files)),
	}
	for _, d := range listing.Drives {
		resp.Drives = append(resp.Drives, enhFolderDriveDTO{ID: d.ID, Kind: d.Kind, Name: d.Name, VideoCount: d.VideoCount})
	}
	for _, f := range listing.Folders {
		resp.Folders = append(resp.Folders, enhFolderEntryDTO{
			Name: f.Name, Path: f.Path, VideoCount: f.VideoCount, FolderCount: f.FolderCount, SeriesVideoID: f.SeriesVideoID,
		})
	}
	for _, f := range listing.Files {
		resp.Files = append(resp.Files, enhFolderFileDTO{
			VideoID: f.VideoID, FileName: f.FileName, Title: f.Title, DirPath: f.DirPath,
			MediaType: f.MediaType, TMDBID: f.TMDBID, TitleCN: f.TitleCN, MatchStatus: f.MatchStatus,
			Season: f.Season, Episode: f.Episode,
			PosterURL:   enh.TMDBImageURL(values.TMDBImageBase, "w500", f.PosterPath),
			ThumbURL:    "/p/thumb/" + url.PathEscape(f.VideoID),
			PublishedAt: f.PublishedAt, SizeBytes: f.SizeBytes, DurationSeconds: f.DurationSeconds,
		})
	}
	writeJSON(w, http.StatusOK, resp)
}
