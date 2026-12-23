package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/nianzhibai/91/backend/internal/enh"
)

type enhStatusDTO struct {
	Enabled           bool `json:"enabled"`
	AutoScrapeOnScan  bool `json:"autoScrapeOnScan"`
	WorkerConcurrency int  `json:"workerConcurrency"`
}

type enhSettingsDTO struct {
	TMDBAPIKey       string  `json:"tmdbApiKey"`
	TMDBAPIKeySet    bool    `json:"tmdbApiKeySet"`
	TMDBLanguage     string  `json:"tmdbLanguage"`
	TMDBAPIBase      string  `json:"tmdbApiBase"`
	TMDBImageBase    string  `json:"tmdbImageBase"`
	TMDBQPSLimit     int     `json:"tmdbQpsLimit"`
	ScrapeMinScore   float64 `json:"scrapeMinScore"`
	LogVarBaseURL    string  `json:"logvarBaseUrl"`
	LogVarToken      string  `json:"logvarToken"`
	LogVarTokenSet   bool    `json:"logvarTokenSet"`
	LogVarTimeout    int     `json:"logvarTimeout"`
	DanmakuMaxItems  int     `json:"danmakuMaxItems"`
	DanmakuCacheTTL  int     `json:"danmakuCacheTtl"`
	DanmakuDefaultOn bool    `json:"danmakuDefaultOn"`
	DanmakuOpacity   int     `json:"danmakuOpacity"`
	PanSouBaseURL    string  `json:"pansouBaseUrl"`
	PanSouSharecode  string  `json:"pansouSharecode"`
	PanSouTargetDir  string  `json:"pansouTargetDir"`
}

func enhSettingsResponse(v enh.Values) enhSettingsDTO {
	resp := enhSettingsDTO{
		TMDBLanguage:     v.TMDBLanguage,
		TMDBAPIBase:      v.TMDBAPIBase,
		TMDBImageBase:    v.TMDBImageBase,
		TMDBQPSLimit:     v.TMDBQPSLimit,
		ScrapeMinScore:   v.ScrapeMinScore,
		LogVarBaseURL:    v.LogVarBaseURL,
		LogVarTimeout:    v.LogVarTimeout,
		DanmakuMaxItems:  v.DanmakuMaxItems,
		DanmakuCacheTTL:  v.DanmakuCacheTTL,
		DanmakuDefaultOn: v.DanmakuDefaultOn,
		DanmakuOpacity:   v.DanmakuOpacity,
		PanSouBaseURL:    v.PanSouBaseURL,
		PanSouSharecode:  v.PanSouSharecode,
		PanSouTargetDir:  v.PanSouTargetDir,
	}
	if strings.TrimSpace(v.TMDBAPIKey) != "" {
		resp.TMDBAPIKey = enh.SecretMask
		resp.TMDBAPIKeySet = true
	}
	if strings.TrimSpace(v.LogVarToken) != "" {
		resp.LogVarToken = enh.SecretMask
		resp.LogVarTokenSet = true
	}
	return resp
}

func (s *Server) currentEnhValues(r *http.Request) (enh.Values, error) {
	if s == nil || s.Catalog == nil {
		return enh.Values{}, errors.New("enhancement settings are unavailable")
	}
	raw, err := s.Catalog.EnhConfigAll(r.Context())
	if err != nil {
		return enh.Values{}, err
	}
	return enh.Parse(raw), nil
}

func (s *Server) handleEnhStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	status := enhStatusDTO{WorkerConcurrency: 1}
	if s.EnhanceEnabled != nil {
		status.Enabled = s.EnhanceEnabled()
	}
	if s.EnhanceAutoScrapeOnScan != nil {
		status.AutoScrapeOnScan = s.EnhanceAutoScrapeOnScan()
	}
	if s.EnhanceWorkerConcurrency != nil {
		if n := s.EnhanceWorkerConcurrency(); n > 0 {
			status.WorkerConcurrency = n
		}
	}
	writeJSON(w, http.StatusOK, status)
}

func (s *Server) handleEnhGetSettings(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	values, err := s.currentEnhValues(r)
	if err != nil {
		writeServiceUnavailable(w, r, "read enhancement settings", err)
		return
	}
	writeJSON(w, http.StatusOK, enhSettingsResponse(values))
}

func decodeEnhStringField(raw map[string]json.RawMessage, key string, target *string, updates map[string]string, cfgKey string) error {
	value, ok := raw[key]
	if !ok {
		return nil
	}
	var text string
	if err := json.Unmarshal(value, &text); err != nil {
		return err
	}
	text = strings.TrimSpace(text)
	if text == enh.SecretMask {
		return nil
	}
	*target = text
	updates[cfgKey] = text
	return nil
}

func decodeEnhIntField(raw map[string]json.RawMessage, key string, target *int, updates map[string]string, cfgKey string) error {
	value, ok := raw[key]
	if !ok {
		return nil
	}
	var n int
	if err := json.Unmarshal(value, &n); err != nil {
		return err
	}
	*target = n
	updates[cfgKey] = jsonNumber(n)
	return nil
}

