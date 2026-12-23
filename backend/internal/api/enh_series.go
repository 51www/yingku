package api

import (
	"database/sql"
	"errors"
	"net/http"
	"regexp"
	"sort"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/nianzhibai/91/backend/internal/catalog"
	"github.com/nianzhibai/91/backend/internal/enh"
)

func (s *Server) handleEnhSeriesDetail(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if s.enhDisabled(w, r) {
		return
	}
	videoID := strings.TrimSpace(chi.URLParam(r, "videoId"))
	if videoID == "" {
		writeErr(w, r, http.StatusBadRequest, errors.New("videoId is required"))
		return
	}
	values, err := s.currentEnhValues(r)
	if err != nil {
		writeServiceUnavailable(w, r, "read enhancement settings", err)
		return
	}
	meta, metaErr := s.Catalog.GetEnhMediaMeta(r.Context(), videoID)
	if metaErr != nil && metaErr != sql.ErrNoRows {
		writeServiceUnavailable(w, r, "load enhancement metadata", metaErr)
		return
	}
	if meta != nil && meta.MediaType == "tv" && meta.TMDBID > 0 {
		episodes, err := s.Catalog.ListEnhTvEpisodes(r.Context(), meta.TMDBID)
		if err != nil {
			writeServiceUnavailable(w, r, "list series episodes", err)
			return
		}
		if len(episodes) > 0 {
			resp := enhTvDetailDTO{
				TMDBID: meta.TMDBID, Title: meta.TitleCN, Year: meta.Year, Overview: meta.Overview,
				PosterURL:   enhImageURL(values, "w500", meta.PosterPath),
				BackdropURL: enhImageURL(values, "w1280", meta.BackdropPath),
				VoteAverage: meta.VoteAverage, Episodes: make([]enhTvEpisodeDTO, 0, len(episodes)),
			}
			if resp.Title == "" {
				resp.Title = meta.TitleOriginal
			}
			for _, ep := range episodes {
				resp.Episodes = append(resp.Episodes, enhTvEpisodeDTO{
					VideoID: ep.VideoID, Season: ep.Season, Episode: ep.Episode, Title: ep.Title,
					VideoTitle: ep.VideoTitle, FileName: ep.FileName, Overview: ep.Overview,
					MatchStatus: ep.MatchStatus, VoteAverage: ep.VoteAverage,
				})
			}
			s.enrichTvDetail(r, &resp)
			writeJSON(w, http.StatusOK, resp)
			return
		}
	}
	sources, err := s.Catalog.EnhScrapeSources(r.Context(), "video", videoID, 1)
	if err != nil || len(sources) == 0 {
		writeErr(w, r, http.StatusNotFound, errors.New("video not found"))
		return
	}
	src := sources[0]
	dirVideos, err := s.Catalog.ListEnhVideosInDir(r.Context(), src.DriveID, src.DirPath)
	if err != nil {
		writeServiceUnavailable(w, r, "list series videos", err)
		return
	}
	// If this directory is a season folder (e.g. 地球脉动 第二季 or
	// 实习医生格蕾第四季), include sibling season directories under the same
	// parent show folder. Top-level season folders share a stripped show title.
	trimmedDir := strings.Trim(src.DirPath, "/")
	segments := strings.Split(trimmedDir, "/")
	dirTitle, _, dirSeason := enh.ShowTitleFromDir(src.DirPath)
	if dirSeason > 0 {
		parent := strings.Join(segments[:len(segments)-1], "/")
		if parent != "" {
			if sibling, err := s.Catalog.ListEnhVideosInDirPrefix(r.Context(), src.DriveID, parent+"/"); err == nil && len(sibling) > 0 {
				dirVideos = sibling
			}
		} else if dirTitle != "" {
			if candidates, err := s.Catalog.ListEnhVideosInDirPrefix(r.Context(), src.DriveID, ""); err == nil && len(candidates) > 0 {
				siblings := make([]catalog.EnhVideoSource, 0, len(candidates))
				for _, candidate := range candidates {
					if strings.Contains(strings.Trim(candidate.DirPath, "/"), "/") {
						continue
					}
					candidateTitle, _, candidateSeason := enh.ShowTitleFromDir(candidate.DirPath)
					if candidateSeason > 0 && strings.EqualFold(strings.TrimSpace(candidateTitle), strings.TrimSpace(dirTitle)) {
						siblings = append(siblings, candidate)
					}
				}
				if len(siblings) > 0 {
					dirVideos = siblings
				}
			}
		}
	}
	if len(dirVideos) == 0 {
		dirVideos = []catalog.EnhVideoSource{src}
	}
	resp := enhTvDetailDTO{TMDBID: 0, Episodes: make([]enhTvEpisodeDTO, 0, len(dirVideos))}
	title := seriesTitleFromDir(src.DirPath)
		if meta != nil {
			resp.Year = meta.Year
			resp.Overview = meta.Overview
			resp.VoteAverage = meta.VoteAverage
			resp.PosterURL = enhImageURL(values, "w500", meta.PosterPath)
			resp.BackdropURL = enhImageURL(values, "w1280", meta.BackdropPath)
			if strings.TrimSpace(meta.TitleCN) != "" && (meta.MediaType == "tv" || len(dirVideos) <= 1) {
				title = meta.TitleCN
			}
		}
	resp.Title = title
	if resp.PosterURL == "" && len(dirVideos) > 0 {
		// dir fallback poster: use generated local thumbnail when metadata has none
		resp.PosterURL = "/p/thumb/" + dirVideos[0].VideoID
	}
	type itemWithOrder struct {
		ep     enhTvEpisodeDTO
		season int
		number int
	}
	ordered := make([]itemWithOrder, 0, len(dirVideos))
	for _, v := range dirVideos {
		raw := strings.TrimSpace(v.FileName)
		if raw == "" {
			raw = v.Title
		}
		parsed := enh.ParseFileName(raw)
		if _, _, folderSeason := enh.ShowTitleFromDir(v.DirPath); folderSeason > 0 {
			parsed.Season = folderSeason
		}
		ep := enhTvEpisodeDTO{
			VideoID: v.VideoID, Season: parsed.Season, Episode: parsed.Episode,
			Title: v.Title, VideoTitle: v.Title, FileName: v.FileName, MatchStatus: "pending",
		}
		if ep.Title == "" {
			ep.Title = raw
		}
		ordered = append(ordered, itemWithOrder{ep: ep, season: parsed.Season, number: parsed.Episode})
	}
	sort.SliceStable(ordered, func(i, j int) bool {
		if ordered[i].season != ordered[j].season {
			return ordered[i].season < ordered[j].season
		}
		if ordered[i].number != ordered[j].number {
			return ordered[i].number < ordered[j].number
		}
		return ordered[i].ep.FileName < ordered[j].ep.FileName
	})
	for _, item := range ordered {
		if item.ep.Season == 0 {
			item.ep.Season = 1
		}
		resp.Episodes = append(resp.Episodes, item.ep)
	}
	s.enrichTvDetail(r, &resp)
	writeJSON(w, http.StatusOK, resp)
}

var reTitleNoise = regexp.MustCompile(`[（(【\\[][^）)\\]）]*(?:\\d+\\s*[集话]|1080|2160|4K|超清|高清|蓝光|中字|英语|国语|粤语|字幕)[^）)\\]）]*[）)】\\]]`)

func seriesTitleFromDir(dirPath string) string {
	if title, _, _ := enh.ShowTitleFromDir(dirPath); strings.TrimSpace(title) != "" {
		return title
	}
	segments := strings.Split(strings.Trim(dirPath, "/"), "/")
	if len(segments) == 0 {
		return "未命名剧集"
	}
	last := strings.TrimSpace(segments[len(segments)-1])
	last = strings.TrimSpace(reSeasonSuffix.ReplaceAllString(last, ""))
	last = strings.TrimSpace(reTitleNoise.ReplaceAllString(last, ""))
	if last == "" {
		return "未命名剧集"
	}
	return last
}