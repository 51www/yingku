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
	ID        string
	Title     string
	SubTitle  string
	Year      string
	Type      string
	PosterURL string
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
}

type DoubanClient struct {
	httpClient *http.Client
}

func NewDoubanClient() *DoubanClient {
	return &DoubanClient{httpClient: &http.Client{Timeout: 6 * time.Second}}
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

func (c *DoubanClient) Search(ctx context.Context, query string) ([]DoubanCandidate, error) {
	params := url.Values{}
	params.Set("q", strings.TrimSpace(query))
	endpoint := "https://movie.douban.com/j/subject_suggest?" + params.Encode()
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
		out = append(out, DoubanCandidate{ID: item.ID, Title: item.Title, SubTitle: item.SubTitle, Year: item.Year, Type: item.Type, PosterURL: item.Img})
	}
	return out, nil
}

func (c *DoubanClient) Subject(ctx context.Context, id string) (*DoubanSubject, error) {
	endpoint := "https://m.douban.com/rexxar/api/v2/movie/" + url.PathEscape(strings.TrimSpace(id))
	body, err := c.get(ctx, endpoint, "https://m.douban.com/")
	if err != nil {
		return nil, err
	}
	var raw struct {
		ID            string `json:"id"`
		Title         string `json:"title"`
		OriginalTitle string `json:"original_title"`
		Year          string `json:"year"`
		Intro         string `json:"intro"`
		CoverURL      string `json:"cover_url"`
		URL           string `json:"url"`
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
	if subject.Year == "" {
		// Some payloads only expose year inside card_subtitle.
		subject.Year = ""
	}
	subject.RatingCount = int(float64(subject.RatingCount))
	_ = strconv.Itoa
	return subject, nil
}
