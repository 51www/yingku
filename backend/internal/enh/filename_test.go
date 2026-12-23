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
