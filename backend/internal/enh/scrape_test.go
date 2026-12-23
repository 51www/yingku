package enh

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/nianzhibai/91/backend/internal/catalog"
)

func TestScrapeVideoAutoAndPending(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/3/search/tv":
			_ = json.NewEncoder(w).Encode(map[string]any{"results": []map[string]any{{
				"id": 90228, "name": "沙丘：预言", "original_name": "Dune: Prophecy", "first_air_date": "2024-11-17", "poster_path": "/p.jpg", "backdrop_path": "/b.jpg", "vote_average": 8.4, "popularity": 60,
			}}})
		case "/3/search/movie":
			_ = json.NewEncoder(w).Encode(map[string]any{"results": []map[string]any{}})
		case "/3/tv/90228":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id": 90228, "name": "沙丘：预言", "original_name": "Dune: Prophecy", "first_air_date": "2024-11-17",
				"overview": "沙海之下，预言苏醒。", "poster_path": "/p.jpg", "backdrop_path": "/b.jpg",
				"vote_average": 8.4, "episode_run_time": []int{55}, "genres": []map[string]any{{"name": "科幻"}},
			})
		}
	}))
	t.Cleanup(server.Close)
	cat, err := catalog.Open(filepath.Join(t.TempDir(), "scrape.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cat.Close() })
	client := NewTMDBClient("test-token", server.URL, "zh-CN", 10)
	client.sleep = func(ctx context.Context, d time.Duration) error { return nil }
	scraper := &Scraper{Catalog: cat, TMDB: client, MinScore: 0.6}

	res := scraper.ScrapeVideo(context.Background(), catalog.EnhVideoSource{VideoID: "d:1", DriveID: "d", FileName: "Dune.Prophecy.S01E03.2024.1080p.WEB-DL.mkv"})
	if res.Status != "auto" || res.TMDBID != 90228 || res.Score < 0.6 {
		t.Fatalf("scrape result = %+v", res)
	}
	meta, err := cat.GetEnhMediaMeta(context.Background(), "d:1")
	if err != nil || meta.MatchStatus != "auto" || meta.TMDBID != 90228 || meta.Season != 1 || meta.Episode != 3 || meta.TitleCN != "沙丘：预言" || meta.GenresJSON != `["科幻"]` {
		t.Fatalf("meta = %+v err=%v", meta, err)
	}

	// Unrelated name stays pending/failed and is listed for review.
	res = scraper.ScrapeVideo(context.Background(), catalog.EnhVideoSource{VideoID: "d:2", DriveID: "d", FileName: "Completely.Different.1999.mkv"})
	if res.Status != "pending" && res.Status != "failed" {
		t.Fatalf("unmatched status = %+v", res)
	}
	pending, err := cat.ListEnhPending(context.Background(), 20)
	if err != nil || len(pending) != 1 || pending[0].VideoID != "d:2" {
		t.Fatalf("pending = %+v err=%v", pending, err)
	}
}
