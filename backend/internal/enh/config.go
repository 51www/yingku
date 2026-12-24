package enh

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// Config keys stored in the enh_config table. Secrets are write-only through
// the API and never returned in plaintext.
const (
	KeyTMDBAPIKey       = "tmdb_api_key"
	KeyTMDBLanguage     = "tmdb_language"
	KeyTMDBAPIBase      = "tmdb_api_base"
	KeyTMDBImageBase    = "tmdb_image_base"
	KeyTMDBQPSLimit     = "tmdb_qps_limit"
	KeyScrapeMinScore   = "scrape_min_score"
	KeyLogVarBaseURL    = "logvar_base_url"
	KeyLogVarToken      = "logvar_token"
	KeyLogVarTimeout    = "logvar_timeout"
	KeyDanmakuMaxItems  = "danmaku_max_items"
	KeyDanmakuCacheTTL  = "danmaku_cache_ttl"
	KeyDanmakuDefaultOn = "danmaku_default_on"
	KeyDanmakuOpacity   = "danmaku_opacity"
	KeyPanSouBaseURL    = "pansou_base_url"
	KeyPanSouSharecode  = "pansou_sharecode"
	KeyPanSouTargetDir  = "pansou_target_dir"
)

// SecretMask is returned instead of configured secrets. A PUT carrying the
// mask leaves the stored secret unchanged.
const SecretMask = "••••••••"

// Values is the typed view of the runtime-tunable enhancement settings.
type Values struct {
	TMDBAPIKey       string
	TMDBLanguage     string
	TMDBAPIBase      string
	TMDBImageBase    string
	TMDBQPSLimit     int
	ScrapeMinScore   float64
	LogVarBaseURL    string
	LogVarToken      string
	LogVarTimeout    int
	DanmakuMaxItems  int
	DanmakuCacheTTL  int
	DanmakuDefaultOn bool
	DanmakuOpacity   int
	PanSouBaseURL    string
	PanSouSharecode  string
	PanSouTargetDir  string
}

// Defaults returns the built-in defaults used when a key is absent.
func Defaults() Values {
	return Values{
		TMDBLanguage:     "zh-CN",
		TMDBAPIBase:      "https://api.themoviedb.org",
		TMDBImageBase:    "https://image.tmdb.org/t/p",
		TMDBQPSLimit:     3,
		ScrapeMinScore:   0.60,
		LogVarTimeout:    8,
		DanmakuMaxItems:  20000,
		DanmakuCacheTTL:  7 * 24 * 60 * 60,
		DanmakuDefaultOn: true,
		DanmakuOpacity:   80,
		PanSouTargetDir:  "影库资源",
	}
}

func parseInt(raw string, fallback int) int {
	if strings.TrimSpace(raw) == "" {
		return fallback
	}
	n, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return fallback
	}
	return n
}

func parseFloat(raw string, fallback float64) float64 {
	if strings.TrimSpace(raw) == "" {
		return fallback
	}
	n, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	if err != nil {
		return fallback
	}
	return n
}

func parseBool(raw string, fallback bool) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "true", "1", "yes", "on":
		return true
	case "false", "0", "no", "off":
		return false
	default:
		return fallback
	}
}

