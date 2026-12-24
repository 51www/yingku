package enh

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type DoubanCandidate struct {
	ID         string
	Title      string
	SubTitle   string
	Year       string
	Type       string
	Episode    string
	PosterURL  string
	SearchRank int // 1-based rank from Douban's full-text search; 0 for suggest results.
}

type DoubanSubject struct {
	ID            string
	Title         string
	OriginalTitle string
	Year          string
	Rating        float64
	RatingCount   int
	Genres        []string
	Directors     []string
	Actors        []string
	Intro         string
	PosterURL     string
	URL           string
	Type          string
	IsTV          bool
	EpisodesCount int
	Aka           []string
}

type DoubanClient struct {
	httpClient *http.Client
	baseURL    string
	suggestURL string
}

func NewDoubanClient() *DoubanClient {
	return &DoubanClient{
		httpClient: &http.Client{Timeout: 3 * time.Second},
		baseURL:    "https://m.douban.com/rexxar/api/v2",
		suggestURL: "https://movie.douban.com/j/subject_suggest",
	}
}

func (c *DoubanClient) get(ctx context.Context, endpoint, referer string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X)")
	if referer != "" {
		req.Header.Set("Referer", referer)
	}
	res, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, fmt.Errorf("douban: status %d", res.StatusCode)
	}
	return body, nil
}

// searchSubjects uses Douban's full-text subjects search. Unlike the suggest
// endpoint it understands English titles (returning the Chinese entry), reports
// the real movie/tv type and ranks the best match first.
func (c *DoubanClient) searchSubjects(ctx context.Context, query string) ([]DoubanCandidate, error) {
	base := strings.TrimRight(c.baseURL, "/")
	if base == "" {
		base = "https://m.douban.com/rexxar/api/v2"
	}
	params := url.Values{}
	params.Set("q", strings.TrimSpace(query))
	body, err := c.get(ctx, base+"/search?"+params.Encode(), "https://m.douban.com/")
	if err != nil {
		return nil, err
	}
	var raw struct {
		Subjects struct {
			Items []struct {
				TargetType string `json:"target_type"`
				Target     struct {
					ID       string `json:"id"`
					Title    string `json:"title"`
					Year     string `json:"year"`
					CoverURL string `json:"cover_url"`
				} `json:"target"`
			} `json:"items"`
		} `json:"subjects"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("douban: decode search: %w", err)
	}
	out := make([]DoubanCandidate, 0, len(raw.Subjects.Items))
	for _, item := range raw.Subjects.Items {
		if item.Target.ID == "" || strings.TrimSpace(item.Target.Title) == "" {
			continue
		}
		kind := strings.ToLower(strings.TrimSpace(item.TargetType))
		if kind != "" && kind != "movie" && kind != "tv" {
			continue
		}
		if kind == "" {
			kind = "movie"
		}
		out = append(out, DoubanCandidate{
			ID: item.Target.ID, Title: item.Target.Title, Year: item.Target.Year, Type: kind,
			PosterURL: item.Target.CoverURL, SearchRank: len(out) + 1,
		})
	}
	return out, nil
}

func (c *DoubanClient) searchSuggest(ctx context.Context, query string) ([]DoubanCandidate, error) {
	params := url.Values{}
	params.Set("q", strings.TrimSpace(query))
	suggestURL := c.suggestURL
	if suggestURL == "" {
		suggestURL = "https://movie.douban.com/j/subject_suggest"
	}
	endpoint := suggestURL + "?" + params.Encode()
	body, err := c.get(ctx, endpoint, "https://movie.douban.com/")
	if err != nil {
		return nil, err
	}
	var raw []struct {
		ID       string `json:"id"`
		Title    string `json:"title"`
		SubTitle string `json:"sub_title"`
		Year     string `json:"year"`
		Type     string `json:"type"`
		Episode  string `json:"episode"`
		Img      string `json:"img"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("douban: decode suggest: %w", err)
	}
	out := make([]DoubanCandidate, 0, len(raw))
	for _, item := range raw {
		if item.ID == "" {
			continue
		}
		out = append(out, DoubanCandidate{ID: item.ID, Title: item.Title, SubTitle: item.SubTitle, Year: item.Year, Type: item.Type, Episode: item.Episode, PosterURL: item.Img})
	}
	return out, nil
}

func (c *DoubanClient) Search(ctx context.Context, query string) ([]DoubanCandidate, error) {
	items, searchErr := c.searchSubjects(ctx, query)
	if len(items) > 0 {
		return items, nil
	}
	items, err := c.searchSuggest(ctx, query)
	if err != nil {
		if searchErr != nil {
			return nil, searchErr
		}
		return nil, err
	}
	return items, nil
}

