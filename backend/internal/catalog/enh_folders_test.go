package catalog

import (
	"context"
	"path/filepath"
	"testing"
)

func TestListEnhFolders(t *testing.T) {
	cat, err := Open(filepath.Join(t.TempDir(), "enh-folders.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cat.Close() })
	ctx := context.Background()

	if err := cat.UpsertDrive(ctx, &Drive{ID: "quark", Kind: "quark", Name: "夸克网盘", RootID: "0"}); err != nil {
		t.Fatal(err)
	}
	insert := func(id, name, dirPath string, hidden bool) {
		t.Helper()
		if err := cat.UpsertVideo(ctx, &Video{
			ID: id, DriveID: "quark", FileID: id, FileName: name, Title: name, Hidden: hidden,
		}); err != nil {
			t.Fatal(err)
		}
		if _, err := cat.db.ExecContext(ctx, "UPDATE videos SET dir_path = ? WHERE id = ?", dirPath, id); err != nil {
			t.Fatal(err)
		}
	}
	insert("v1", "地球脉动.S01E01.mkv", "电视剧/地球脉动/第一季", false)
	insert("v2", "地球脉动.S01E02.mkv", "电视剧/地球脉动/第一季", false)
	insert("v3", "地球脉动.S01E10.mkv", "电视剧/地球脉动/第一季", false)
	insert("v4", "地球脉动.S02E01.mkv", "电视剧/地球脉动/第二季", false)
	insert("v5", "电影.mkv", "电影", false)
	insert("v6", "隐藏.mkv", "电影", true)
	if err := cat.UpsertEnhMediaMeta(ctx, &EnhMediaMeta{
		VideoID: "v1", MediaType: "tv", TMDBID: 90228, TitleCN: "地球脉动", Season: 1, Episode: 1, MatchStatus: "auto",
	}); err != nil {
		t.Fatal(err)
	}

	root, err := cat.ListEnhFolders(ctx, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if root.DriveID != "quark" {
		t.Fatalf("default drive = %q", root.DriveID)
	}
	if len(root.Drives) != 1 || root.Drives[0].VideoCount != 5 {
		t.Fatalf("drives = %+v", root.Drives)
	}
	if len(root.Folders) != 2 {
		t.Fatalf("root folders = %+v", root.Folders)
	}
	var tvFolder EnhFolderEntry
	for _, folder := range root.Folders {
		if folder.Name == "电视剧" {
			tvFolder = folder
		}
	}
	if tvFolder.VideoCount != 4 || tvFolder.FolderCount != 1 {
		t.Fatalf("tv folder = %+v", tvFolder)
	}
	if tvFolder.SeriesVideoID != "v1" {
		t.Fatalf("tv folder series = %q", tvFolder.SeriesVideoID)
	}

	season, err := cat.ListEnhFolders(ctx, "quark", "/电视剧/地球脉动/")
	if err != nil {
		t.Fatal(err)
	}
	if season.Path != "电视剧/地球脉动" || len(season.Folders) != 2 {
		t.Fatalf("season listing = path %q folders %+v", season.Path, season.Folders)
	}
	if season.Folders[0].Name != "第一季" || season.Folders[0].VideoCount != 3 {
		t.Fatalf("first season = %+v", season.Folders[0])
	}

	episodes, err := cat.ListEnhFolders(ctx, "quark", "电视剧/地球脉动/第一季")
	if err != nil {
		t.Fatal(err)
	}
	if len(episodes.Files) != 3 {
		t.Fatalf("files = %+v", episodes.Files)
	}
	wantOrder := []string{"v1", "v2", "v3"}
	for i, want := range wantOrder {
		if episodes.Files[i].VideoID != want {
			t.Fatalf("files order = %+v", episodes.Files)
		}
	}
	if episodes.Files[0].TitleCN != "地球脉动" || episodes.Files[0].TMDBID != 90228 || episodes.Files[0].Season != 1 {
		t.Fatalf("meta join = %+v", episodes.Files[0])
	}

	movies, err := cat.ListEnhFolders(ctx, "quark", "电影")
	if err != nil {
		t.Fatal(err)
	}
	if len(movies.Files) != 1 || movies.Files[0].VideoID != "v5" {
		t.Fatalf("hidden video leaked into folder listing: %+v", movies.Files)
	}
}
