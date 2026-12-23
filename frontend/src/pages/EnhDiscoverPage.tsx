import { useEffect, useState } from "react";
import { Link } from "react-router";
import { fetchEnhDiscover, type EnhDiscoverItem } from "@/lib/enhApi";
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
  const [error, setError] = useState("");

  useEffect(() => {
    let active = true;
    setLoading(true);
    setError("");
    fetchEnhDiscover(category)
      .then((res) => {
        if (!active) return;
        setItems(res.items);
        setTotal(res.total);
      })
      .catch((err: unknown) => { if (active) setError(err instanceof Error ? err.message : "加载失败"); })
      .finally(() => { if (active) setLoading(false); });
    return () => { active = false; };
  }, [category]);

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
            <div className="enh-search-count">共 {total} 条</div>
            <div className="enh-disc-grid">
              {items.map((item) => (
                <div className="enh-disc-card" key={item.id}>
                  <div className="enh-disc-poster">
                    <span className="enh-disc-fallback">{(item.title || "影").slice(0, 1)}</span>
                    {item.posterUrl ? <img src={item.posterUrl} alt="" loading="lazy" onError={(event) => { event.currentTarget.style.display = "none"; }} /> : null}
                    {item.rating > 0 && <span className="enh-disc-rating">★ {item.rating.toFixed(1)}</span>}
                  </div>
                  <div className="enh-disc-title" title={item.title}>{item.title}</div>
                  <div className="enh-disc-meta">{[item.year, item.type === "tv" ? "剧集" : "电影"].filter(Boolean).join(" · ")}</div>
                  <div className="enh-disc-actions">
                    <Link className="enh-btn enh-btn--primary enh-btn--sm" to={`/wall/search?q=${encodeURIComponent(item.title)}`}>搜夸克资源</Link>
                    <a className="enh-btn enh-btn--ghost enh-btn--sm" href={`https://movie.douban.com/subject/${item.id}/`} target="_blank" rel="noreferrer">豆瓣</a>
                  </div>
                </div>
              ))}
            </div>
          </>
        )}
      </div>
    </div>
  );
}
