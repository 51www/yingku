package enh

import (
	"regexp"
	"strconv"
	"strings"
)

// ParsedName is the structured result of cleaning a video file name before
// searching TMDB.
type ParsedName struct {
	// Query is the cleaned search term passed to metadata providers.
	Query string
	// Year is the detected release year, or 0 when absent.
	Year int
	// Season and Episode are detected numbers, or 0 when absent.
	Season  int
	Episode int
	// IsTV reports whether the name contains a season/episode hint.
	IsTV bool
}

var (
	reEpisodeSxxExx  = regexp.MustCompile(`(?i)(?:^|[^a-z0-9])s(\d{1,2})[ ._-]*e(\d{1,3})(?:[^a-z0-9]|$)`)
	reEpisodeX       = regexp.MustCompile(`(?i)(?:^|[\s._-])(\d{1,2})x(\d{1,3})(?:[\s._-]|$)`)
	reEpisodeCN      = regexp.MustCompile(`第\s*(\d{1,3})\s*[集话話]`)
	reEpisodeEP      = regexp.MustCompile(`(?i)(?:^|[\s._-])ep?(\d{1,3})(?:[\s._-]|$)`)
	reSeasonCN       = regexp.MustCompile(`第\s*([0-9一二三四五六七八九十两]+)\s*季`)
	reSeasonEpisode  = regexp.MustCompile(`第\s*[0-9一二三四五六七八九十两]+\s*季[\s._-]*0*(\d{1,3})(?:[\s._-]|$)`)
	reLeadingEpisode = regexp.MustCompile(`^0*(\d{1,3})[\s._-]+`)
	reSeasonS        = regexp.MustCompile(`(?i)(?:^|[^a-z0-9])s(\d{1,2})(?:[^a-z0-9]|$)`)
	reBrackets       = regexp.MustCompile(`\[[^\]]*\]|【[^】]*】|（[^）]*）|\([^)]*\)`)
	reYear           = regexp.MustCompile(`(?:^|[^0-9])((?:19|20)\d{2})(?:[^0-9]|$)`)
	reTechTag        = regexp.MustCompile(`(?i)(?:2160p|1440p|1080p|720p|4k|8k|hdr|web-dl|webrip|bluray|blu-ray|remux|x264|x265|h\.?264|h\.?265|hevc|10bit)`)
	reReleaseGroup   = regexp.MustCompile(`-[A-Za-z0-9@]+$`)
	reUrlToken       = regexp.MustCompile(`(?i)(?:https?://\S+|(?:www\.)?[a-z0-9-]+\.(?:com|cn|net|org|tv|cc|me|vip|top|xyz)(?:/\S*)?)`)
	rePunctuation    = regexp.MustCompile(`[\-_,.;!?()\[\]{}"]+`)
	reNoiseToken     = regexp.MustCompile(`(?i)^(?:2160p|1440p|1080p|720p|480p|4k|8k|hdr10\+|hdr10|hdr|mu?hd|uhd|dv|dovi|web-dl|webrip|web-rip|bluray|blu-ray|bdrip|remux|x264|x265|h264|h265|h\.264|h\.265|hevc|avc|av1|10bit|8bit|60fps|120fps|aac|ac3|eac3|ddp?\d*(?:\.\d+)?|dts|dts-hd|truehd|atmos|flac|mp3|2audio|8audio|dual|multi|chs|cht|gb|big5|简繁|中字|国粤|国语|粤语|双语|无删减|中英字幕|中文字幕|内封|内嵌|subbed|dubbed|proper|repack|extended|unrated|internal|web|dl|hd|fullhd|uhd)$`)
)

