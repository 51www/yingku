package enh

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

// DanmakuItem is the normalized wire shape sent to the player.
type DanmakuItem struct {
	Time  float64 `json:"time"`
	Mode  int     `json:"mode"`
	Color string  `json:"color"`
	Text  string  `json:"text"`
}

// EpisodeCandidate is one LogVar search result for binding.
type EpisodeCandidate struct {
	EpisodeID    string `json:"episodeId"`
	AnimeID      string `json:"animeId"`
	AnimeTitle   string `json:"animeTitle"`
	EpisodeTitle string `json:"episodeTitle"`
	Provider     string `json:"provider"`
	DanmakuCount int    `json:"danmakuCount"`
}

// LogVarClient proxies the self-hosted LogVar service. The token is only sent
// server-side.
type LogVarClient struct {
	baseURL    string
	token      string
	httpClient *http.Client
}

func NewLogVarClient(baseURL, token string, timeoutSeconds int) *LogVarClient {
	if timeoutSeconds <= 0 {
		timeoutSeconds = 8
	}
	return &LogVarClient{
		baseURL:    strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		token:      strings.TrimSpace(token),
		httpClient: &http.Client{Timeout: time.Duration(timeoutSeconds) * time.Second},
	}
}

func (c *LogVarClient) get(ctx context.Context, path string, params url.Values) ([]byte, error) {
	if c == nil || c.baseURL == "" {
		return nil, fmt.Errorf("logvar: base url is not configured")
	}
	endpoint := c.baseURL + path
	if len(params) > 0 {
		endpoint += "?" + params.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("logvar: build request: %w", err)
	}
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	req.Header.Set("Accept", "application/json")
	res, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("logvar: request %s: %w", path, err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 16<<20))
	if err != nil {
		return nil, fmt.Errorf("logvar: read response: %w", err)
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		snippet := strings.TrimSpace(string(body))
		if len(snippet) > 160 {
			snippet = snippet[:160]
		}
		return nil, fmt.Errorf("logvar: %s status %d: %s", path, res.StatusCode, snippet)
	}
	return body, nil
}

func decodeJSONAny(data []byte) (any, error) {
	var root any
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	if err := dec.Decode(&root); err != nil {
		return nil, err
	}
	return root, nil
}

func findMapList(root any) []map[string]any {
	if arr, ok := root.([]any); ok {
		out := make([]map[string]any, 0, len(arr))
		for _, item := range arr {
			if m, ok := item.(map[string]any); ok {
				out = append(out, m)
			}
		}
		return out
	}
	m, ok := root.(map[string]any)
	if !ok {
		return nil
	}
	for _, key := range []string{"episodes", "data", "results", "animes", "list", "items", "comments", "danmaku"} {
		if value, exists := m[key]; exists {
			if found := findMapList(value); len(found) > 0 {
				return found
			}
		}
	}
	return nil
}

func anyString(m map[string]any, keys ...string) string {
	for _, key := range keys {
		if v, ok := m[key]; ok && v != nil {
			switch t := v.(type) {
			case string:
				if strings.TrimSpace(t) != "" {
					return strings.TrimSpace(t)
				}
			case json.Number:
				return t.String()
			case float64:
				return strconv.FormatFloat(t, 'f', -1, 64)
			}
		}
	}
	return ""
}

func anyInt(m map[string]any, keys ...string) int {
	raw := anyString(m, keys...)
	if raw == "" {
		return 0
	}
	if n, err := strconv.Atoi(raw); err == nil {
		return n
	}
	if f, err := strconv.ParseFloat(raw, 64); err == nil {
		return int(f)
	}
	return 0
}

// SearchEpisodes calls LogVar /search and extracts candidate episodes
// defensively across common response envelopes.
func (c *LogVarClient) SearchEpisodes(ctx context.Context, query string) ([]EpisodeCandidate, error) {
	params := url.Values{}
	params.Set("anime", query)
	data, err := c.get(ctx, "/search", params)
	if err != nil {
		return nil, err
	}
	root, err := decodeJSONAny(data)
	if err != nil {
		return nil, fmt.Errorf("logvar: decode search: %w", err)
	}
	list := findMapList(root)
	out := make([]EpisodeCandidate, 0, len(list))
	for _, m := range list {
		candidate := EpisodeCandidate{
			EpisodeID:    anyString(m, "episodeId", "episode_id", "id"),
			AnimeID:      anyString(m, "animeId", "anime_id"),
			AnimeTitle:   anyString(m, "animeTitle", "animeName", "anime", "title"),
			EpisodeTitle: anyString(m, "episodeTitle", "episodeName", "name"),
			Provider:     anyString(m, "source", "provider", "from"),
			DanmakuCount: anyInt(m, "danmakuCount", "danmaku_count", "commentCount", "count"),
		}
		if candidate.EpisodeID == "" {
			continue
		}
		if candidate.EpisodeTitle == "" {
			candidate.EpisodeTitle = candidate.AnimeTitle
		}
		out = append(out, candidate)
	}
	return out, nil
}

