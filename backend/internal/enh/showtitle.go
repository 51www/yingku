package enh

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

var (
	reShowOrderPrefix = regexp.MustCompile("^\\s*0*\\d{1,2}\\s*(?:[.、_:：-]\\s*|\\s+)")
	reShowSeasonEN    = regexp.MustCompile("(?i)(?:[\\s._-]+)(?:season[\\s._-]*(\\d{1,2})|s(\\d{1,2}))\\s*$")
	rePureSeasonCN    = regexp.MustCompile("^第\\s*[0-9一二三四五六七八九十两]+\\s*季$")
	rePureSeasonEN    = regexp.MustCompile("(?i)^(?:season[\\s._-]*\\d{1,2}|s\\d{1,2})$")
)

var genericShowDirs = map[string]bool{
	"电视剧": true, "电影": true, "纪录片": true, "动画": true, "动漫": true, "综艺": true,
	"国产剧": true, "国产电视剧": true, "国产": true, "美剧": true, "日剧": true, "韩剧": true,
	"港剧": true, "台剧": true, "英剧": true, "泰剧": true, "连续剧": true, "剧集": true,
	"影片": true, "影视": true, "视频": true, "下载": true, "资源": true, "网盘": true,
	"夸克": true, "夸克网盘": true, "新建文件夹": true, "影库资源": true,
	"正片": true, "全集": true, "合集": true, "高清": true, "超清": true, "蓝光": true,
	"中字": true, "国语": true, "字幕": true, "完整版": true, "未删减": true, "特辑": true, "花絮": true,
	"movies": true, "movie": true, "tv": true, "tvshows": true, "shows": true, "series": true,
	"anime": true, "documentary": true, "documentaries": true, "downloads": true, "download": true,
	"video": true, "videos": true, "media": true, "film": true, "films": true,
}

func normalizeShowDirKey(value string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(value)) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func isGenericShowDir(value string) bool {
	return genericShowDirs[normalizeShowDirKey(value)]
}

func pureSeasonNumber(segment string) int {
	seg := strings.TrimSpace(segment)
	if rePureSeasonCN.MatchString(seg) {
		if m := reSeasonCN.FindStringSubmatch(seg); m != nil {
			return parseSeasonNumber(m[1])
		}
	}
	if rePureSeasonEN.MatchString(seg) {
		lower := strings.ToLower(seg)
		if strings.HasPrefix(lower, "season") {
			lower = strings.TrimPrefix(lower, "season")
		} else {
			lower = strings.TrimPrefix(lower, "s")
		}
		lower = strings.TrimLeft(lower, " ._-")
		if n, err := strconv.Atoi(strings.TrimSpace(lower)); err == nil {
			return n
		}
	}
	return 0
}

func parseShowSegment(segment string) (string, int, int) {
	seg := strings.TrimSpace(segment)
	if seg == "" {
		return "", 0, 0
	}
	if s := pureSeasonNumber(seg); s > 0 {
		return "", 0, s
	}
	season := 0
	if m := reSeasonCN.FindStringSubmatch(seg); m != nil {
		season = parseSeasonNumber(m[1])
		seg = strings.TrimSpace(reSeasonCN.ReplaceAllString(seg, " "))
	}
	if season == 0 {
		if loc := reShowSeasonEN.FindStringSubmatchIndex(seg); loc != nil {
			if inner := reShowSeasonEN.FindStringSubmatch(seg); inner != nil {
				if inner[1] != "" {
					season, _ = strconv.Atoi(inner[1])
				} else {
					season, _ = strconv.Atoi(inner[2])
				}
			}
			seg = strings.TrimSpace(seg[:loc[0]] + seg[loc[1]:])
		}
	}
	seg = strings.TrimSpace(reShowOrderPrefix.ReplaceAllString(seg, ""))
	if seg == "" {
		return "", 0, season
	}
	parsed := ParseFileName(seg)
	return strings.TrimSpace(parsed.Query), parsed.Year, season
}

// ShowTitleFromDir derives the series/movie folder title from a video's
// directory chain. Season folders are skipped (and remembered) so episode files
// are searched by the show name instead of their single-episode title.
func ShowTitleFromDir(dirPath string) (string, int, int) {
	clean := strings.Trim(strings.TrimSpace(strings.ReplaceAll(dirPath, "\\", "/")), "/")
	if clean == "" {
		return "", 0, 0
	}
	segments := strings.Split(clean, "/")
	season := 0
	for i := len(segments) - 1; i >= 0; i-- {
		seg := strings.TrimSpace(segments[i])
		if seg == "" {
			continue
		}
		if s := pureSeasonNumber(seg); s > 0 {
			if season == 0 {
				season = s
			}
			continue
		}
		title, year, segSeason := parseShowSegment(seg)
		if segSeason > 0 && season == 0 {
			season = segSeason
		}
		if title == "" || isGenericShowDir(seg) || isGenericShowDir(title) {
			continue
		}
		return title, year, season
	}
	return "", 0, season
}

// ParseVideoSource chooses the TMDB search keyword for one library video. For
// episode-like file names it prefers the show folder name over the per-episode
// title, while still extracting season/episode numbers from the file name.
func ParseVideoSource(fileName, title, dirPath string) ParsedName {
	parsed := ParseFileName(fileName)
	if strings.TrimSpace(parsed.Query) == "" {
		fromTitle := ParseFileName(title)
		parsed.Query = fromTitle.Query
		if parsed.Year == 0 {
			parsed.Year = fromTitle.Year
		}
	}
	showTitle, dirYear, dirSeason := ShowTitleFromDir(dirPath)
	if showTitle != "" {
		if parsed.IsTV {
			sameShow := TitleSimilarity(parsed.Query, showTitle) >= 0.8
			parsed.Query = showTitle
			if !sameShow {
				parsed.Year = dirYear
			} else if parsed.Year == 0 && dirYear > 0 {
				parsed.Year = dirYear
			}
			if dirSeason > 0 {
				parsed.Season = dirSeason
			}
			if parsed.Season == 0 {
				parsed.Season = 1
			}
		} else if strings.TrimSpace(parsed.Query) == "" || isGenericShowDir(parsed.Query) {
			parsed.Query = showTitle
			if parsed.Year == 0 && dirYear > 0 {
				parsed.Year = dirYear
			}
		}
	} else if parsed.IsTV && parsed.Season == 0 {
		parsed.Season = 1
	}
	return parsed
}
