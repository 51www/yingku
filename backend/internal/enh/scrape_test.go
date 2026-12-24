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

func TestScrapeVideoDoubanFallback(t *testing.T) {
	tmdbServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/3/search/tv", "/3/search/movie":
			_ = json.NewEncoder(w).Encode(map[string]any{"results": []map[string]any{}})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(tmdbServer.Close)
	doubanServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/suggest":
			_ = json.NewEncoder(w).Encode([]map[string]any{{
				"id": "26694967", "title": "航拍中国 第一季", "sub_title": "航拍中国 第一季",
				"year": "2017", "type": "tv", "episode": "6",
			}})
		case "/rexxar/api/v2/movie/26694967":
			http.NotFound(w, r)
		case "/rexxar/api/v2/tv/26694967":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id": "26694967", "title": "航拍中国 第一季", "year": "2017", "type": "tv", "is_tv": true,
				"aka": []string{"Aerial China Season 1"}, "genres": []string{"纪录片"},
				"intro": "空中视角俯瞰中国", "cover_url": "https://img9.doubanio.com/view/photo/m_ratio_poster/public/p1.jpg",
				"rating": map[string]any{"value": 9.1, "count": 50131},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(doubanServer.Close)

	cat, err := catalog.Open(filepath.Join(t.TempDir(), "scrape-douban.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cat.Close() })
	client := NewTMDBClient("test-token", tmdbServer.URL, "zh-CN", 10)
	client.sleep = func(ctx context.Context, d time.Duration) error { return nil }
	douban := NewDoubanClient()
	douban.baseURL = doubanServer.URL + "/rexxar/api/v2"
	douban.suggestURL = doubanServer.URL + "/suggest"
	scraper := &Scraper{Catalog: cat, TMDB: client, Douban: douban, MinScore: 0.6}

	res := scraper.ScrapeVideo(context.Background(), catalog.EnhVideoSource{
		VideoID: "q:1", DriveID: "q", FileName: "航拍中国.S01E02.1080p.mkv", DirPath: "纪录片/航拍中国",
	})
	if res.Status != "auto" || res.Title != "航拍中国" || res.TMDBID != 0 {
		t.Fatalf("douban scrape result = %+v", res)
	}
	meta, err := cat.GetEnhMediaMeta(context.Background(), "q:1")
	if err != nil {
		t.Fatal(err)
	}
	if meta.MediaType != "tv" || meta.TitleCN != "航拍中国" || meta.TitleOriginal != "Aerial China Season 1" ||
		meta.Year != 2017 || meta.Season != 1 || meta.Episode != 2 || meta.MatchStatus != "auto" || meta.TMDBID != 0 {
		t.Fatalf("douban meta = %+v", meta)
	}
	if meta.PosterPath != "https://img9.doubanio.com/view/photo/m_ratio_poster/public/p1.jpg" ||
		meta.VoteAverage != 9.1 || meta.GenresJSON != `["纪录片"]` || meta.Overview != "空中视角俯瞰中国" {
		t.Fatalf("douban meta fields = %+v", meta)
	}
	pending, err := cat.ListEnhPending(context.Background(), 20)
	if err != nil || len(pending) != 0 {
		t.Fatalf("douban match should not stay pending: %+v err=%v", pending, err)
	}

	// A scraper without TMDB (no API key configured) must still resolve via Douban.
	doubanOnly := &Scraper{Catalog: cat, Douban: douban, MinScore: 0.6}
	res = doubanOnly.ScrapeVideo(context.Background(), catalog.EnhVideoSource{
		VideoID: "q:3", DriveID: "q", FileName: "航拍中国.S01E03.1080p.mkv", DirPath: "纪录片/航拍中国",
	})
	if res.Status != "auto" || res.Title != "航拍中国" || res.TMDBID != 0 {
		t.Fatalf("douban-only scrape result = %+v", res)
	}
	meta, err = cat.GetEnhMediaMeta(context.Background(), "q:3")
	if err != nil {
		t.Fatal(err)
	}
	if meta.PosterPath == "" || meta.MatchStatus != "auto" || meta.Season != 1 || meta.Episode != 3 {
		t.Fatalf("douban-only meta = %+v", meta)
	}

	res = scraper.ScrapeVideo(context.Background(), catalog.EnhVideoSource{VideoID: "q:2", DriveID: "q", FileName: "Totally.Unknown.Film.1999.mkv"})
	if res.Status != "failed" && res.Status != "pending" {
		t.Fatalf("unmatched result = %+v", res)
	}
	pending, err = cat.ListEnhPending(context.Background(), 20)
	if err != nil || len(pending) != 1 || pending[0].VideoID != "q:2" {
		t.Fatalf("unmatched pending = %+v err=%v", pending, err)
	}
}

func TestScrapeVideoDoubanEnglishTitleViaSearch(t *testing.T) {
	doubanServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/rexxar/api/v2/search":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"subjects": map[string]any{"items": []map[string]any{
					{"target_type": "movie", "target": map[string]any{
						"id": "6533054", "title": "饥饿游戏3：嘲笑鸟(上)", "year": "2014",
						"cover_url": "https://img9.doubanio.com/view/photo/m_ratio_poster/public/p2199467907.jpg",
					}},
				}},
			})
		case "/rexxar/api/v2/movie/6533054":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id": "6533054", "title": "饥饿游戏3：嘲笑鸟(上)", "year": "2014", "type": "movie",
				"intro": "嘲笑鸟", "cover_url": "https://img9.doubanio.com/view/photo/m_ratio_poster/public/p2199467907.jpg",
				"rating": map[string]any{"value": 6.3, "count": 205916},
				"genres": []string{"动作", "科幻"},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(doubanServer.Close)

	cat, err := catalog.Open(filepath.Join(t.TempDir(), "scrape-douban-search.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cat.Close() })
	douban := NewDoubanClient()
	douban.baseURL = doubanServer.URL + "/rexxar/api/v2"
	douban.suggestURL = doubanServer.URL + "/suggest"
	scraper := &Scraper{Catalog: cat, Douban: douban, MinScore: 0.6}

	res := scraper.ScrapeVideo(context.Background(), catalog.EnhVideoSource{
		VideoID: "hg:1", DriveID: "hg", FileName: "The.Hunger.Games.Mockingjay.Part.1.2014.1080p.BluRay.mkv",
	})
	if res.Status != "auto" || res.Title != "饥饿游戏3：嘲笑鸟(上)" {
		t.Fatalf("english douban scrape result = %+v", res)
	}
	meta, err := cat.GetEnhMediaMeta(context.Background(), "hg:1")
	if err != nil {
		t.Fatal(err)
	}
	if meta.MediaType != "movie" || meta.Year != 2014 || meta.PosterPath == "" || meta.MatchStatus != "auto" {
		t.Fatalf("english douban meta = %+v", meta)
	}
}
