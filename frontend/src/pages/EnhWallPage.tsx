import { useEffect, useMemo, useState } from "react";
import { Link } from "react-router";
import { fetchEnhContinue, fetchEnhStatus, fetchEnhWall, type EnhContinueItem, type EnhWallItem } from "@/lib/enhApi";
import "@/styles/enh-wall.css";

const FILTERS: Array<{ value: string; label: string; isGenre?: boolean }> = [
  { value: "all", label: "全部" },
  { value: "movie", label: "电影" },
  { value: "tv", label: "剧集" },
  { value: "documentary", label: "纪录片", isGenre: true },
  { value: "animation", label: "动画", isGenre: true },
  { value: "variety", label: "综艺", isGenre: true },
  { value: "pending", label: "未匹配" },
];
const GENRES: Array<{ value: string; label: string }> = [
  { value: "", label: "题材不限" },
  { value: "scifi", label: "科幻 / 奇幻" },
  { value: "drama", label: "剧情" },
  { value: "comedy", label: "喜剧" },
  { value: "action", label: "动作 / 冒险" },
  { value: "romance", label: "爱情" },
  { value: "mystery", label: "悬疑 / 惊悚" },
  { value: "crime", label: "犯罪" },
  { value: "horror", label: "恐怖" },
  { value: "family", label: "家庭 / 儿童" },
  { value: "war", label: "历史 / 战争" },
  { value: "music", label: "音乐 / 歌舞" },
];

const SORTS: Array<{ value: string; label: string }> = [
  { value: "recent", label: "最近添加" },
  { value: "score", label: "评分最高" },
  { value: "year", label: "年份最新" },
  { value: "title", label: "标题排序" },
];

function cardTitle(item: EnhWallItem): string {
  return item.title || item.originalTitle || item.fileName || "未匹配文件";
}

function cardPoster(item: EnhWallItem): string {
  return item.posterUrl || item.thumbUrl || "";
}

function Placeholder({ title }: { title: string }) {
  return (
    <div className="enh-placeholder" aria-hidden="true">
      <span>{title.trim().slice(0, 1) || "?"}</span>
    </div>
  );
}

