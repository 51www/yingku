import { useEffect, useRef, useState } from "react";
import { Link } from "react-router";
import { fetchEnhDiscover, type EnhDiscoverItem } from "@/lib/enhApi";
import placeholderPoster from "@/assets/placeholder-poster.svg";
import { EnhSmartImage } from "@/components/EnhSmartImage";
import "@/styles/enh-wall.css";

const CATEGORIES: Array<{ id: string; label: string }> = [
  { id: "movie_hot", label: "本周热门电影" },
  { id: "movie_showing", label: "正在上映" },
  { id: "movie_weekly", label: "一周口碑电影" },
  { id: "movie_top250", label: "Top 250" },
  { id: "tv_hot", label: "近期热门剧集" },
  { id: "tv_cn", label: "华语口碑剧集" },
  { id: "tv_global", label: "全球口碑剧集" },
];

export default function EnhDiscoverPage() {
  const [category, setCategory] = useState("movie_hot");
  const [items, setItems] = useState<EnhDiscoverItem[]>([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(true);
  const [loadingMore, setLoadingMore] = useState(false);
  const [exhausted, setExhausted] = useState(false);
  const [error, setError] = useState("");
  const requestSeq = useRef(0);

  useEffect(() => {
    const seq = ++requestSeq.current;
    let active = true;
    setLoading(true);
    setLoadingMore(false);
    setExhausted(false);
    setError("");
    setItems([]);
    setTotal(0);
    fetchEnhDiscover(category, 0)
      .then((res) => {
        if (!active || seq !== requestSeq.current) return;
        setItems(res.items);
        setTotal(res.total);
        if (res.items.length === 0) setExhausted(true);
      })
      .catch((err: unknown) => {
        if (active && seq === requestSeq.current) setError(err instanceof Error ? err.message : "加载失败");
      })
      .finally(() => { if (active && seq === requestSeq.current) setLoading(false); });
    return () => { active = false; };
  }, [category]);

  async function loadMore() {
    if (loading || loadingMore || exhausted || items.length >= total) return;
    const seq = requestSeq.current;
    setLoadingMore(true);
    setError("");
    try {
      const res = await fetchEnhDiscover(category, items.length);
      if (seq !== requestSeq.current) return;
      if (res.items.length === 0) {
        setExhausted(true);
        return;
      }
      setItems((prev) => {
        const seen = new Set(prev.map((item) => item.id));
        return [...prev, ...res.items.filter((item) => !seen.has(item.id))];
      });
      setTotal(res.total);
      if (res.items.length < 20) setExhausted(true);
    } catch (err: unknown) {
      if (seq === requestSeq.current) setError(err instanceof Error ? err.message : "加载更多失败");
    } finally {
      if (seq === requestSeq.current) setLoadingMore(false);
    }
  }

  const canLoadMore = !exhausted && items.length > 0 && items.length < total;

  return (
    <div className="enh-page">
      <div className="enh-body">
        <div className="enh-manage__head">
          <div>
            <h1>豆瓣发现</h1>
            <p>浏览豆瓣热门榜单 · 找到想看的影片后可直接搜索夸克资源</p>
          </div>
          <Link className="enh-btn enh-btn--ghost" to="/wall">返回海报墙</Link>
        </div>
        <div className="enh-chips enh-disc-tabs" role="group" aria-label="榜单分类">
          {CATEGORIES.map((item) => (
            <button key={item.id} type="button" className={`enh-chip${category === item.id ? " is-active" : ""}`} onClick={() => setCategory(item.id)}>
              {item.label}
            </button>
          ))}
        </div>
        {error && <div className="enh-error">{error}</div>}
        {loading ? (
          <div className="enh-empty">正在加载榜单…</div>
        ) : items.length === 0 ? (
          <div className="enh-empty"><strong>暂无榜单数据</strong></div>
        ) : (
          <>
            <div className="enh-search-count">已加载 {items.length} / 共 {total} 条</div>
            <div className="enh-disc-grid">
              {items.map((item) => (
                <div className="enh-disc-card" key={item.id}>
                  <div className="enh-disc-poster">
                    <EnhSmartImage sources={[item.posterUrl]} fallback={placeholderPoster} alt="" />
                    {item.rating > 0 && <span className="enh-disc-rating">★ {item.rating.toFixed(1)}</span>}
                  </div>
                  <div className="enh-disc-title" title={item.title}>{item.title}</div>
                  <div className="enh-disc-meta">{[item.year, item.type === "tv" ? "剧集" : "电影"].filter(Boolean).join(" · ")}</div>
                  <div className="enh-disc-actions">
                    <Link className="enh-btn enh-btn--primary enh-btn--sm" to={`/wall/search?q=${encodeURIComponent(item.title)}`}>找资源</Link>
                    <a className="enh-btn enh-btn--ghost enh-btn--sm" href={`https://movie.douban.com/subject/${item.id}/`} target="_blank" rel="noreferrer">豆瓣</a>
                  </div>
                </div>
              ))}
            </div>
            <div className="enh-more">
              {canLoadMore ? (
                <button type="button" className="enh-btn enh-btn--ghost" disabled={loadingMore} onClick={() => void loadMore()}>
                  {loadingMore ? "正在加载…" : "加载更多"}
                </button>
              ) : (
                <span className="enh-disc-end">已显示全部 {items.length} 条</span>
              )}
            </div>
          </>
        )}
      </div>
    </div>
  );
}
