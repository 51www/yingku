import { useEffect, useMemo, useState } from "react";
import { Link, useNavigate, useParams } from "react-router";
import { EnhArtPlayer } from "@/components/EnhArtPlayer";
import { fetchEnhMedia, fetchEnhSeries, fetchEnhVariants, type EnhMediaDetail, type EnhTvDetail, type EnhTvEpisode, type EnhVariant } from "@/lib/enhApi";
import { fetchVideoSubtitles } from "@/data/videos";
import { displayTitleFrom, episodeDisplayTitle } from "@/lib/title";
import brandIconUrl from "@/assets/brand-icon.png";
import placeholderPoster from "@/assets/placeholder-poster.svg";
import { EnhSmartImage } from "@/components/EnhSmartImage";
import "@/styles/enh-wall.css";

type SubtitleItem = { url: string; name?: string; label?: string; type: string; language?: string; ext?: string };

type VideoDetailLite = {
  id: string;
  title: string;
  videoSrc: string;
  playbackUrl?: string;
  poster: string;
  previewSrc?: string;
};

function groupBySeason(episodes: EnhTvEpisode[]): Array<[number, EnhTvEpisode[]]> {
  const map = new Map<number, EnhTvEpisode[]>();
  for (const ep of episodes) {
    const season = ep.season || 1;
    const list = map.get(season) ?? [];
    list.push(ep);
    map.set(season, list);
  }
  return [...map.entries()].sort((a, b) => a[0] - b[0]);
}

