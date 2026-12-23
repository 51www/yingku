import { useEffect, useMemo, useState } from "react";
import { Link, useParams } from "react-router";
import { fetchEnhFollows, fetchEnhSeries, fetchEnhTvDetail, followEnhSeries, unfollowEnhSeries, type EnhTvDetail, type EnhTvEpisode } from "@/lib/enhApi";
import "@/styles/enh-wall.css";

const HERO_PALETTES: Array<[string, string]> = [
  ["rgba(107,156,255,.55)", "rgba(143,107,255,.35)"],
  ["rgba(255,138,60,.45)", "rgba(255,89,138,.32)"],
  ["rgba(52,211,153,.42)", "rgba(56,189,248,.3)"],
  ["rgba(244,114,182,.42)", "rgba(129,140,248,.32)"],
  ["rgba(250,204,21,.35)", "rgba(249,115,22,.3)"],
];

function hashTitle(value: string): number {
  let h = 2166136261;
  for (let i = 0; i < value.length; i++) {
    h ^= value.charCodeAt(i);
    h = Math.imul(h, 16777619);
  }
  return h >>> 0;
}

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

export default function EnhTvPage() {
  const params = useParams();
  const tmdbId = Number(params.tmdbId || 0);
  const videoIdParam = params.videoId || "";
  const [detail, setDetail] = useState<EnhTvDetail | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [followed, setFollowed] = useState(false);
  const [followBusy, setFollowBusy] = useState(false);

  useEffect(() => {
    if (!videoIdParam && (!Number.isFinite(tmdbId) || tmdbId <= 0)) {
      setError("无效的剧集 ID");
      return;
    }
    let active = true;
    const request = videoIdParam ? fetchEnhSeries(videoIdParam) : fetchEnhTvDetail(tmdbId);
    request
      .then((res) => { if (active) setDetail(res); })
      .catch((err: unknown) => { if (active) setError(err instanceof Error ? err.message : "加载失败"); });
    return () => { active = false; };
  }, [tmdbId, videoIdParam]);

  const followKey = useMemo(() => {
    if (!detail) return "";
    if (detail.tmdbId > 0) return `tmdb:${detail.tmdbId}`;
    const first = detail.episodes[0];
    return first ? `video:${first.videoId}` : "";
  }, [detail]);

  useEffect(() => {
    if (!followKey || !detail) { setFollowed(false); return; }
    let active = true;
    fetchEnhFollows().then((list) => {
      if (!active) return;
      const hit = list.some((item) => item.key === followKey);
      setFollowed(hit);
      if (hit && detail.episodes.length > 0) {
        void followEnhSeries({ key: followKey, title: detail.title, episodeCount: detail.episodes.length }).catch(() => undefined);
      }
    }).catch(() => undefined);
    return () => { active = false; };
  }, [followKey, detail]);

  async function toggleFollow() {
    if (!followKey || !detail) return;
    setFollowBusy(true);
    try {
      if (followed) {
        await unfollowEnhSeries(followKey);
        setFollowed(false);
      } else {
        await followEnhSeries({ key: followKey, title: detail.title, episodeCount: detail.episodes.length });
        setFollowed(true);
      }
    } finally { setFollowBusy(false); }
  }

  const seasons = useMemo(() => (detail ? groupBySeason(detail.episodes) : []), [detail]);
  const overview = detail ? (detail.overview || detail.doubanSummary || "") : "";
  const firstEpisode = detail?.episodes[0];
  const fallbackThumb = firstEpisode ? `/p/thumb/${encodeURIComponent(firstEpisode.videoId)}` : "";
  const heroImage = detail ? (detail.backdropUrl || detail.posterUrl || fallbackThumb) : "";
  const posterImage = detail ? (detail.posterUrl || fallbackThumb) : "";
  const palette = detail ? HERO_PALETTES[hashTitle(detail.title || "") % HERO_PALETTES.length] : HERO_PALETTES[0];

  if (error) {
    return <div className="enh-page enh-state"><h1>没有找到这部剧集</h1><p>{error}</p></div>;
  }
  if (!detail) {
    return <div className="enh-page enh-state">正在加载剧集…</div>;
  }

  return (
    <div className="enh-page">
      <section
        className="enh-hero enh-tv-hero-section"
        style={{ ["--enh-a" as string]: palette[0], ["--enh-b" as string]: palette[1] }}
      >
        <div
          className={`enh-hero__bg${heroImage ? "" : " enh-hero__bg--fallback"}`}
          style={heroImage ? { backgroundImage: `url("${heroImage}")` } : undefined}
        />
        <div className="enh-tv-watermark" aria-hidden="true">{(detail.title || "影").trim().slice(0, 1)}</div>
        <div className="enh-hero__inner enh-tv-hero">
          <div className="enh-tv-poster">
            <span className="enh-tv-poster__fallback">{(detail.title || "影").trim().slice(0, 1)}</span>
            {posterImage ? <img src={posterImage} alt="" onError={(event) => { event.currentTarget.style.display = "none"; }} /> : null}
          </div>
          <div className="enh-tv-hero__info">
          <div className="enh-hero__kicker">剧集 · 全 {detail.episodes.length} 集</div>
          <h1>{detail.title}</h1>
          <div className="enh-hero__meta">
            {detail.voteAverage > 0 && <span className="enh-score">★ {detail.voteAverage.toFixed(1)}</span>}
            {detail.doubanRating ? <span className="enh-score">豆瓣 {detail.doubanRating.toFixed(1)}</span> : null}
            {detail.year > 0 && <span>{detail.year}</span>}
            <span>{seasons.length} 季</span>
            {(detail.genres || []).map((g) => <span className="enh-tv-tag" key={g}>{g}</span>)}
          </div>
          {(detail.directors?.length || detail.actors?.length) ? (
            <div className="enh-tv-credits">
              {detail.directors && detail.directors.length > 0 ? <span>导演：{detail.directors.join(" / ")}</span> : null}
              {detail.actors && detail.actors.length > 0 ? <span>主演：{detail.actors.slice(0, 6).join(" / ")}</span> : null}
            </div>
          ) : null}
          {overview && <p className="enh-hero__overview">{overview}</p>}
          {detail.episodes[0] && (
            <div className="enh-hero__actions">
              <Link className="enh-btn enh-btn--primary" to={`/wall/play/${encodeURIComponent(detail.episodes[0].videoId)}`}>
                播放第 1 集
              </Link>
              <button type="button" className="enh-btn enh-btn--ghost" disabled={followBusy} onClick={() => void toggleFollow()}>
                {followed ? "已追更" : "追更"}
              </button>
              <Link className="enh-btn enh-btn--ghost" to="/wall">返回海报墙</Link>
            </div>
          )}
          </div>
        </div>
      </section>
      <div className="enh-body">
        {seasons.map(([season, episodes]) => (
          <section className="enh-season" key={season}>
            <h2>第 {season} 季</h2>
            <div className="enh-episodes">
              {episodes.map((ep, epIndex) => (
                <Link className="enh-episode" key={ep.videoId} to={`/wall/play/${encodeURIComponent(ep.videoId)}`}>
                  <span className="enh-episode__num">第 {ep.episode || epIndex + 1} 集</span>
                  <span className="enh-episode__main">
                    <strong>{ep.title || ep.videoTitle || ep.fileName}</strong>
                    <em>{ep.videoTitle || ep.fileName}</em>
                  </span>
                  <span className="enh-episode__side">
                    {ep.matchStatus === "pending" || ep.matchStatus === "failed" ? "待整理" : "已匹配"}
                  </span>
                </Link>
              ))}
            </div>
          </section>
        ))}
      </div>
    </div>
  );
}