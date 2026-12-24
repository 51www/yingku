package enh

import "testing"

func TestParseFileName(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want ParsedName
	}{
		{"sxxexx noise", "Dune.Prophecy.S01E03.2024.1080p.WEB-DL.DDP5.1.H.264-NTb.mkv", ParsedName{Query: "Dune Prophecy", Year: 2024, Season: 1, Episode: 3, IsTV: true}},
		{"cn episode", "沙丘：预言.第03集.2024.4K.HDR.国语中字.mkv", ParsedName{Query: "沙丘：预言", Year: 2024, Season: 1, Episode: 3, IsTV: true}},
		{"movie year", "Interstellar (2014) 2160p UHD BluRay REMUX x265 10bit.mkv", ParsedName{Query: "Interstellar", Year: 2014}},
		{"bracket tags", "[字幕组] 迷雾森林 EP06 [1080p][简繁中字].mp4", ParsedName{Query: "迷雾森林", Season: 1, Episode: 6, IsTV: true}},
		{"season only", "The.Mist.Woods.S02.1080p.WEB-DL.mkv", ParsedName{Query: "The Mist Woods", Season: 2, IsTV: true}},
		{"episode count and bilingual noise", "航拍中国 2017 4K 全6集.mp4", ParsedName{Query: "航拍中国", Year: 2017}},
		{"dotted movie", "Amber_Sands_2021_1080p_x264_AAC.mp4", ParsedName{Query: "Amber Sands", Year: 2021}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ParseFileName(tc.in)
			if got != tc.want {
				t.Fatalf("ParseFileName(%q) = %+v, want %+v", tc.in, got, tc.want)
			}
		})
	}
}

func TestParseVideoSourceUsesShowFolderName(t *testing.T) {
	cases := []struct {
		name     string
		fileName string
		dirPath  string
		want     ParsedName
	}{
		{
			"episode title falls back to folder show name",
			"02.丹凤朝阳.mp4",
			"纪录片/知乎 推荐的13部神级纪录片/10.大明宫",
			ParsedName{Query: "大明宫", Season: 1, Episode: 2, IsTV: true},
		},
		{
			"season folder parent becomes show name",
			"地球脉动.S02E03.mkv",
			"电视剧/地球脉动/第二季",
			ParsedName{Query: "地球脉动", Season: 2, Episode: 3, IsTV: true},
		},
		{
			"season suffix in show folder",
			"03.日月当空.mp4",
			"电视剧/地球脉动 第二季",
			ParsedName{Query: "地球脉动", Season: 2, Episode: 3, IsTV: true},
		},
		{
			"english season folder",
			"01.开端.mp4",
			"电视剧/地球脉动/Season 2",
			ParsedName{Query: "地球脉动", Season: 2, Episode: 1, IsTV: true},
		},
		{
			"file with show name keeps its own year",
			"地球脉动.2006.S01E01.mkv",
			"电视剧/地球脉动",
			ParsedName{Query: "地球脉动", Year: 2006, Season: 1, Episode: 1, IsTV: true},
		},
		{
			"episode title from angle brackets uses show name",
			"13_《地球脉动》第13集 喀拉喀托火山 高清 1080P+.mp4",
			"纪录片",
			ParsedName{Query: "地球脉动", Season: 1, Episode: 13, IsTV: true},
		},
		{
			"episode title from season-prefixed file",
			"Dune.Prophecy.S01E03.2024.1080p.WEB-DL.DDP5.1.H.264-NTb.mkv",
			"电视剧",
			ParsedName{Query: "Dune Prophecy", Year: 2024, Season: 1, Episode: 3, IsTV: true},
		},
		{
			"episode count in folder marks tv",
			"软体动物的秘密世界.mp4",
			"纪录片/软体动物的秘密世界（普通话1集1080P超清）",
			ParsedName{Query: "软体动物的秘密世界", Season: 1, IsTV: true},
		},
		{
			"canonical show folder year and season directory",
			"实习医生格蕾 S02E15.mkv",
			"电视剧/实习医生格蕾 (2005)/Season 02",
			ParsedName{Query: "实习医生格蕾", Year: 2005, Season: 2, Episode: 15, IsTV: true},
		},
		{
			"missing SxxExx takes trailing episode and folder year",
			"走向共和02.mp4",
			"国产剧/走向共和 (2003)/Season 01",
			ParsedName{Query: "走向共和", Year: 2003, Season: 1, Episode: 2, IsTV: true},
		},
		{
			"canonical file ignores trailing release tags",
			"实习医生格蕾 S02E15 1080p.BluRay.x265￡cXcY@FRDS.mkv",
			"电视剧/实习医生格蕾 (2005)/Season 02",
			ParsedName{Query: "实习医生格蕾", Year: 2005, Season: 2, Episode: 15, IsTV: true},
		},
		{
			"season directory marks tv without season in file",
			"航拍中国 S01E01.mkv",
			"纪录片/航拍中国 (2017)/Season 01",
			ParsedName{Query: "航拍中国", Year: 2017, Season: 1, Episode: 1, IsTV: true},
		},
		{
			"movie keeps file title",
			"Interstellar.2014.1080p.mkv",
			"电影/星际穿越",
			ParsedName{Query: "Interstellar", Year: 2014},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ParseVideoSource(tc.fileName, tc.fileName, tc.dirPath)
			if got != tc.want {
				t.Fatalf("ParseVideoSource(%q, %q) = %+v, want %+v", tc.fileName, tc.dirPath, got, tc.want)
			}
		})
	}
}