// ParseFileName extracts the search query, year and season/episode hints from a
// messy video file name.
func ParseFileName(fileName string) ParsedName {
	name := strings.TrimSpace(fileName)
	if idx := strings.LastIndex(name, "."); idx > 0 {
		ext := strings.ToLower(name[idx+1:])
		if len(ext) >= 2 && len(ext) <= 5 && !strings.ContainsAny(ext, " \\/") {
			if _, err := strconv.Atoi(ext); err != nil {
				name = name[:idx]
			}
		}
	}
	if reTechTag.MatchString(name) {
		name = reReleaseGroup.ReplaceAllString(name, "")
	}

	out := ParsedName{}
	if m := reEpisodeSxxExx.FindStringSubmatch(name); m != nil {
		out.Season, _ = strconv.Atoi(m[1])
		out.Episode, _ = strconv.Atoi(m[2])
		out.IsTV = true
	} else if m := reEpisodeX.FindStringSubmatch(name); m != nil {
		out.Season, _ = strconv.Atoi(m[1])
		out.Episode, _ = strconv.Atoi(m[2])
		out.IsTV = true
	} else if m := reEpisodeCN.FindStringSubmatch(name); m != nil {
		out.Episode, _ = strconv.Atoi(m[1])
		out.IsTV = true
	} else if m := reEpisodeEP.FindStringSubmatch(name); m != nil {
		out.Episode, _ = strconv.Atoi(m[1])
		out.IsTV = true
	}
	if m := reSeasonCN.FindStringSubmatch(name); m != nil && out.Season == 0 {
		if n := parseSeasonNumber(m[1]); n > 0 {
			out.Season = n
			out.IsTV = true
		}
	}
	if out.Season == 0 {
		if m := reSeasonS.FindStringSubmatch(name); m != nil {
			out.Season, _ = strconv.Atoi(m[1])
			out.IsTV = true
		}
	}
	if out.IsTV && out.Episode == 0 {
		if m := reSeasonEpisode.FindStringSubmatch(name); m != nil {
			out.Episode, _ = strconv.Atoi(m[1])
		}
	}
	if !out.IsTV {
		if m := reLeadingEpisode.FindStringSubmatch(name); m != nil {
			out.Episode, _ = strconv.Atoi(m[1])
			out.IsTV = true
		}
	}
	if out.Season == 0 && out.IsTV {
		if reLeadingEpisode.MatchString(name) || reSeasonEpisode.MatchString(name) {
			out.Season = 1
		} else {
			out.Season = 1
		}
	}

	for _, m := range reYear.FindAllStringSubmatch(name, -1) {
		year, _ := strconv.Atoi(m[1])
		if year == 1920 || year == 2048 || year == 3840 {
			continue
		}
		out.Year = year
		break
	}

	work := reBrackets.ReplaceAllString(name, " ")
	work = reUrlToken.ReplaceAllString(work, " ")
	work = strings.NewReplacer("_", " ", ".", " ").Replace(work)
	fields := strings.Fields(work)
	kept := make([]string, 0, len(fields))
	for _, field := range fields {
		trimmed := strings.Trim(field, " -_")
		if trimmed == "" {
			continue
		}
		if strings.HasPrefix(field, "-") || strings.Contains(trimmed, "@") {
			continue
		}
		if reNoiseToken.MatchString(trimmed) {
			continue
		}
		if isChineseNoiseToken(trimmed) {
			continue
		}
		if reEpisodeCountHint.MatchString(trimmed) && len([]rune(trimmed)) <= 8 {
			continue
		}
		if trimmed == strconv.Itoa(out.Year) || trimmed == "S"+pad2(out.Season) || trimmed == "E"+pad2(out.Episode) {
			continue
		}
		if len(trimmed) == 1 {
			continue
		}
		if _, err := strconv.Atoi(trimmed); err == nil {
			continue
		}
		if out.IsTV && isEpisodeToken(trimmed) {
			continue
		}
		kept = append(kept, trimmed)
	}
	query := strings.Join(kept, " ")
	query = rePunctuation.ReplaceAllString(query, " ")
	query = strings.Join(strings.Fields(query), " ")
	if query == "" {
		query = strings.TrimSpace(rePunctuation.ReplaceAllString(strings.ReplaceAll(name, ".", " "), " "))
	}
	out.Query = query
	return out
}

func pad2(n int) string {
	if n < 10 {
		return "0" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}

func isChineseNoiseToken(token string) bool {
	for _, marker := range []string{"国语", "粤语", "中字", "双语", "简繁", "内封", "内嵌", "无删减", "字幕", "中英", "微信", "高清", "蓝光"} {
		if strings.Contains(token, marker) {
			return true
		}
	}
	return false
}

func isEpisodeToken(token string) bool {
	lower := strings.ToLower(token)
	if reEpisodeSxxExx.MatchString(lower) || reEpisodeCN.MatchString(lower) || reSeasonCN.MatchString(lower) {
		return true
	}
	if strings.HasPrefix(lower, "ep") {
		if _, err := strconv.Atoi(lower[2:]); err == nil {
			return true
		}
	}
	return false
}
func parseSeasonNumber(raw string) int {
	raw = strings.TrimSpace(raw)
	if n, err := strconv.Atoi(raw); err == nil {
		return n
	}
	digits := map[rune]int{'零': 0, '〇': 0, '一': 1, '二': 2, '两': 2, '三': 3, '四': 4, '五': 5, '六': 6, '七': 7, '八': 8, '九': 9}
	total := 0
	current := 0
	for _, r := range raw {
		if r == '十' {
			if current == 0 {
				current = 1
			}
			total += current * 10
			current = 0
			continue
		}
		if d, ok := digits[r]; ok {
			current = d
		}
	}
	return total + current
}
