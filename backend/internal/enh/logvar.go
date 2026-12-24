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
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

type DanmakuItem struct {
	Time  float64 `json:"time"`
	Mode  int     `json:"mode"`
	Color string  `json:"color"`
	Text  string  `json:"text"`
}

type EpisodeCandidate struct {
	EpisodeID    string `json:"episodeId"`
	AnimeID      string `json:"animeId"`
	AnimeTitle   string `json:"animeTitle"`
	EpisodeTitle string `json:"episodeTitle"`
	Provider     string `json:"provider"`
	DanmakuCount int    `json:"danmakuCount"`
}

type AnimeCandidate struct {
	AnimeID      string
	AnimeTitle   string
	EpisodeCount int
}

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
		baseURL:    strings.TrimSpace(baseURL),
		token:      strings.TrimSpace(token),
		httpClient: &http.Client{Timeout: time.Duration(timeoutSeconds) * time.Second},
	}
}

func buildLogVarURL(base, path string, params url.Values) (string, error) {
	u, err := url.Parse(base)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return "", fmt.Errorf("logvar: base url is invalid")
	}
	p, q, _ := strings.Cut(path, "?")
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	u.Path = strings.TrimRight(u.Path, "/") + p
	if q != "" {
		if extra, err := url.ParseQuery(q); err == nil {
			for k, values := range extra {
				for _, v := range values {
					u.Query().Add(k, v)
				}
			}
		}
	}
	// url.Query returns a copy; merge explicitly.
	merged := u.Query()
	if q != "" {
		if extra, err := url.ParseQuery(q); err == nil {
			for k, values := range extra {
				for _, v := range values {
					merged.Add(k, v)
				}
			}
		}
	}
	for k, values := range params {
		for _, v := range values {
			merged.Set(k, v)
		}
	}
	u.RawQuery = merged.Encode()
	return u.String(), nil
}

