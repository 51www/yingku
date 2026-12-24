package enh

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

var (
	reShowOrderPrefix  = regexp.MustCompile("^\\s*0*\\d{1,2}\\s*[.、_:：-]\\s*")
	reShowSeasonEN     = regexp.MustCompile("(?i)(?:[\\s._-]+)(?:season[\\s._-]*(\\d{1,2})|s(\\d{1,2}))\\s*$")
	rePureSeasonCN     = regexp.MustCompile("^第\\s*[0-9一二三四五六七八九十两]+\\s*季$")
	rePureSeasonEN     = regexp.MustCompile("(?i)^(?:season[\\s._-]*\\d{1,2}|s\\d{1,2})$")
	reBracketShow      = regexp.MustCompile("《([^》]{1,80})》|「([^」]{1,80})」|『([^』]{1,80})』")
	reAngleStrip       = regexp.MustCompile("[《》「」『』]")
	reEpisodeCountHint = regexp.MustCompile("(?:全|共)?\\s*\\d+\\s*集")
	reTrailingEpisode  = regexp.MustCompile("^0*(\\d{1,3})$")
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

var genericShowDirMarkers = []string{
	"纪录片", "记录片", "推荐", "合集", "全集", "系列", "片单", "精选", "电影", "电视剧",
	"剧集", "影视", "资源", "动画", "动漫", "综艺", "documentary", "collection", "movies", "series",
}

func isGenericShowDir(value string) bool {
	if genericShowDirs[normalizeShowDirKey(value)] {
		return true
	}
	lower := strings.ToLower(strings.TrimSpace(value))
	if lower == "" {
		return false
	}
	for _, marker := range genericShowDirMarkers {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	return false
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

func cleanShowTitleCandidate(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	raw = reAngleStrip.ReplaceAllString(raw, " ")
	raw = strings.TrimSpace(reShowOrderPrefix.ReplaceAllString(raw, ""))
	if raw == "" {
		return ""
	}
	raw = strings.TrimSpace(reEpisodeSxxExx.ReplaceAllString(raw, " "))
	raw = strings.TrimSpace(reEpisodeCN.ReplaceAllString(raw, " "))
	raw = strings.TrimSpace(reEpisodeEP.ReplaceAllString(raw, " "))
	if raw == "" {
		return ""
	}
	title, _, _ := parseShowSegment(raw)
	title = strings.TrimSpace(title)
	if title == "" || isGenericShowDir(title) {
		return ""
	}
	return title
}

func earliestEpisodeMarkerIndex(name string) int {
	best := -1
	for _, loc := range [][]int{
		reEpisodeSxxExx.FindStringIndex(name),
		reEpisodeCN.FindStringIndex(name),
		reEpisodeEP.FindStringIndex(name),
	} {
		if loc != nil && (best == -1 || loc[0] < best) {
			best = loc[0]
		}
	}
	return best
}

// ShowTitleFromFileName extracts a show name embedded in an episode file name
// such as "13_《地球脉动》第13集 喀拉喀托火山.mp4".
func ShowTitleFromFileName(fileName string) string {
	name := strings.TrimSpace(fileName)
	if name == "" {
		return ""
	}
	if idx := strings.LastIndex(name, "."); idx > 0 {
		ext := strings.ToLower(name[idx+1:])
		if len(ext) >= 2 && len(ext) <= 5 && !strings.ContainsAny(ext, " /\\") {
			if _, err := strconv.Atoi(ext); err != nil {
				name = name[:idx]
			}
		}
	}
	if m := reBracketShow.FindStringSubmatch(name); m != nil {
		for _, group := range m[1:] {
			if title := cleanShowTitleCandidate(group); title != "" {
				return title
			}
		}
	}
	if idx := earliestEpisodeMarkerIndex(name); idx > 0 {
		if title := cleanShowTitleCandidate(name[:idx]); title != "" {
			return title
		}
	}
	return ""
}

// episodeNumberFromShowFile extracts a trailing episode number from files such
// as "走向共和02.mp4" that follow the show-name naming convention but are
// missing the explicit SxxExx marker.
func episodeNumberFromShowFile(fileName, showTitle string) int {
	name := strings.TrimSpace(fileName)
	show := strings.TrimSpace(showTitle)
	if name == "" || show == "" {
		return 0
	}
	if idx := strings.LastIndex(name, "."); idx > 0 {
		ext := strings.ToLower(name[idx+1:])
		if len(ext) >= 2 && len(ext) <= 5 && !strings.ContainsAny(ext, " /\\") {
			if _, err := strconv.Atoi(ext); err != nil {
				name = name[:idx]
			}
		}
	}
	name = strings.TrimSpace(reShowOrderPrefix.ReplaceAllString(name, ""))
	if len(name) < len(show) || !strings.EqualFold(name[:len(show)], show) {
		return 0
	}
	rest := strings.TrimSpace(name[len(show):])
	rest = strings.Trim(rest, " ._-—:：、")
	if rest == "" {
		return 0
	}
	if m := reEpisodeCN.FindStringSubmatch(rest); m != nil {
		if n, err := strconv.Atoi(m[1]); err == nil && n > 0 {
			return n
		}
	}
	if m := reTrailingEpisode.FindStringSubmatch(rest); m != nil {
		if n, err := strconv.Atoi(m[1]); err == nil && n > 0 {
			return n
		}
	}
	return 0
}

// ParseVideoSource chooses the TMDB search keyword for one library video. For
// episode-like file names it prefers the show folder name over the per-episode
// title, while still extracting season/episode numbers from the file name.
// Canonical library naming is "剧名 (年份)/Season NN/剧名 SxxExx.ext"; the year
// comes from the TMDB-based folder name and files without SxxExx still get an
// episode number from a trailing numeric suffix.
func ParseVideoSource(fileName, title, dirPath string) ParsedName {
	parsed := ParseFileName(fileName)
	if !parsed.IsTV && reEpisodeCountHint.MatchString(fileName+" "+dirPath) {
		parsed.IsTV = true
		if parsed.Season == 0 {
			parsed.Season = 1
		}
	}
	if strings.TrimSpace(parsed.Query) == "" {
		fromTitle := ParseFileName(title)
		parsed.Query = fromTitle.Query
		if parsed.Year == 0 {
			parsed.Year = fromTitle.Year
		}
	}
	showTitle, dirYear, dirSeason := ShowTitleFromDir(dirPath)
	if showTitle == "" && parsed.IsTV {
		showTitle = ShowTitleFromFileName(fileName)
	}
	if showTitle != "" {
		// A Season NN directory is a strong series hint even when the file
		// itself lacks SxxExx.
		if !parsed.IsTV && dirSeason > 0 {
			parsed.IsTV = true
		}
		if parsed.IsTV {
			if parsed.Episode == 0 {
				if ep := episodeNumberFromShowFile(fileName, showTitle); ep > 0 {
					parsed.Episode = ep
				}
			}
			parsed.Query = showTitle
			if dirYear > 0 {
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
