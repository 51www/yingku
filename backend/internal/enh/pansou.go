package enh

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type PanSouItem struct {
	Note     string
	URL      string
	Password string
	Datetime string
	Source   string
}

type PanSouClient struct {
	baseURL    string
	sharecode  string
	httpClient *http.Client
}

func NewPanSouClient(baseURL, sharecode string) *PanSouClient {
	base := strings.TrimSpace(baseURL)
	code := strings.TrimSpace(sharecode)
	if u, err := url.Parse(base); err == nil && u.Query().Get("sharecode") != "" {
		if code == "" {
			code = u.Query().Get("sharecode")
		}
		u.RawQuery = ""
		base = u.String()
	}
	return &PanSouClient{baseURL: strings.TrimRight(base, "/"), sharecode: code, httpClient: &http.Client{Timeout: 25 * time.Second}}
}

func (c *PanSouClient) Search(ctx context.Context, keyword string) ([]PanSouItem, int, error) {
	if c == nil || c.baseURL == "" {
		return nil, 0, fmt.Errorf("pansou: base url is not configured")
	}
	params := url.Values{}
	params.Set("kw", strings.TrimSpace(keyword))
	params.Set("cloud_types", "quark")
	if c.sharecode != "" {
		params.Set("sharecode", c.sharecode)
	}
	endpoint := c.baseURL + "/api/search?" + params.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "Mozilla/5.0")
	res, err := c.httpClient.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("pansou: request: %w", err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if err != nil {
		return nil, 0, err
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return nil, 0, fmt.Errorf("pansou: status %d", res.StatusCode)
	}
	var raw struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    struct {
			Total        int `json:"total"`
			MergedByType struct {
				Quark []struct {
					URL      string `json:"url"`
					Password string `json:"password"`
					Note     string `json:"note"`
					Datetime string `json:"datetime"`
					Source   string `json:"source"`
				} `json:"quark"`
			} `json:"merged_by_type"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, 0, fmt.Errorf("pansou: decode response: %w", err)
	}
	if raw.Code != 0 {
		return nil, 0, fmt.Errorf("pansou: %s", raw.Message)
	}
	items := make([]PanSouItem, 0, len(raw.Data.MergedByType.Quark))
	for _, it := range raw.Data.MergedByType.Quark {
		if !strings.Contains(it.URL, "pan.quark.cn") {
			continue
		}
		items = append(items, PanSouItem{Note: it.Note, URL: it.URL, Password: it.Password, Datetime: it.Datetime, Source: it.Source})
	}
	return items, raw.Data.Total, nil
}