func (c *LogVarClient) get(ctx context.Context, path string, params url.Values) ([]byte, error) {
	if c == nil || strings.TrimSpace(c.baseURL) == "" {
		return nil, fmt.Errorf("logvar: base url is not configured")
	}
	endpoint, err := buildLogVarURL(c.baseURL, path, params)
	if err != nil {
		return nil, err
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

func extractMapList(root any) []map[string]any {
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
	for _, key := range []string{"animes", "data", "results", "list", "items", "episodes", "comments"} {
		if value, exists := m[key]; exists {
			if found := extractMapList(value); len(found) > 0 {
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

var (
	reCleanBracket = regexp.MustCompile("【[^】]*】|\\[[^\\]]*\\]")
	reCleanYear    = regexp.MustCompile("\\(\\d{4}\\)")
	reCleanNoise   = regexp.MustCompile("(?i)(在线观看|免费观看|高清版?|超清|蓝光|完整版|未删减版?|国语版?|粤语版?|中字版?|更新至第?\\s*[\\d一二三四五六七八九十百零〇两]+\\s*[集话]|共\\s*[\\d一二三四五六七八九十百零〇两]+\\s*[集话]|全\\s*[\\d一二三四五六七八九十百零〇两]+\\s*[集话])")
	reCleanFrom    = regexp.MustCompile("(?i)\\s*from\\s+\\w+\\s*$")
)

func CleanAnimeTitle(title string) string {
	s := strings.TrimSpace(title)
	s = reCleanBracket.ReplaceAllString(s, "")
	s = reCleanYear.ReplaceAllString(s, "")
	s = reCleanFrom.ReplaceAllString(s, "")
	s = reCleanNoise.ReplaceAllString(s, " ")
	s = strings.Join(strings.Fields(s), " ")
	return strings.TrimSpace(s)
}

func SearchAnimeCandidates(keyword string) []string {
	out := []string{}
	add := func(v string) {
		s := strings.Join(strings.Fields(CleanAnimeTitle(v)), " ")
		if s == "" || len([]rune(s)) > 60 {
			return
		}
		for _, existing := range out {
			if existing == s {
				return
			}
		}
		out = append(out, s)
	}
	raw := strings.TrimSpace(keyword)
	if raw == "" {
		return out
	}
	add(raw)
	parsed := ParseFileName(raw)
	if parsed.Query != "" {
		add(parsed.Query)
	}
	parts := regexp.MustCompile("[-–—|｜/\\\\·]+").Split(raw, -1)
	sort.SliceStable(parts, func(i, j int) bool { return len([]rune(parts[i])) > len([]rune(parts[j])) })
	for _, part := range parts {
		add(part)
	}
	add(raw)
	if len(out) > 6 {
		out = out[:6]
	}
	return out
}

func (c *LogVarClient) SearchAnime(ctx context.Context, keyword string) ([]AnimeCandidate, error) {
	for _, kw := range SearchAnimeCandidates(keyword) {
		params := url.Values{}
		params.Set("keyword", kw)
		data, err := c.get(ctx, "/api/v2/search/anime", params)
		if err != nil {
			return nil, err
		}
		root, err := decodeJSONAny(data)
		if err != nil {
			return nil, fmt.Errorf("logvar: decode anime search: %w", err)
		}
		list := extractMapList(root)
		out := make([]AnimeCandidate, 0, len(list))
		for _, m := range list {
			a := AnimeCandidate{
				AnimeID:      anyString(m, "animeId", "anime_id", "id"),
				AnimeTitle:   anyString(m, "animeTitle", "animeName", "title", "name"),
				EpisodeCount: anyInt(m, "episodeCount", "episode_count"),
			}
			if a.AnimeTitle != "" {
				out = append(out, a)
			}
		}
		if len(out) > 0 {
			return out, nil
		}
	}
	return []AnimeCandidate{}, nil
}

func parseEpisodesFromAnimeMaps(list []map[string]any) []EpisodeCandidate {
	out := []EpisodeCandidate{}
	for _, anime := range list {
		animeTitle := anyString(anime, "animeTitle", "title", "name")
		animeID := anyString(anime, "animeId", "id")
		var episodeList []map[string]any
		if raw, ok := anime["episodes"]; ok {
			if arr, ok := raw.([]any); ok {
				for _, item := range arr {
					if m, ok := item.(map[string]any); ok {
						episodeList = append(episodeList, m)
					}
				}
			}
		}
		if len(episodeList) == 0 {
			episodeList = []map[string]any{anime}
		}
		for _, m := range episodeList {
			candidate := EpisodeCandidate{
				EpisodeID:    anyString(m, "episodeId", "episode_id", "id"),
				AnimeID:      animeID,
				AnimeTitle:   animeTitle,
				EpisodeTitle: anyString(m, "episodeTitle", "episodeTitle", "title", "name"),
				Provider:     anyString(m, "source", "provider", "from"),
				DanmakuCount: anyInt(m, "danmakuCount", "commentCount", "count"),
			}
			if candidate.EpisodeID == "" {
				continue
			}
			if candidate.EpisodeTitle == "" {
				candidate.EpisodeTitle = candidate.AnimeTitle
			}
			if candidate.Provider == "" {
				candidate.Provider = "logvar"
			}
			out = append(out, candidate)
		}
	}
	return out
}

// SearchEpisodes calls the dandanplay-compatible LogVar episodes endpoint and
// flattens nested episodes so they can be shown in the manual bind panel. If
// the episode endpoint has no result for the name, it falls back to searching
// anime by name and listing their episodes.
func (c *LogVarClient) SearchEpisodes(ctx context.Context, query string) ([]EpisodeCandidate, error) {
	keyword := CleanAnimeTitle(query)
	if keyword == "" {
		keyword = strings.TrimSpace(query)
	}
	if keyword == "" {
		return []EpisodeCandidate{}, nil
	}
	params := url.Values{}
	params.Set("anime", keyword)
	data, err := c.get(ctx, "/api/v2/search/episodes", params)
	if err != nil {
		return nil, err
	}
	root, err := decodeJSONAny(data)
	if err != nil {
		return nil, fmt.Errorf("logvar: decode episodes: %w", err)
	}
	candidates := parseEpisodesFromAnimeMaps(extractMapList(root))
	if len(candidates) > 0 {
		return candidates, nil
	}
	animes, err := c.SearchAnime(ctx, keyword)
	if err != nil {
		return []EpisodeCandidate{}, nil
	}
	out := make([]EpisodeCandidate, 0, 20)
	seen := map[string]bool{}
	for i, anime := range animes {
		if i >= 3 || len(out) >= 80 {
			break
		}
		episodes, err := c.episodesForAnime(ctx, anime)
		if err != nil {
			continue
		}
		for _, ep := range episodes {
			if ep.EpisodeID == "" || seen[ep.EpisodeID] {
				continue
			}
			seen[ep.EpisodeID] = true
			if strings.TrimSpace(ep.AnimeTitle) == "" {
				ep.AnimeTitle = anime.AnimeTitle
			}
			if strings.TrimSpace(ep.AnimeID) == "" {
				ep.AnimeID = anime.AnimeID
			}
			out = append(out, ep)
		}
	}
	return out, nil
}

var reEpisodeNumber = regexp.MustCompile("第\\s*0*(\\d+)\\s*[集话話]")
var reEpisodeTail = regexp.MustCompile("(?i)(?:^|[\\s._-])(?:ep?|e)0*(\\d{1,4})(?:[\\s._-]|$)|(?:^|[\\s._-])0*(\\d{1,4})\\s*$")

func ExtractEpisodeNumber(value string) int {
	if m := reEpisodeNumber.FindStringSubmatch(value); len(m) > 1 {
		if n, err := strconv.Atoi(m[1]); err == nil {
			return n
		}
	}
	if m := reEpisodeTail.FindStringSubmatch(value); len(m) > 0 {
		for _, group := range m[1:] {
			if group == "" {
				continue
			}
			if n, err := strconv.Atoi(group); err == nil {
				return n
			}
		}
	}
	return 0
}

var reAnimeSeasonCN = regexp.MustCompile("第\\s*([0-9一二三四五六七八九十两]+)\\s*季")
var reAnimeSeasonEN = regexp.MustCompile("(?i)(?:season\\s*(\\d{1,2})|\\bs(\\d{1,2})\\b)")

func animeSeasonIn(title string) int {
	if m := reAnimeSeasonCN.FindStringSubmatch(title); m != nil {
		return parseSeasonNumber(m[1])
	}
	if m := reAnimeSeasonEN.FindStringSubmatch(title); m != nil {
		raw := m[1]
		if raw == "" {
			raw = m[2]
		}
		if n, err := strconv.Atoi(raw); err == nil {
			return n
		}
	}
	return 0
}

func scoreAnimeCandidate(a AnimeCandidate, key string, wanted, season int) int {
	name := CleanAnimeTitle(a.AnimeTitle)
	score := 0
	if name == key {
		score += 100
	} else if strings.Contains(name, key) || strings.Contains(key, name) {
		score += 40
	}
	if regexp.MustCompile("解说|预告|花絮|片段|混剪|剪辑").MatchString(name) {
		score -= 80
	}
	if wanted > 0 && a.EpisodeCount > 0 {
		if wanted <= a.EpisodeCount {
			score += 20
		} else {
			score -= 30
		}
	}
	if season > 0 {
		if got := animeSeasonIn(a.AnimeTitle); got > 0 {
			if got == season {
				score += 30
			} else {
				score -= 30
			}
		}
	}
	return score
}

// ResolvedDanmaku is the result of automatic title episode resolution.
type ResolvedDanmaku struct {
	AnimeID         string
	AnimeTitle      string
	EpisodeID       string
	EpisodeTitle    string
	Items           []DanmakuItem
	WantedEpisode   int
	EpisodeFromHint bool
}

// ResolveByTitle searches LogVar by cleaned title and episode number, then
// loads and normalizes comments for the matched episode.
func (c *LogVarClient) ResolveByTitle(ctx context.Context, title string, season int, episode int) (*ResolvedDanmaku, error) {
	base := CleanAnimeTitle(title)
	if base == "" {
		return nil, fmt.Errorf("logvar: empty title")
	}
	keywords := make([]string, 0, 2)
	if season > 0 && !strings.Contains(base, "季") {
		keywords = append(keywords, base+" 第"+ChineseNumeral(season)+"季")
	}
	keywords = append(keywords, base)
	var animes []AnimeCandidate
	seen := map[string]bool{}
	var lastErr error
	for _, keyword := range keywords {
		list, err := c.SearchAnime(ctx, keyword)
		if err != nil {
			lastErr = err
			continue
		}
		for _, a := range list {
			key := a.AnimeID
			if strings.TrimSpace(key) == "" {
				key = strings.ToLower(strings.TrimSpace(a.AnimeTitle))
			}
			if key == "" || seen[key] {
				continue
			}
			seen[key] = true
			animes = append(animes, a)
		}
		if len(animes) > 0 {
			break
		}
	}
	if len(animes) == 0 {
		if lastErr != nil {
			return nil, lastErr
		}
		return nil, fmt.Errorf("logvar: no anime matched")
	}
	sort.SliceStable(animes, func(i, j int) bool {
		return scoreAnimeCandidate(animes[i], base, episode, season) > scoreAnimeCandidate(animes[j], base, episode, season)
	})
	if len(animes) > 3 {
		animes = animes[:3]
	}
	var fallback *EpisodeCandidate
	var fallbackAnime AnimeCandidate
	for _, anime := range animes {
		episodes, err := c.episodesForAnime(ctx, anime)
		if err != nil || len(episodes) == 0 {
			continue
		}
		if fallback == nil {
			chosen := episodes[0]
			if episode >= 1 && episode <= len(episodes) {
				chosen = episodes[episode-1]
			}
			fallback = &chosen
			fallbackAnime = anime
		}
		if episode > 0 {
			for _, ep := range episodes {
				if ExtractEpisodeNumber(ep.EpisodeTitle) == episode {
					items, err := c.FetchDanmaku(ctx, ep.EpisodeID)
					if err != nil || len(items) == 0 {
						continue
					}
					return &ResolvedDanmaku{AnimeID: anime.AnimeID, AnimeTitle: anime.AnimeTitle, EpisodeID: ep.EpisodeID, EpisodeTitle: ep.EpisodeTitle, Items: items, WantedEpisode: episode, EpisodeFromHint: true}, nil
				}
			}
		}
	}
	if fallback == nil {
		return nil, fmt.Errorf("logvar: no episodes found")
	}
	items, err := c.FetchDanmaku(ctx, fallback.EpisodeID)
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, fmt.Errorf("logvar: no comments")
	}
	return &ResolvedDanmaku{AnimeID: fallbackAnime.AnimeID, AnimeTitle: fallbackAnime.AnimeTitle, EpisodeID: fallback.EpisodeID, EpisodeTitle: fallback.EpisodeTitle, Items: items, WantedEpisode: episode, EpisodeFromHint: false}, nil
}

func (c *LogVarClient) episodesForAnime(ctx context.Context, anime AnimeCandidate) ([]EpisodeCandidate, error) {
	params := url.Values{}
	params.Set("anime", CleanAnimeTitle(anime.AnimeTitle))
	data, err := c.get(ctx, "/api/v2/search/episodes", params)
	if err != nil {
		return nil, err
	}
	root, err := decodeJSONAny(data)
	if err != nil {
		return nil, err
	}
	list := extractMapList(root)
	// Prefer the entry matching animeId, otherwise exact/loose title.
	var matching []map[string]any
	for _, item := range list {
		if anime.AnimeID != "" && anyString(item, "animeId", "id") == anime.AnimeID {
			matching = append(matching, item)
		}
	}
	if len(matching) == 0 {
		key := CleanAnimeTitle(anime.AnimeTitle)
		for _, item := range list {
			if CleanAnimeTitle(anyString(item, "animeTitle", "title", "name")) == key {
				matching = append(matching, item)
			}
		}
	}
	if len(matching) == 0 {
		matching = list
	}
	return parseEpisodesFromAnimeMaps(matching), nil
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

// FetchDanmaku calls /api/v2/comment/{episodeId}?format=json.
func (c *LogVarClient) FetchDanmaku(ctx context.Context, episodeID string) ([]DanmakuItem, error) {
	params := url.Values{}
	params.Set("format", "json")
	data, err := c.get(ctx, "/api/v2/comment/"+url.PathEscape(episodeID), params)
	if err != nil {
		return nil, err
	}
	root, err := decodeJSONAny(data)
	if err != nil {
		return nil, fmt.Errorf("logvar: decode danmaku: %w", err)
	}
	list := extractMapList(root)
	items := make([]DanmakuItem, 0, len(list))
	for _, m := range list {
		if item, ok := mapToDanmakuItem(m); ok {
			items = append(items, item)
		}
	}
	return NormalizeDanmaku(items, 0), nil
}
func ChineseNumeral(n int) string {
	digits := []string{"零", "一", "二", "三", "四", "五", "六", "七", "八", "九", "十"}
	if n >= 1 && n <= 10 {
		return digits[n]
	}
	if n > 10 && n < 20 {
		return "十" + digits[n-10]
	}
	if n >= 20 && n < 100 {
		if n%10 == 0 {
			return digits[n/10] + "十"
		}
		return digits[n/10] + "十" + digits[n%10]
	}
	return strconv.Itoa(n)
}
