package catalog

import (
	"context"
	"path/filepath"
	"testing"
)

func TestEnhMediaMetaLockedRowsSurviveAutoUpsert(t *testing.T) {
	cat, err := Open(filepath.Join(t.TempDir(), "enh-meta.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cat.Close() })
	ctx := context.Background()

	auto := &EnhMediaMeta{
		VideoID: "drive-file1", FilePath: "Movies/Interstellar.2014.1080p.mkv", StorageID: "drive",
		MediaType: "movie", TMDBID: 157336, TitleCN: "星际穿越", Year: 2014,
		GenresJSON: `["科幻","冒险"]`, MatchStatus: "auto", MatchScore: 0.93,
	}
	if err := cat.UpsertEnhMediaMeta(ctx, auto); err != nil {
		t.Fatal(err)
	}
	got, err := cat.GetEnhMediaMeta(ctx, "drive-file1")
	if err != nil || got.TMDBID != 157336 || got.MatchStatus != "auto" || got.TitleCN != "星际穿越" || got.Locked {
		t.Fatalf("auto meta = %+v err=%v", got, err)
	}

	manual := *got
	manual.TMDBID = 42
	manual.TitleCN = "手动修正"
	manual.MatchStatus = "manual"
	manual.Locked = true
	if err := cat.UpsertEnhMediaMeta(ctx, &manual); err != nil {
		t.Fatal(err)
	}
	got, err = cat.GetEnhMediaMeta(ctx, "drive-file1")
	if err != nil || got.TMDBID != 42 || !got.Locked || got.MatchStatus != "manual" {
		t.Fatalf("manual meta = %+v err=%v", got, err)
	}

	// A later automatic scrape must not overwrite the locked row.
	overwrite := *auto
	overwrite.TMDBID = 999
	overwrite.TitleCN = "被覆盖"
	overwrite.MatchStatus = "auto"
	if err := cat.UpsertEnhMediaMeta(ctx, &overwrite); err != nil {
		t.Fatal(err)
	}
	got, err = cat.GetEnhMediaMeta(ctx, "drive-file1")
	if err != nil || got.TMDBID != 42 || got.TitleCN != "手动修正" || !got.Locked {
		t.Fatalf("locked row overwritten: %+v err=%v", got, err)
	}

	if _, err := cat.GetEnhMediaMeta(ctx, "missing"); err == nil {
		t.Fatal("missing row should return sql.ErrNoRows")
	}
}

func TestEnhWallGenreMatching(t *testing.T) {
	cases := []struct {
		item EnhWallItem
		want string
		ok   bool
	}{
		{EnhWallItem{Genres: []string{"纪录"}}, "documentary", true},
		{EnhWallItem{Genres: []string{"纪录片"}}, "documentary", true},
		{EnhWallItem{Genres: []string{"Documentary"}}, "documentary", true},
		{EnhWallItem{Genres: []string{"动画", "喜剧", "Sci-Fi & Fantasy"}}, "animation", true},
		{EnhWallItem{Genres: []string{"动画", "喜剧", "Sci-Fi & Fantasy"}}, "scifi", true},
		{EnhWallItem{Genres: []string{"动作冒险"}}, "action", true},
		{EnhWallItem{Genres: []string{"真人秀"}}, "variety", true},
		{EnhWallItem{Genres: []string{"剧情"}}, "documentary", false},
		{EnhWallItem{Overview: "本片是一部纪录片", FileName: "软体动物.mkv"}, "documentary", true},
	}
	for _, tc := range cases {
		if got := enhWallMatchesGenre(&tc.item, canonicalWallGenre(tc.want)); got != tc.ok {
			t.Fatalf("genre %q for %+v = %v, want %v", tc.want, tc.item, got, tc.ok)
		}
	}
}

func TestEnhWallNormalizesCanonicalSeasonDirs(t *testing.T) {
	a := normalizeWallDir("quark", "电视剧/实习医生格蕾 (2005)/Season 01")
	b := normalizeWallDir("quark", "电视剧/实习医生格蕾 (2005)/Season 02")
	if a != b || a != "quark|电视剧/实习医生格蕾 (2005)" {
		t.Fatalf("normalizeWallDir = %q / %q", a, b)
	}
	if got := normalizeWallDir("quark", "电视剧/地球脉动 (2006)/第二季"); got != "quark|电视剧/地球脉动 (2006)" {
		t.Fatalf("legacy chinese season dir = %q", got)
	}
}
