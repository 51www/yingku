package enh

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLogVarSearchAndDanmakuNormalization(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer lv-token" {
			t.Errorf("auth = %q", r.Header.Get("Authorization"))
		}
		switch r.URL.Path {
		case "/search":
			if r.URL.Query().Get("anime") != "沙丘" {
				t.Errorf("query = %s", r.URL.RawQuery)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]any{{
				"episodeId": "ep-3", "animeId": "an-1", "animeTitle": "沙丘：预言", "episodeTitle": "第三集", "source": "bilibili", "danmakuCount": 2486,
			}}})
		case "/danmaku":
			if r.URL.Query().Get("id") != "ep-3" {
				t.Errorf("id = %s", r.URL.RawQuery)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"comments": []map[string]any{
				{"time": 12.345, "mode": 1, "color": "#ffffff", "text": "前方高能"},
				{"time": 120000, "mode": 4, "color": 16776960, "text": "底部弹幕"},
				{"p": "5.5,5,16711680", "m": "顶部红色"},
				{"time": 8, "text": ""},
				{"time": 9, "text": "默认颜色"},
			}})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	client := NewLogVarClient(server.URL, "lv-token", 5)
	cands, err := client.SearchEpisodes(context.Background(), "沙丘")
	if err != nil || len(cands) != 1 || cands[0].EpisodeID != "ep-3" || cands[0].DanmakuCount != 2486 {
		t.Fatalf("candidates = %+v err=%v", cands, err)
	}
	items, err := client.FetchDanmaku(context.Background(), "ep-3")
	if err != nil || len(items) != 4 {
		t.Fatalf("items = %+v err=%v", items, err)
	}
	if items[0].Text != "顶部红色" || items[0].Mode != 5 || items[0].Color != "#FF0000" || items[0].Time != 5.5 {
		t.Fatalf("first item = %+v", items[0])
	}
	if items[1].Text != "默认颜色" || items[1].Color != "#FFFFFF" || items[1].Time != 9 {
		t.Fatalf("second item = %+v", items[1])
	}
	if items[2].Text != "前方高能" || items[2].Time != 12.35 || items[2].Color != "#FFFFFF" {
		t.Fatalf("third item = %+v", items[2])
	}
	if items[3].Text != "底部弹幕" || items[3].Time != 120 || items[3].Mode != 4 || items[3].Color != "#FFFF00" {
		t.Fatalf("fourth item = %+v", items[3])
	}
	capped := NormalizeDanmaku(items, 2)
	if len(capped) != 2 || capped[0].Time > capped[1].Time {
		t.Fatalf("capped = %+v", capped)
	}
}
