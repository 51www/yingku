package enh

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func newTestTMDB(t *testing.T, handler http.HandlerFunc) *TMDBClient {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	client := NewTMDBClient("test-token", server.URL, "zh-CN", 10)
	client.sleep = func(ctx context.Context, d time.Duration) error { return nil }
	return client
}

func TestTMDBSearchAndDetails(t *testing.T) {
	client := newTestTMDB(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Errorf("auth header = %q", r.Header.Get("Authorization"))
		}
		switch r.URL.Path {
		case "/3/search/movie":
			if r.URL.Query().Get("query") != "Interstellar" || r.URL.Query().Get("year") != "2014" || r.URL.Query().Get("language") != "zh-CN" {
				t.Errorf("unexpected query: %s", r.URL.RawQuery)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"results": []map[string]any{{
				"id": 157336, "title": "星际穿越", "original_title": "Interstellar", "release_date": "2014-11-05", "poster_path": "/p.jpg", "backdrop_path": "/b.jpg", "vote_average": 8.4, "popularity": 120,
			}}})
		case "/3/search/tv":
			if r.URL.Query().Get("first_air_date_year") != "2024" {
				t.Errorf("tv year query: %s", r.URL.RawQuery)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"results": []map[string]any{{
				"id": 90228, "name": "沙丘：预言", "original_name": "Dune: Prophecy", "first_air_date": "2024-11-17", "popularity": 50,
			}}})
		case "/3/movie/157336":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id": 157336, "title": "星际穿越", "original_title": "Interstellar", "release_date": "2014-11-05",
				"runtime": 169, "vote_average": 8.4, "genres": []map[string]any{{"name": "科幻"}, {"name": "冒险"}},
			})
		case "/3/tv/90228":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id": 90228, "name": "沙丘：预言", "original_name": "Dune: Prophecy", "first_air_date": "2024-11-17",
				"episode_run_time": []int{55}, "genres": []map[string]any{{"name": "Sci-Fi"}},
			})
		default:
			http.NotFound(w, r)
		}
	})

	movies, err := client.SearchMovie(context.Background(), "Interstellar", 2014)
	if err != nil || len(movies) != 1 || movies[0].TMDBID != 157336 || movies[0].Year != 2014 || movies[0].MediaType != "movie" {
		t.Fatalf("movies = %+v err=%v", movies, err)
	}
	tv, err := client.SearchTV(context.Background(), "沙丘", 2024)
	if err != nil || len(tv) != 1 || tv[0].TMDBID != 90228 || tv[0].Year != 2024 || tv[0].MediaType != "tv" {
		t.Fatalf("tv = %+v err=%v", tv, err)
	}
	movieDetail, err := client.MovieDetails(context.Background(), 157336)
	if err != nil || movieDetail.RuntimeMin != 169 || len(movieDetail.Genres) != 2 {
		t.Fatalf("movie detail = %+v err=%v", movieDetail, err)
	}
	tvDetail, err := client.TVDetails(context.Background(), 90228)
	if err != nil || tvDetail.RuntimeMin != 55 || len(tvDetail.Genres) != 1 {
		t.Fatalf("tv detail = %+v err=%v", tvDetail, err)
	}
	if got := TMDBImageURL("https://img.example/t/p/", "w500", "/abc.jpg"); got != "https://img.example/t/p/w500/abc.jpg" {
		t.Fatalf("image url = %q", got)
	}
	if got := TMDBImageURL("", "w500", ""); got != "" {
		t.Fatalf("empty image url = %q", got)
	}
}

func TestTMDBRetriesTransientAndLimitsQPS(t *testing.T) {
	var attempts int32
	client := newTestTMDB(t, func(w http.ResponseWriter, r *http.Request) {
		n := atomic.AddInt32(&attempts, 1)
		if n == 1 {
			w.WriteHeader(http.StatusBadGateway)
			_, _ = w.Write([]byte("bad gateway"))
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"results": []map[string]any{}})
	})
	var slept []time.Duration
	client.sleep = func(ctx context.Context, d time.Duration) error {
		slept = append(slept, d)
		return nil
	}
	client.qps = 1
	if _, err := client.SearchMovie(context.Background(), "x", 0); err != nil {
		t.Fatalf("search after retry: %v", err)
	}
	if atomic.LoadInt32(&attempts) != 2 {
		t.Fatalf("attempts = %d, want 2", attempts)
	}
	if _, err := client.SearchMovie(context.Background(), "y", 0); err != nil {
		t.Fatal(err)
	}
	if len(slept) < 2 {
		t.Fatalf("expected retry backoff and qps wait, got slept=%v", slept)
	}

	bad := newTestTMDB(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"status_message":"Invalid API key"}`))
	})
	_, err := bad.SearchMovie(context.Background(), "x", 0)
	if err == nil || strings.Contains(err.Error(), "test-token") {
		t.Fatalf("error should be reported without leaking the key: %v", err)
	}
}