// Parse merges stored values over the defaults.
func Parse(raw map[string]string) Values {
	v := Defaults()
	if raw == nil {
		return v
	}
	if s, ok := raw[KeyPanSouBaseURL]; ok {
		v.PanSouBaseURL = s
	}
	if s, ok := raw[KeyPanSouSharecode]; ok {
		v.PanSouSharecode = s
	}
	if s, ok := raw[KeyPanSouTargetDir]; ok && strings.TrimSpace(s) != "" {
		v.PanSouTargetDir = s
	}
	if s, ok := raw[KeyTMDBAPIKey]; ok {
		v.TMDBAPIKey = s
	}
	if s, ok := raw[KeyTMDBLanguage]; ok {
		v.TMDBLanguage = s
	}
	if s, ok := raw[KeyTMDBAPIBase]; ok && strings.TrimSpace(s) != "" {
		v.TMDBAPIBase = s
	}
	if s, ok := raw[KeyTMDBImageBase]; ok {
		v.TMDBImageBase = s
	}
	v.TMDBQPSLimit = parseInt(raw[KeyTMDBQPSLimit], v.TMDBQPSLimit)
	v.ScrapeMinScore = parseFloat(raw[KeyScrapeMinScore], v.ScrapeMinScore)
	if s, ok := raw[KeyLogVarBaseURL]; ok {
		v.LogVarBaseURL = s
	}
	if s, ok := raw[KeyLogVarToken]; ok {
		v.LogVarToken = s
	}
	v.LogVarTimeout = parseInt(raw[KeyLogVarTimeout], v.LogVarTimeout)
	v.DanmakuMaxItems = parseInt(raw[KeyDanmakuMaxItems], v.DanmakuMaxItems)
	v.DanmakuCacheTTL = parseInt(raw[KeyDanmakuCacheTTL], v.DanmakuCacheTTL)
	v.DanmakuDefaultOn = parseBool(raw[KeyDanmakuDefaultOn], v.DanmakuDefaultOn)
	v.DanmakuOpacity = parseInt(raw[KeyDanmakuOpacity], v.DanmakuOpacity)
	return v
}

func validHTTPURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	return (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

// Validate checks types and ranges for values accepted through the settings API.
func (v Values) Validate() error {
	v.TMDBLanguage = strings.TrimSpace(v.TMDBLanguage)
	v.TMDBAPIBase = strings.TrimSpace(v.TMDBAPIBase)
	v.TMDBImageBase = strings.TrimSpace(v.TMDBImageBase)
	v.LogVarBaseURL = strings.TrimSpace(v.LogVarBaseURL)
	if v.TMDBLanguage == "" {
		return fmt.Errorf("tmdbLanguage is required")
	}
	if v.TMDBAPIBase != "" && !validHTTPURL(v.TMDBAPIBase) {
		return fmt.Errorf("tmdbApiBase must be an http(s) URL")
	}
	if v.TMDBImageBase != "" && !validHTTPURL(v.TMDBImageBase) {
		return fmt.Errorf("tmdbImageBase must be an http(s) URL")
	}
	if v.TMDBQPSLimit < 1 || v.TMDBQPSLimit > 20 {
		return fmt.Errorf("tmdbQpsLimit must be between 1 and 20")
	}
	if v.ScrapeMinScore < 0 || v.ScrapeMinScore > 1 {
		return fmt.Errorf("scrapeMinScore must be between 0 and 1")
	}
	if v.LogVarBaseURL != "" && !validHTTPURL(v.LogVarBaseURL) {
		return fmt.Errorf("logvarBaseUrl must be an http(s) URL")
	}
	if v.LogVarTimeout < 1 || v.LogVarTimeout > 120 {
		return fmt.Errorf("logvarTimeout must be between 1 and 120 seconds")
	}
	if v.DanmakuMaxItems < 100 || v.DanmakuMaxItems > 200000 {
		return fmt.Errorf("danmakuMaxItems must be between 100 and 200000")
	}
	if v.DanmakuCacheTTL < 60 || v.DanmakuCacheTTL > 365*24*60*60 {
		return fmt.Errorf("danmakuCacheTtl must be between 60 seconds and 365 days")
	}
	if v.DanmakuOpacity < 20 || v.DanmakuOpacity > 100 {
		return fmt.Errorf("danmakuOpacity must be between 20 and 100")
	}
	if s := strings.TrimSpace(v.PanSouBaseURL); s != "" && !validHTTPURL(s) {
		return fmt.Errorf("pansouBaseUrl must be an http(s) URL")
	}
	if s := strings.TrimSpace(v.PanSouTargetDir); s != "" && strings.ContainsAny(s, "\\:*?\"<>|") {
		return fmt.Errorf("pansouTargetDir contains invalid characters")
	}
	return nil
}
