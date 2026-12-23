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
		if r.URL.Query().Get("sharecode") != "abc" {
			t.Errorf("missing sharecode query: %s", r.URL.RawQuery)
		}
		switch r.URL.Path {
		case "/api/v2/search/anime":
			if r.URL.Query().Get("keyword") != "沙丘：预言" && r.URL.Query().Get("keyword") != "沙丘 预言" {
				t.Errorf("keyword = %s", r.URL.RawQuery)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"animes": []map[string]any{{"animeId": "an-1", "animeTitle": "沙丘：预言", "episodeCount": 6}}})
		case "/api/v2/search/episodes":
			if r.URL.Query().Get("anime") == "" {
				t.Errorf("missing anime query")
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"animes": []map[string]any{{
				"animeId": "an-1", "animeTitle": "沙丘：预言",
				"episodes": []map[string]any{{"episodeId": "ep-3", "episodeTitle": "第3集"}, {"episodeId": "ep-4", "episodeTitle": "第4集"}},
			}}})
		case "/api/v2/comment/ep-3":
			if r.URL.Query().Get("format") != "json" {
				t.Errorf("format = %s", r.URL.RawQuery)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"comments": []map[string]any{
				{"p": "12.345,1,16777215", "m": "前方高能"},
				{"p": "120,4,16776960", "m": "底部弹幕"},
				{"p": "5.5,5,16711680", "m": "顶部红色"},
				{"p": "8,1,0", "m": ""},
				{"p": "9,1,0", "m": "默认颜色"},
			}})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	client := NewLogVarClient(server.URL+"?sharecode=abc", "lv-token", 5)

	cands, err := client.SearchEpisodes(context.Background(), "沙丘")
	if err != nil || len(cands) != 2 || cands[0].EpisodeID != "ep-3" || cands[0].AnimeTitle != "沙丘：预言" {
		t.Fatalf("candidates = %+v err=%v", cands, err)
	}
	items, err := client.FetchDanmaku(context.Background(), "ep-3")
	if err != nil || len(items) != 4 {
		t.Fatalf("items = %+v err=%v", items, err)
	}
	if items[0].Text != "顶部红色" || items[0].Mode != 5 || items[0].Color != "#FF0000" || items[0].Time != 5.5 {
		t.Fatalf("first item = %+v", items[0])
	}
	if items[2].Time != 12.35 || items[2].Text != "前方高能" {
		t.Fatalf("third item = %+v", items[2])
	}
	capped := NormalizeDanmaku(items, 2)
	if len(capped) != 2 || capped[0].Time > capped[1].Time {
		t.Fatalf("capped = %+v", capped)
	}
	resolved, err := client.ResolveByTitle(context.Background(), "沙丘：预言", 0, 3)
	if err != nil || resolved.EpisodeID != "ep-3" || resolved.AnimeID != "an-1" || len(resolved.Items) != 4 || !resolved.EpisodeFromHint {
		t.Fatalf("resolved = %+v err=%v", resolved, err)
	}
}