func decodeEnhBoolField(raw map[string]json.RawMessage, key string, target *bool, updates map[string]string, cfgKey string) error {
	value, ok := raw[key]
	if !ok {
		return nil
	}
	var b bool
	if err := json.Unmarshal(value, &b); err != nil {
		return err
	}
	*target = b
	if b {
		updates[cfgKey] = "true"
	} else {
		updates[cfgKey] = "false"
	}
	return nil
}

func jsonNumber(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}

func (s *Server) handleEnhPutSettings(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if s == nil || s.Catalog == nil {
		writeErr(w, r, http.StatusServiceUnavailable, errors.New("enhancement settings are unavailable"))
		return
	}
	var raw map[string]json.RawMessage
	if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
		writeErr(w, r, http.StatusBadRequest, err)
		return
	}
	values, err := s.currentEnhValues(r)
	if err != nil {
		writeServiceUnavailable(w, r, "read enhancement settings", err)
		return
	}
	updates := map[string]string{}

	if err := decodeEnhStringField(raw, "tmdbApiKey", &values.TMDBAPIKey, updates, enh.KeyTMDBAPIKey); err != nil {
		writeErr(w, r, http.StatusBadRequest, err)
		return
	}
	if err := decodeEnhStringField(raw, "tmdbLanguage", &values.TMDBLanguage, updates, enh.KeyTMDBLanguage); err != nil {
		writeErr(w, r, http.StatusBadRequest, err)
		return
	}
	if err := decodeEnhStringField(raw, "tmdbApiBase", &values.TMDBAPIBase, updates, enh.KeyTMDBAPIBase); err != nil {
		writeErr(w, r, http.StatusBadRequest, err)
		return
	}
	if err := decodeEnhStringField(raw, "tmdbImageBase", &values.TMDBImageBase, updates, enh.KeyTMDBImageBase); err != nil {
		writeErr(w, r, http.StatusBadRequest, err)
		return
	}
	if err := decodeEnhIntField(raw, "tmdbQpsLimit", &values.TMDBQPSLimit, updates, enh.KeyTMDBQPSLimit); err != nil {
		writeErr(w, r, http.StatusBadRequest, err)
		return
	}
	if value, ok := raw["scrapeMinScore"]; ok {
		var score float64
		if err := json.Unmarshal(value, &score); err != nil {
			writeErr(w, r, http.StatusBadRequest, err)
			return
		}
		values.ScrapeMinScore = score
		updates[enh.KeyScrapeMinScore] = strings.TrimSpace(string(value))
	}
	if err := decodeEnhStringField(raw, "logvarBaseUrl", &values.LogVarBaseURL, updates, enh.KeyLogVarBaseURL); err != nil {
		writeErr(w, r, http.StatusBadRequest, err)
		return
	}
	if err := decodeEnhStringField(raw, "logvarToken", &values.LogVarToken, updates, enh.KeyLogVarToken); err != nil {
		writeErr(w, r, http.StatusBadRequest, err)
		return
	}
	if err := decodeEnhIntField(raw, "logvarTimeout", &values.LogVarTimeout, updates, enh.KeyLogVarTimeout); err != nil {
		writeErr(w, r, http.StatusBadRequest, err)
		return
	}
	if err := decodeEnhIntField(raw, "danmakuMaxItems", &values.DanmakuMaxItems, updates, enh.KeyDanmakuMaxItems); err != nil {
		writeErr(w, r, http.StatusBadRequest, err)
		return
	}
	if err := decodeEnhIntField(raw, "danmakuCacheTtl", &values.DanmakuCacheTTL, updates, enh.KeyDanmakuCacheTTL); err != nil {
		writeErr(w, r, http.StatusBadRequest, err)
		return
	}
	if err := decodeEnhBoolField(raw, "danmakuDefaultOn", &values.DanmakuDefaultOn, updates, enh.KeyDanmakuDefaultOn); err != nil {
		writeErr(w, r, http.StatusBadRequest, err)
		return
	}
	if err := decodeEnhIntField(raw, "danmakuOpacity", &values.DanmakuOpacity, updates, enh.KeyDanmakuOpacity); err != nil {
		writeErr(w, r, http.StatusBadRequest, err)
		return
	}
	if err := decodeEnhStringField(raw, "pansouBaseUrl", &values.PanSouBaseURL, updates, enh.KeyPanSouBaseURL); err != nil {
		writeErr(w, r, http.StatusBadRequest, err)
		return
	}
	if err := decodeEnhStringField(raw, "pansouSharecode", &values.PanSouSharecode, updates, enh.KeyPanSouSharecode); err != nil {
		writeErr(w, r, http.StatusBadRequest, err)
		return
	}
	if err := decodeEnhStringField(raw, "pansouTargetDir", &values.PanSouTargetDir, updates, enh.KeyPanSouTargetDir); err != nil {
		writeErr(w, r, http.StatusBadRequest, err)
		return
	}

	if err := values.Validate(); err != nil {
		writeErr(w, r, http.StatusBadRequest, err)
		return
	}
	if err := s.Catalog.EnhConfigSetMany(r.Context(), updates); err != nil {
		writeServiceUnavailable(w, r, "save enhancement settings", err)
		return
	}
	writeJSON(w, http.StatusOK, enhSettingsResponse(values))
}