func normalizeColor(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "#FFFFFF"
	}
	if strings.HasPrefix(raw, "#") {
		if len(raw) == 7 {
			return strings.ToUpper(raw)
		}
		return "#FFFFFF"
	}
	if n, err := strconv.ParseInt(raw, 10, 64); err == nil {
		return fmt.Sprintf("#%06X", n&0xFFFFFF)
	}
	return "#FFFFFF"
}

func normalizeTime(raw float64) float64 {
	if raw < 0 {
		return 0
	}
	if raw > 36000 {
		raw = raw / 1000
	}
	return math.Round(raw*100) / 100
}

func mapToDanmakuItem(m map[string]any) (DanmakuItem, bool) {
	text := anyString(m, "text", "content", "m")
	if text == "" || len([]rune(text)) > 500 {
		return DanmakuItem{}, false
	}
	timeRaw := anyString(m, "time")
	modeRaw := anyString(m, "mode")
	colorRaw := anyString(m, "color")
	if p := anyString(m, "p"); p != "" {
		parts := strings.Split(p, ",")
		if len(parts) >= 3 {
			if timeRaw == "" {
				timeRaw = parts[0]
			}
			if modeRaw == "" {
				modeRaw = parts[1]
			}
			if colorRaw == "" {
				colorRaw = parts[2]
			}
		}
	}
	seconds, err := strconv.ParseFloat(strings.TrimSpace(timeRaw), 64)
	if err != nil {
		return DanmakuItem{}, false
	}
	mode := 1
	if n, err := strconv.Atoi(strings.TrimSpace(modeRaw)); err == nil && (n == 1 || n == 4 || n == 5) {
		mode = n
	}
	return DanmakuItem{Time: normalizeTime(seconds), Mode: mode, Color: normalizeColor(colorRaw), Text: text}, true
}

// NormalizeDanmaku converts raw items to the unified shape: sorted by time,
// time in seconds (2 decimals), mode 1/4/5, #RRGGBB color, non-empty text and an
// optional uniform sample cap.
func NormalizeDanmaku(items []DanmakuItem, maxItems int) []DanmakuItem {
	out := make([]DanmakuItem, 0, len(items))
	for _, item := range items {
		text := strings.TrimSpace(item.Text)
		if text == "" || len([]rune(text)) > 500 || item.Time < 0 {
			continue
		}
		mode := item.Mode
		if mode != 1 && mode != 4 && mode != 5 {
			mode = 1
		}
		out = append(out, DanmakuItem{Time: normalizeTime(item.Time), Mode: mode, Color: normalizeColor(item.Color), Text: text})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Time < out[j].Time })
	if maxItems > 0 && len(out) > maxItems {
		sampled := make([]DanmakuItem, 0, maxItems)
		last := -1
		for i := 0; i < maxItems; i++ {
			idx := int(math.Round(float64(i) * float64(len(out)-1) / float64(maxItems-1)))
			if idx == last && idx+1 < len(out) {
				idx++
			}
			last = idx
			sampled = append(sampled, out[idx])
		}
		out = sampled
	}
	return out
}

// FetchDanmaku calls LogVar /danmaku?id=episodeId and normalizes the result.
func (c *LogVarClient) FetchDanmaku(ctx context.Context, episodeID string) ([]DanmakuItem, error) {
	params := url.Values{}
	params.Set("id", episodeID)
	data, err := c.get(ctx, "/danmaku", params)
	if err != nil {
		return nil, err
	}
	root, err := decodeJSONAny(data)
	if err != nil {
		return nil, fmt.Errorf("logvar: decode danmaku: %w", err)
	}
	list := findMapList(root)
	items := make([]DanmakuItem, 0, len(list))
	for _, m := range list {
		if item, ok := mapToDanmakuItem(m); ok {
			items = append(items, item)
		}
	}
	return NormalizeDanmaku(items, 0), nil
}
