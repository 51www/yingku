import { useEffect, useState } from "react";
import { Link } from "react-router";
import { fetchEnhFollows, unfollowEnhSeries, type EnhFollowItem } from "@/lib/enhApi";
import "@/styles/enh-wall.css";

function followHref(key: string): string {
  if (key.startsWith("tmdb:")) return "/wall/tv/" + encodeURIComponent(key.slice(5));
  if (key.startsWith("video:")) return "/wall/series/" + encodeURIComponent(key.slice(6));
  return "/wall";
}

export default function EnhFollowPage() {
  const [items, setItems] = useState<EnhFollowItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [message, setMessage] = useState("");

  async function load() {
    try { setItems(await fetchEnhFollows()); } catch (err) { setMessage(err instanceof Error ? err.message : "加载失败"); } finally { setLoading(false); }
  }
  useEffect(() => { void load(); }, []);

  async function unfollow(key: string) {
    try {
      await unfollowEnhSeries(key);
      setItems((list) => list.filter((item) => item.key !== key));
    } catch (err) { setMessage(err instanceof Error ? err.message : "取消追更失败"); }
  }

  return (
    <div className="enh-page">
      <div className="enh-body">
        <div className="enh-manage__head">
          <div>
            <h1>我的追更</h1>
            <p>关注的剧集有新集入库时会在这里提示</p>
          </div>
          <Link className="enh-btn enh-btn--ghost" to="/wall">返回海报墙</Link>
        </div>
        {message && <div className="enh-error">{message}</div>}
        {loading ? <div className="enh-empty">正在加载追更列表…</div> : items.length === 0 ? (
          <div className="enh-empty"><strong>还没有追更剧集</strong><span>在剧集介绍页点「追更」，新集入库后即可在这里看到提醒。</span></div>
        ) : (
          <div className="enh-history-list">
            {items.map((item) => (
              <div className="enh-history-row" key={item.key}>
                <div className="enh-history-main">
                  <Link className="enh-history-title" to={followHref(item.key)}>{item.title || item.key}</Link>
                  <div className="enh-history-meta">
                    <span>当前共 {item.currentCount} 集</span>
                    <span>上次查看 {item.lastSeen} 集</span>
                    {item.newCount > 0 && <span className="enh-follow-new">新 {item.newCount} 集</span>}
                  </div>
                </div>
                <div className="enh-history-actions">
                  <Link className="enh-btn enh-btn--primary" to={followHref(item.key)}>{item.newCount > 0 ? "查看新集" : "查看剧集"}</Link>
                  <button type="button" className="enh-btn enh-btn--ghost" onClick={() => void unfollow(item.key)}>取消追更</button>
                </div>
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  );
}