export default function EnhWallPage() {
  const [enabled, setEnabled] = useState<boolean | null>(null);
  const [items, setItems] = useState<EnhWallItem[]>([]);
  const [total, setTotal] = useState(0);
  const [continueItems, setContinueItems] = useState<EnhContinueItem[]>([]);
  const [filter, setFilter] = useState("all");
  const [genre, setGenre] = useState("");
  const [sort, setSort] = useState("recent");
  const [query, setQuery] = useState("");
  const [page, setPage] = useState(1);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let active = true;
    fetchEnhStatus()
      .then((status) => {
        if (active) setEnabled(status.enabled);
      })
      .catch((err: unknown) => {
        if (active) {
          setEnabled(false);
          setError(err instanceof Error ? err.message : "增强服务不可用");
        }
      });
    return () => {
      active = false;
    };
  }, []);

  useEffect(() => {
    if (!enabled) return;
    let active = true;
    setLoading(true);
    setError(null);
    void fetchEnhContinue().then((list) => { if (active) setContinueItems(list); }).catch(() => undefined);
    const activeFilter = FILTERS.find((item) => item.value === filter);
    const requestType = activeFilter?.isGenre ? "all" : filter;
    const requestGenre = activeFilter?.isGenre ? activeFilter.value : genre;
    fetchEnhWall({ page, size: 50, type: requestType, genre: requestGenre || undefined, sort, q: query.trim() || undefined })
      .then((res) => {
        if (!active) return;
        setItems(res.items);
        setTotal(res.total);
      })
      .catch((err: unknown) => {
        if (active) setError(err instanceof Error ? err.message : "加载失败");
      })
      .finally(() => {
        if (active) setLoading(false);
      });
    return () => {
      active = false;
    };
  }, [enabled, page, filter, genre, sort, query]);

  const hero = useMemo(() => items[0] ?? null, [items]);
  const heroBackdrop = hero ? (hero.backdropUrl || hero.posterUrl || hero.thumbUrl || "") : "";

  if (enabled === null) {
    return <div className="enh-page enh-state">正在打开影库…</div>;
  }
  if (!enabled) {
    return (
      <div className="enh-page enh-state">
        <h1>影库增强未开启</h1>
        <p>{error ?? "请在配置文件的 enhance.enabled 开启后重启服务。"}</p>
      </div>
    );
  }

  return (
    <div className="enh-page">
      {hero && (
        <section className="enh-hero">
          <div
            className="enh-hero__bg"
            style={{ backgroundImage: heroBackdrop ? `url("${heroBackdrop}")` : undefined }}
          />
          <div className="enh-hero__inner">
            <div className="enh-hero__kicker">{hero.mediaType === "tv" ? "本周精选 · 剧集" : "本周精选 · 电影"}</div>
            <h1>{cardTitle(hero)}</h1>
            <div className="enh-hero__meta">
              {hero.voteAverage > 0 && <span className="enh-score">★ {hero.voteAverage.toFixed(1)}</span>}
              {hero.year > 0 && <span>{hero.year}</span>}
              {hero.mediaType !== "unknown" && <span>{hero.mediaType === "tv" ? "剧集" : "电影"}</span>}
              {hero.mediaType === "tv" && hero.season > 0 && (
                <span>S0{hero.season}E{String(hero.episode || 0).padStart(2, "0")}</span>
              )}
            </div>
            {hero.overview && <p className="enh-hero__overview">{hero.overview}</p>}
            <div className="enh-hero__actions">
              <Link
                className="enh-btn enh-btn--primary"
                to={hero.mediaType === "tv"
                  ? (hero.tmdbId > 0 ? `/wall/tv/${hero.tmdbId}` : `/wall/series/${encodeURIComponent(hero.videoId)}`)
                  : `/wall/play/${encodeURIComponent(hero.videoId)}`}
              >
                {hero.mediaType === "tv" ? "查看选集" : "立即播放"}
              </Link>
              <Link
                className="enh-btn enh-btn--ghost"
                to={hero.mediaType === "tv"
                  ? (hero.tmdbId > 0 ? `/wall/tv/${hero.tmdbId}` : `/wall/series/${encodeURIComponent(hero.videoId)}`)
                  : `/wall/play/${encodeURIComponent(hero.videoId)}`}
              >
                查看详情
              </Link>
            </div>
          </div>
        </section>
      )}

      <div className="enh-body">
        {continueItems.length > 0 && (
          <section className="enh-continue">
            <h2>继续观看</h2>
            <div className="enh-continue__row">
              {continueItems.map((item) => (
                <Link className="enh-cw-card" key={item.videoId} to={`/wall/play/${encodeURIComponent(item.videoId)}`}>
                  <div className="enh-cw-card__thumb">
                    <span className="enh-cw-card__fallback">{item.title?.trim().slice(0, 1) || "影"}</span>
                    <img
                      src={item.backdropUrl || item.posterUrl || `/p/thumb/${encodeURIComponent(item.videoId)}`}
                      alt=""
                      loading="lazy"
                      onError={(event) => { event.currentTarget.style.display = "none"; }}
                    />
                    <span className="enh-cw-card__ep">
                      {item.mediaType === "tv" && item.season > 0 ? `S${String(item.season).padStart(2, "0")}E${String(item.episode || 0).padStart(2, "0")}` : "电影"}
                    </span>
                    <div className="enh-cw-card__bar"><i style={{ width: `${Math.round(item.progress * 100)}%` }} /></div>
                  </div>
                  <div className="enh-cw-card__title">{item.title}</div>
                  <div className="enh-cw-card__meta">已看 {Math.round(item.progress * 100)}%</div>
                </Link>
              ))}
            </div>
          </section>
        )}
        <div className="enh-toolbar">
          <div className="enh-chips" role="group" aria-label="类型筛选">
            {FILTERS.map((item) => (
              <button
                key={item.value}
                type="button"
                className={`enh-chip${filter === item.value ? " is-active" : ""}`}
                aria-pressed={filter === item.value}
                onClick={() => { setFilter(item.value); setGenre(""); setPage(1); }}
              >
                {item.label}
              </button>
            ))}
          </div>
          <select
            className="enh-select"
            aria-label="题材筛选"
            value={genre}
            onChange={(event) => {
              const value = event.target.value;
              const active = FILTERS.find((item) => item.value === filter);
              if (active?.isGenre) setFilter("all");
              setGenre(value);
              setPage(1);
            }}
          >
            {GENRES.map((item) => (
              <option key={item.value} value={item.value}>{item.label}</option>
            ))}
          </select>
          <select
            className="enh-select"
            aria-label="排序"
            value={sort}
            onChange={(event) => { setSort(event.target.value); setPage(1); }}
          >
            {SORTS.map((item) => (
              <option key={item.value} value={item.value}>{item.label}</option>
            ))}
          </select>
          <input
            className="enh-input"
            type="search"
            placeholder="搜索片名…"
            value={query}
            onChange={(event) => { setQuery(event.target.value); setPage(1); }}
            aria-label="搜索片名"
          />
          <Link className="enh-btn enh-btn--ghost enh-history-link" to="/wall/folders">文件目录</Link>
          <Link className="enh-btn enh-btn--ghost enh-history-link" to="/wall/discover">发现</Link>
          <Link className="enh-btn enh-btn--ghost enh-history-link" to="/wall/follow">追更</Link>
          <Link className="enh-btn enh-btn--ghost enh-history-link" to="/wall/search">资源搜索</Link>
          <Link className="enh-btn enh-btn--ghost enh-history-link" to="/wall/history">观看历史</Link>
          <span className="enh-count">共 {total} 部</span>
        </div>

        {error && <div className="enh-error">{error}</div>}

        {items.length === 0 && !loading ? (
          <div className="enh-empty">
            <strong>这里还没有影片</strong>
            <span>添加网盘并完成扫描后，匹配到的影片会出现在这里。</span>
          </div>
        ) : (
          <div className="enh-grid">
            {items.map((item) => {
              const poster = cardPoster(item);
              const title = cardTitle(item);
              const href = item.mediaType === "tv"
                ? (item.tmdbId > 0 ? `/wall/tv/${item.tmdbId}` : `/wall/series/${encodeURIComponent(item.videoId)}`)
                : `/wall/play/${encodeURIComponent(item.videoId)}`;
              return (
                <Link className="enh-card" key={item.videoId} to={href}>
                  <div className="enh-card__poster">
                    {poster ? (
                      <img
                        src={poster}
                        alt=""
                        loading="lazy"
                        onError={(event) => { event.currentTarget.style.display = "none"; }}
                      />
                    ) : (
                      <Placeholder title={title} />
                    )}
                    <span className="enh-card__type">{item.mediaType === "tv" ? "剧集" : item.mediaType === "movie" ? "电影" : "待匹配"}</span>
                    {item.voteAverage > 0 && <span className="enh-card__score">★ {item.voteAverage.toFixed(1)}</span>}
                    <div className="enh-card__shade">
                      {item.overview && <p>{item.overview}</p>}
                      <span className="enh-card__cta">查看详情</span>
                    </div>
                  </div>
                  <div className="enh-card__title">{title}</div>
                  <div className="enh-card__sub">
                    {item.year > 0 && <span>{item.year}</span>}
                    {item.mediaType === "tv" && item.episodeCount > 1 && <span>共 {item.episodeCount} 集</span>}
                    {item.matchStatus === "pending" || item.matchStatus === "failed" ? (
                      <span className="enh-card__warn">待整理</span>
                    ) : item.voteAverage > 0 ? (
                      <span className="enh-card__gold">{item.voteAverage.toFixed(1)}</span>
                    ) : null}
                  </div>
                </Link>
              );
            })}
          </div>
        )}

        {total > items.length && (
          <div className="enh-more">
            <button type="button" className="enh-btn enh-btn--ghost" disabled={loading} onClick={() => setPage((p) => p + 1)}>
              {loading ? "加载中…" : "加载更多"}
            </button>
          </div>
        )}
      </div>
    </div>
  );
}