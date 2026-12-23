package api

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/nianzhibai/91/backend/internal/auth"
	"github.com/nianzhibai/91/backend/internal/catalog"
	"github.com/nianzhibai/91/backend/internal/enh"
)

func newEnhSettingsTestServer(t *testing.T) (*httptest.Server, *http.Client) {
	t.Helper()
	cat, err := catalog.Open(filepath.Join(t.TempDir(), "enh-test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cat.Close() })
	userID, err := cat.CreateUser(context.Background(), "owner", "unused", "admin")
	if err != nil {
		t.Fatal(err)
	}
	if err := cat.CreateSession(context.Background(), "owner-session", time.Hour, userID); err != nil {
		t.Fatal(err)
	}
	authenticator := &auth.Authenticator{Catalog: cat}
	router := chi.NewRouter()
	library := &Server{
		Catalog:                  cat,
		EnhanceEnabled:           func() bool { return true },
		EnhanceAutoScrapeOnScan:  func() bool { return true },
		EnhanceWorkerConcurrency: func() int { return 2 },
	}
	library.RegisterRoutes(router, authenticator)
	(&AdminServer{Catalog: cat, Auth: authenticator}).Register(router, library.RegisterAdminRoutes)
	server := httptest.NewServer(router)
	t.Cleanup(server.Close)
	return server, server.Client()
}

func enhRequest(t *testing.T, client *http.Client, method, url, body string, cookie *http.Cookie) (*http.Response, []byte) {
	t.Helper()
	req, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	if cookie != nil {
		req.AddCookie(cookie)
	}
	res, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res, data
}

func TestEnhSettingsMaskPersistAndValidate(t *testing.T) {
	server, client := newEnhSettingsTestServer(t)
	cookie := &http.Cookie{Name: "vs_admin", Value: "owner-session"}

	res, _ := enhRequest(t, client, http.MethodGet, server.URL+"/api/enh/status", "", nil)
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status without session = %d", res.StatusCode)
	}

	res, data := enhRequest(t, client, http.MethodGet, server.URL+"/api/enh/status", "", cookie)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status with session = %d: %s", res.StatusCode, data)
	}
	var status enhStatusDTO
	if err := json.Unmarshal(data, &status); err != nil || !status.Enabled || !status.AutoScrapeOnScan || status.WorkerConcurrency != 2 {
		t.Fatalf("status = %s err=%v", data, err)
	}

	res, data = enhRequest(t, client, http.MethodGet, server.URL+"/admin/api/enh/settings", "", cookie)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("get settings = %d: %s", res.StatusCode, data)
	}
	var initial enhSettingsDTO
	if err := json.Unmarshal(data, &initial); err != nil {
		t.Fatal(err)
	}
	if initial.TMDBAPIKeySet || initial.LogVarTokenSet || initial.DanmakuMaxItems != 20000 || initial.DanmakuOpacity != 80 {
		t.Fatalf("defaults = %+v", initial)
	}

	body := `{"tmdbApiKey":"secret-tmdb","logvarToken":"secret-logvar","tmdbLanguage":"zh-CN","tmdbQpsLimit":4,"scrapeMinScore":0.7,"danmakuMaxItems":15000,"danmakuCacheTtl":3600,"danmakuDefaultOn":false,"danmakuOpacity":70,"logvarTimeout":10}`
	res, data = enhRequest(t, client, http.MethodPut, server.URL+"/admin/api/enh/settings", body, cookie)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("put settings = %d: %s", res.StatusCode, data)
	}
	if strings.Contains(string(data), "secret-tmdb") || strings.Contains(string(data), "secret-logvar") {
		t.Fatalf("secret leaked in response: %s", data)
	}
	var updated enhSettingsDTO
	if err := json.Unmarshal(data, &updated); err != nil {
		t.Fatal(err)
	}
	if !updated.TMDBAPIKeySet || updated.TMDBAPIKey != enh.SecretMask || updated.TMDBQPSLimit != 4 || updated.DanmakuMaxItems != 15000 || updated.DanmakuDefaultOn {
		t.Fatalf("updated = %+v", updated)
	}

	// Sending the mask again keeps the stored secret unchanged.
	maskBody := `{"tmdbApiKey":"` + enh.SecretMask + `","logvarToken":"` + enh.SecretMask + `","danmakuOpacity":75}`
	res, data = enhRequest(t, client, http.MethodPut, server.URL+"/admin/api/enh/settings", maskBody, cookie)
	if res.StatusCode != http.StatusOK {
		t.Fatalf("put masked settings = %d: %s", res.StatusCode, data)
	}
	var masked enhSettingsDTO
	if err := json.Unmarshal(data, &masked); err != nil {
		t.Fatal(err)
	}
	if !masked.TMDBAPIKeySet || !masked.LogVarTokenSet || masked.DanmakuOpacity != 75 {
		t.Fatalf("masked put cleared secrets or lost values: %+v", masked)
	}

	// Invalid range is rejected.
	res, _ = enhRequest(t, client, http.MethodPut, server.URL+"/admin/api/enh/settings", `{"danmakuOpacity":5}`, cookie)
	if res.StatusCode != http.StatusBadRequest {
		t.Fatalf("invalid settings = %d", res.StatusCode)
	}

	// Persisted values survive a new request round-trip.
	res, data = enhRequest(t, client, http.MethodGet, server.URL+"/admin/api/enh/settings", "", cookie)
	if res.StatusCode != http.StatusOK || !strings.Contains(string(data), `"danmakuOpacity":75`) {
		t.Fatalf("persisted settings = %d: %s", res.StatusCode, data)
	}
}