export default function EnhPlayPage() {
  const { id = "" } = useParams();
  const navigate = useNavigate();
  const [video, setVideo] = useState<VideoDetailLite | null>(null);
  const [meta, setMeta] = useState<EnhMediaDetail | null>(null);
  const [series, setSeries] = useState<EnhTvDetail | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [subtitles, setSubtitles] = useState<SubtitleItem[]>([]);
  const [panelOpen, setPanelOpen] = useState(true);
  const [episodePages, setEpisodePages] = useState<Record<number, number>>({});
  const [variants, setVariants] = useState<EnhVariant[]>([]);

  useEffect(() => {
    if (!id) { setError("缺少视频 ID"); return; }
    let active = true;
    setVideo(null);
    setError(null);
    fetch("/api/video/" + encodeURIComponent(id), { credentials: "same-origin" })
      .then(async (res) => {
        if (!res.ok) throw new Error("加载视频失败");
        return (await res.json()) as VideoDetailLite;
      })
      .then((data) => { if (active) setVideo(data); })
      .catch((err: unknown) => { if (active) setError(err instanceof Error ? err.message : "加载失败"); });
    fetchEnhMedia(id).then((data) => { if (active) setMeta(data); }).catch(() => undefined);
    fetchEnhSeries(id).then((data) => { if (active) setSeries(data); }).catch(() => { if (active) setSeries(null); });
    fetchEnhVariants(id).then((list) => { if (active) setVariants(list); }).catch(() => { if (active) setVariants([]); });
    fetchVideoSubtitles(id)
      .then((list) => { if (active) setSubtitles((list || []).filter((s) => s.url && (s.type === "vtt" || s.type === "srt" || s.type === "ass")) as SubtitleItem[]); })
      .catch(() => undefined);
    return () => { active = false; };
  }, [id]);

  useEffect(() => {
    if (!series) return;
    const current = series.episodes.find((ep) => ep.videoId === id);
    if (!current) return;
    const season = current.season || 1;
    const seasonEps = series.episodes.filter((ep) => (ep.season || 1) === season);
    const index = seasonEps.findIndex((ep) => ep.videoId === id);
    if (index >= 0) {
      setEpisodePages((prev) => ({ ...prev, [season]: Math.floor(index / 40) }));
    }
  }, [id, series]);

  const nextVideo = useMemo(() => {
    if (!meta || meta.mediaType !== "tv" || !series) return null;
    const index = series.episodes.findIndex((ep) => ep.videoId === id);
    if (index >= 0 && index + 1 < series.episodes.length) {
      const next = series.episodes[index + 1];
      const showTitle = meta?.title || series?.title || "";
      return { videoId: next.videoId, title: episodeDisplayTitle(next, showTitle) || next.title || next.videoTitle || next.fileName };
    }
    return null;
  }, [id, meta, series]);

  const seasons = useMemo(() => (series ? groupBySeason(series.episodes) : []), [series]);
  const trustedMovie = meta?.mediaType === "movie" && (meta.matchStatus === "auto" || meta.matchStatus === "manual");
  const episodeList = series?.episodes ?? [];
  const episodesHaveNumbers = episodeList.some((ep) => (ep.season || 0) > 0 || (ep.episode || 0) > 0);
  const isTv = meta?.mediaType === "tv" || (!trustedMovie && (episodeList.length > 1 || (episodeList.length > 0 && episodesHaveNumbers)));

  if (error) {
    return (
      <div className="enh-play-page enh-state">
        <h1>无法打开播放页</h1>
        <p>{error}</p>
        <Link className="enh-btn enh-btn--ghost" to="/wall">返回海报墙</Link>
      </div>
    );
  }
  if (!video) {
    return <div className="enh-play-page enh-state">正在打开播放器…</div>;
  }

  const title = isTv
    ? displayTitleFrom(series?.title, meta?.title, video.title)
    : displayTitleFrom(meta?.title, series?.title, video.title);
  const episodeLabel = meta?.mediaType === "tv" && meta.season > 0
    ? `S${String(meta.season).padStart(2, "0")}E${String(meta.episode || 0).padStart(2, "0")}`
    : "";
  const year = meta?.year || series?.year || 0;
  const overview = series?.overview || series?.doubanSummary || "";
  const genres = series?.genres || [];
  const directors = series?.directors || [];
  const actors = series?.actors || [];
  const backdrop = series?.backdropUrl || meta?.backdropUrl || meta?.posterUrl || series?.posterUrl || video.poster || "";
  const currentEpisode = series?.episodes.find((ep) => ep.videoId === id);
  const currentEpisodeTitle = currentEpisode && isTv ? episodeDisplayTitle(currentEpisode, title) : "";

  return (
    <div className="enh-play-page">
      {backdrop && <div className="enh-play-ambient" style={{ backgroundImage: `url(${backdrop})` }} />}
      <div className="enh-play-veil" />
      <header className="enh-play-head">
        <Link to="/" className="enh-play-brand" aria-label="影库首页">
          <img src={brandIconUrl} alt="" />
          <span>影库</span>
        </Link>
        <span className="enh-play-divider" />
        <Link className="enh-play-back" to="/wall">← 海报墙</Link>
        <div className="enh-play-title">
          <div className="enh-play-title__main">
            <strong>{title}</strong>
            {episodeLabel && <span className="enh-play-epchip">{episodeLabel}</span>}
            {currentEpisodeTitle && <span className="enh-play-eptitle">{currentEpisodeTitle}</span>}
          </div>
          <div className="enh-play-title__sub">
            {[year ? String(year) : "", genres.slice(0, 3).join(" / ")].filter(Boolean).join(" · ")}
          </div>
        </div>
        <button type="button" className="enh-play-toggle" onClick={() => setPanelOpen((v) => !v)}>
          {panelOpen ? "收起介绍" : isTv ? "剧集介绍" : "影片介绍"}
        </button>
      </header>
      <div className="enh-play-body">
        <div className="enh-play-stage">
          <EnhArtPlayer
            src={video.videoSrc}
            poster={video.poster}
            title={title}
            videoId={id}
            subtitles={subtitles}
            nextVideoId={nextVideo?.videoId}
            nextTitle={nextVideo?.title}
            variants={variants}
          />
        </div>
        {panelOpen && (
          <aside className="enh-play-info" aria-label="剧集介绍">
            <div className="enh-info-hero">
              <div className="enh-info-poster"><EnhSmartImage sources={[series?.posterUrl, meta?.posterUrl, video.poster, "/p/thumb/" + encodeURIComponent(id)]} fallback={placeholderPoster} alt="" /></div>
              <div className="enh-info-head">
                <div className="enh-info-kicker">
                  {isTv ? `剧集 · 共 ${series?.episodes.length ?? 0} 集` : "电影"}
                </div>
                <h2>{title}</h2>
                <div className="enh-info-meta">
                  {series?.doubanRating ? <span className="enh-pill enh-pill--gold">豆瓣 {series.doubanRating.toFixed(1)}</span> : null}
                  {series?.voteAverage ? <span className="enh-pill">TMDB {series.voteAverage.toFixed(1)}</span> : null}
                  {year > 0 && <span className="enh-pill">{year}</span>}
                  {isTv && currentEpisode ? <span className="enh-pill enh-pill--accent">第 {currentEpisode.episode || (series?.episodes.findIndex((e) => e.videoId === id) ?? 0) + 1} 集</span> : null}
                </div>
                {genres.length > 0 && (
                  <div className="enh-info-tags">
                    {genres.slice(0, 4).map((g) => <span key={g}>{g}</span>)}
                  </div>
                )}
              </div>
            </div>

            {(directors.length > 0 || actors.length > 0) && (
              <div className="enh-info-credits">
                {directors.length > 0 && <div><em>导演</em><span>{directors.slice(0, 3).join(" / ")}</span></div>}
                {actors.length > 0 && <div><em>主演</em><span>{actors.slice(0, 6).join(" / ")}</span></div>}
              </div>
            )}

            {overview && (
              <section className="enh-info-section">
                <h3>剧情简介</h3>
                <p className="enh-info-overview">{overview}</p>
              </section>
            )}

            {isTv && seasons.length > 0 && (
              <section className="enh-info-section enh-info-episodes">
                {seasons.map(([season, episodes]) => {
                  const totalPages = Math.max(1, Math.ceil(episodes.length / 40));
                  const page = Math.min(totalPages - 1, Math.max(0, episodePages[season] ?? 0));
                  const pageEpisodes = episodes.slice(page * 40, page * 40 + 40);
                  const currentInSeason = episodes.findIndex((ep) => ep.videoId === id);
                  return (
                    <div key={season}>
                      <div className="enh-season-head">
                        <h3>第 {season} 季</h3>
                        <span>{episodes.length} 集</span>
                      </div>
                      {totalPages > 1 && (
                        <div className="enh-ep-ranges">
                          {Array.from({ length: totalPages }, (_, i) => (
                            <button
                              type="button"
                              key={i}
                              className={i === page ? "is-active" : ""}
                              onClick={() => setEpisodePages((prev) => ({ ...prev, [season]: i }))}
                            >
                              {i * 40 + 1}-{Math.min(episodes.length, (i + 1) * 40)}
                            </button>
                          ))}
                        </div>
                      )}
                      <div className="enh-episodes">
                        {pageEpisodes.map((ep, epIndex) => (
                          <button
                            type="button"
                            key={ep.videoId}
                            className={`enh-episode${ep.videoId === id ? " is-current" : ""}`}
                            onClick={() => { if (ep.videoId !== id) navigate(`/wall/play/${encodeURIComponent(ep.videoId)}`); }}
                          >
                            <span className="enh-episode__num">第 {ep.episode || epIndex + 1} 集</span>
                            <span className="enh-episode__main">
                              <strong>{episodeDisplayTitle(ep, title) || "第 " + (ep.episode || epIndex + 1) + " 集"}</strong>
                            </span>
                            {ep.videoId === id && <span className="enh-episode__playing">正在播放</span>}
                          </button>
                        ))}
                      </div>
                      {totalPages > 1 && (
                        <div className="enh-ep-pager">
                          <button type="button" disabled={page <= 0} onClick={() => setEpisodePages((prev) => ({ ...prev, [season]: page - 1 }))}>上一页</button>
                          <button
                            type="button"
                            onClick={() => {
                              const target = currentInSeason >= 0 ? Math.floor(currentInSeason / 40) : page;
                              setEpisodePages((prev) => ({ ...prev, [season]: target }));
                            }}
                          >
                            定位当前
                          </button>
                          <button type="button" disabled={page >= totalPages - 1} onClick={() => setEpisodePages((prev) => ({ ...prev, [season]: page + 1 }))}>下一页</button>
                        </div>
                      )}
                    </div>
                  );
                })}
              </section>
            )}
          </aside>
        )}
      </div>
    </div>
  );
}