func (c *DoubanClient) Subject(ctx context.Context, id string) (*DoubanSubject, error) {
	base := strings.TrimRight(c.baseURL, "/")
	if base == "" {
		base = "https://m.douban.com/rexxar/api/v2"
	}
	id = url.PathEscape(strings.TrimSpace(id))
	body, err := c.get(ctx, base+"/movie/"+id, "https://m.douban.com/")
	if err != nil {
		// TV and variety entries live under /tv/ on Douban.
		body, err = c.get(ctx, base+"/tv/"+id, "https://m.douban.com/")
		if err != nil {
			return nil, err
		}
	}
	var raw struct {
		ID            string   `json:"id"`
		Title         string   `json:"title"`
		OriginalTitle string   `json:"original_title"`
		Year          string   `json:"year"`
		Type          string   `json:"type"`
		IsTV          bool     `json:"is_tv"`
		EpisodesCount int      `json:"episodes_count"`
		Aka           []string `json:"aka"`
		Intro         string   `json:"intro"`
		CoverURL      string   `json:"cover_url"`
		URL           string   `json:"url"`
		Rating        struct {
			Value float64 `json:"value"`
			Count int     `json:"count"`
		} `json:"rating"`
		Genres    []string `json:"genres"`
		Directors []struct {
			Name string `json:"name"`
		} `json:"directors"`
		Actors []struct {
			Name string `json:"name"`
		} `json:"actors"`
		Pic struct {
			Large  string `json:"large"`
			Normal string `json:"normal"`
		} `json:"pic"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, fmt.Errorf("douban: decode subject: %w", err)
	}
	subject := &DoubanSubject{
		ID: raw.ID, Title: raw.Title, OriginalTitle: raw.OriginalTitle, Year: raw.Year,
		Rating: raw.Rating.Value, RatingCount: raw.Rating.Count, Genres: raw.Genres,
		Intro: strings.TrimSpace(raw.Intro), PosterURL: raw.CoverURL, URL: raw.URL,
		Type: raw.Type, IsTV: raw.IsTV || raw.Type == "tv", EpisodesCount: raw.EpisodesCount, Aka: raw.Aka,
	}
	if subject.ID == "" {
		subject.ID = id
	}
	if subject.PosterURL == "" {
		if raw.Pic.Large != "" {
			subject.PosterURL = raw.Pic.Large
		} else {
			subject.PosterURL = raw.Pic.Normal
		}
	}
	for _, d := range raw.Directors {
		if strings.TrimSpace(d.Name) != "" {
			subject.Directors = append(subject.Directors, d.Name)
		}
	}
	for _, a := range raw.Actors {
		if strings.TrimSpace(a.Name) != "" {
			subject.Actors = append(subject.Actors, a.Name)
		}
	}
	subject.RatingCount = int(float64(subject.RatingCount))
	_ = strconv.Itoa
	return subject, nil
}

type DoubanDiscoverItem struct {
	ID        string  `json:"id"`
	Title     string  `json:"title"`
	Subtitle  string  `json:"subtitle"`
	Year      string  `json:"year"`
	Type      string  `json:"type"`
	Rating    float64 `json:"rating"`
	PosterURL string  `json:"posterUrl"`
	URL       string  `json:"url"`
}

// Collection fetches a Douban subject collection list (hot/showing/top250...).
func (c *DoubanClient) Collection(ctx context.Context, collectionID string, start, count int) ([]DoubanDiscoverItem, int, error) {
	if start < 0 {
		start = 0
	}
	if count <= 0 || count > 40 {
		count = 20
	}
	endpoint := fmt.Sprintf("https://m.douban.com/rexxar/api/v2/subject_collection/%s/items?start=%d&count=%d", url.PathEscape(collectionID), start, count)
	body, err := c.get(ctx, endpoint, "https://m.douban.com/")
	if err != nil {
		return nil, 0, err
	}
	var raw struct {
		Total int `json:"total"`
		Items []struct {
			ID           string `json:"id"`
			Title        string `json:"title"`
			Year         string `json:"year"`
			Type         string `json:"type"`
			CardSubtitle string `json:"card_subtitle"`
			URL          string `json:"url"`
			Rating       struct {
				Value float64 `json:"value"`
			} `json:"rating"`
			Pic struct {
				Large  string `json:"large"`
				Normal string `json:"normal"`
			} `json:"pic"`
		} `json:"subject_collection_items"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, 0, fmt.Errorf("douban: decode collection: %w", err)
	}
	items := make([]DoubanDiscoverItem, 0, len(raw.Items))
	for _, it := range raw.Items {
		if it.ID == "" || it.Title == "" {
			continue
		}
		poster := it.Pic.Large
		if poster == "" {
			poster = it.Pic.Normal
		}
		items = append(items, DoubanDiscoverItem{
			ID: it.ID, Title: it.Title, Subtitle: it.CardSubtitle, Year: it.Year, Type: it.Type,
			Rating: it.Rating.Value, PosterURL: poster, URL: it.URL,
		})
	}
	return items, raw.Total, nil
}
