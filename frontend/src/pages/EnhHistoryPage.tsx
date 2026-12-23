import { useEffect, useState } from "react";
import { Link } from "react-router";
import { clearEnhHistory, deleteEnhHistory, fetchEnhHistory, type EnhContinueItem } from "@/lib/enhApi";
import "@/styles/enh-wall.css";

function formatClock(seconds: number): string {
  if (!Number.isFinite(seconds) || seconds <= 0) return "00:00";
  const total = Math.floor(seconds);
  const m = Math.floor(total / 60);
  const s = total % 60;
  return `${String(m).padStart(2, "0")}:${String(s).padStart(2, "0")}`;
}

function formatDate(ms: number): string {
  if (!ms) return "";
  try { return new Date(ms).toLocaleString("zh-CN", { month: "2-digit", day: "2-digit", hour: "2-digit", minute: "2-digit" }); } catch { return ""; }
}

export default function EnhHistoryPage() {
  const [items, setItems] = useState<EnhContinueItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [message, setMessage] = useState("");

  async function load() {
    try {
      setItems(await fetchEnhHistory());
    } catch (err) {
      setMessage(err instanceof Error ? err.message : "加载失败");
    } finally {
      setLoading(false);
    }
  }
  useEffect(() => { void load(); }, []);

  async function removeOne(videoId: string) {
    try {
      await deleteEnhHistory(videoId);
      setItems((list) => list.filter((item) => item.videoId !== videoId));
    } catch (err) {
      setMessage(err instanceof Error ? err.message : "删除失败");
    }
  }
  async function clearAll() {
    try {
      await clearEnhHistory();
      setItems([]);
    } catch (err) {
      setMessage(err instanceof Error ? err.message : "清空失败");
    }
  }

  return (
    <div className="enh-page">
      <div className="enh-body">
        <div className="enh-manage__head">
          <div>
            <h1>观看历史</h1>
            <p>按最近观看排序 · 共 {items.length} 条记录</p>
          </div>
          <div style={{ display: "flex", gap: 8 }}>
            <Link className="enh-btn enh-btn--ghost" to="/wall">返回海报墙</Link>
            {items.length > 0 && (
              <button type="button" className="enh-btn enh-btn--ghost" onClick={() => void clearAll()}>清空历史</button>
            )}
          </div>
        </div>
        {message && <div className="enh-error">{message}</div>}
        {loading ? (
          <div className="enh-empty">正在加载观看历史…</div>
        ) : items.length === 0 ? (
          <div className="enh-empty">
            <strong>还没有观看记录</strong>
            <span>播放影片后会自动记录进度，可从历史页继续观看。</span>
          </div>
        ) : (
          <div className="enh-history-list">
            {items.map((item) => {
              const pct = Math.round((item.progress || 0) * 100);
              const epLabel = item.mediaType === "tv" && item.season > 0
                ? `S${String(item.season).padStart(2, "0")}E${String(item.episode || 0).padStart(2, "0")}`
                : "电影";
              return (
                <div className="enh-history-row" key={item.videoId}>
                  <Link className="enh-history-thumb" to={`/wall/play/${encodeURIComponent(item.videoId)}`}>
                    <span className="enh-history-fallback">{item.title?.trim().slice(0, 1) || "影"}</span>
                    <img
                      src={item.backdropUrl || item.posterUrl || `/p/thumb/${encodeURIComponent(item.videoId)}`}
                      alt=""
                      loading="lazy"
                      onError={(event) => { event.currentTarget.style.display = "none"; }}
                    />
                    <span className="enh-history-progress"><i style={{ width: `${pct}%` }} /></span>
                  </Link>
                  <div className="enh-history-main">
                    <Link className="enh-history-title" to={`/wall/play/${encodeURIComponent(item.videoId)}`}>{item.title || "未命名视频"}</Link>
                    <div className="enh-history-meta">
                      <span>{epLabel}</span>
                      <span>{formatClock(item.positionS)} / {formatClock(item.durationS)}</span>
                      <span>{pct}%</span>
                      <span>{formatDate(item.updatedAt)}</span>
                    </div>
                  </div>
                  <div className="enh-history-actions">
                    <Link className="enh-btn enh-btn--primary" to={`/wall/play/${encodeURIComponent(item.videoId)}`}>继续播放</Link>
                    <button type="button" className="enh-btn enh-btn--ghost" onClick={() => void removeOne(item.videoId)}>删除</button>
                  </div>
                </div>
              );
            })}
          </div>
        )}
      </div>
    </div>
  );
}