package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/nianzhibai/91/backend/internal/drives/quark"
	"github.com/nianzhibai/91/backend/internal/enh"
)

type enhPanSouItemDTO struct {
	Note     string `json:"note"`
	URL      string `json:"url"`
	Password string `json:"password"`
	Datetime string `json:"datetime"`
	Source   string `json:"source"`
}

type enhPanSouSearchResponse struct {
	Items []enhPanSouItemDTO `json:"items"`
	Total int                `json:"total"`
}

type enhPanSouTransferRequest struct {
	URL      string `json:"url"`
	Password string `json:"password"`
	Title    string `json:"title"`
}

type enhPanSouTransferResponse struct {
	OK            bool   `json:"ok"`
	FolderPath    string `json:"folderPath"`
	FolderID      string `json:"folderId"`
	SavedCount    int    `json:"savedCount"`
	ScanScheduled bool   `json:"scanScheduled"`
}

func (s *Server) handleEnhPanSouSearch(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if s.enhDisabled(w, r) {
		return
	}
	values, err := s.currentEnhValues(r)
	if err != nil {
		writeServiceUnavailable(w, r, "read enhancement settings", err)
		return
	}
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	if query == "" {
		writeErr(w, r, http.StatusBadRequest, errors.New("q is required"))
		return
	}
	if strings.TrimSpace(values.PanSouBaseURL) == "" {
		writeErr(w, r, http.StatusBadRequest, errors.New("pansouBaseUrl is not configured"))
		return
	}
	items, total, err := enh.NewPanSouClient(values.PanSouBaseURL, values.PanSouSharecode).Search(r.Context(), query)
	if err != nil {
		writeServiceUnavailable(w, r, "search pansou", err)
		return
	}
	out := make([]enhPanSouItemDTO, 0, len(items))
	for _, it := range items {
		out = append(out, enhPanSouItemDTO{Note: it.Note, URL: it.URL, Password: it.Password, Datetime: it.Datetime, Source: it.Source})
	}
	writeJSON(w, http.StatusOK, enhPanSouSearchResponse{Items: out, Total: total})
}

func (s *Server) handleEnhPanSouTransfer(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if s.enhDisabled(w, r) {
		return
	}
	values, err := s.currentEnhValues(r)
	if err != nil {
		writeServiceUnavailable(w, r, "read enhancement settings", err)
		return
	}
	if s.QuarkShareTransfer == nil {
		writeErr(w, r, http.StatusServiceUnavailable, errors.New("quark transfer is unavailable"))
		return
	}
	var req enhPanSouTransferRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, r, http.StatusBadRequest, err)
		return
	}
	req.URL = strings.TrimSpace(req.URL)
	if req.URL == "" {
		writeErr(w, r, http.StatusBadRequest, errors.New("url is required"))
		return
	}
	drives, err := s.Catalog.ListDrives(r.Context())
	if err != nil {
		writeServiceUnavailable(w, r, "list drives", err)
		return
	}
	driveID := ""
	for _, d := range drives {
		if d != nil && strings.EqualFold(strings.TrimSpace(d.Kind), "quark") {
			driveID = d.ID
			break
		}
	}
	if driveID == "" {
		writeErr(w, r, http.StatusBadRequest, errors.New("请先添加夸克存储源"))
		return
	}
	targetDir := strings.TrimSpace(values.PanSouTargetDir)
	if targetDir == "" {
		targetDir = "影库资源"
	}
	result, scanScheduled, err := s.QuarkShareTransfer(r.Context(), driveID, req.URL, req.Password, targetDir, req.Title)
	if err != nil {
		writeErr(w, r, http.StatusBadGateway, err)
		return
	}
	writeJSON(w, http.StatusOK, enhPanSouTransferResponse{
		OK: true, FolderPath: result.FolderPath, FolderID: result.FolderID,
		SavedCount: len(result.SavedFIDs), ScanScheduled: scanScheduled,
	})
}

var _ = quark.ShareTransferResult{}
