import { useState } from "react";
import { Link } from "react-router";
import { searchPanSou, transferPanSou, type EnhPanSouItem } from "@/lib/enhApi";
import "@/styles/enh-wall.css";

export default function EnhSearchPage() {
  const [query, setQuery] = useState("");
  const [items, setItems] = useState<EnhPanSouItem[]>([]);
  const [total, setTotal] = useState(0);
  const [searched, setSearched] = useState(false);
  const [loading, setLoading] = useState(false);
  const [transferring, setTransferring] = useState<string | null>(null);
  const [message, setMessage] = useState("");

  async function search() {
    const q = query.trim();
    if (!q) return;
    setLoading(true);
    setMessage("");
    try {
      const res = await searchPanSou(q);
      setItems(res.items);
      setTotal(res.total);
      setSearched(true);
    } catch (err) {
      setMessage(err instanceof Error ? err.message : "搜索失败");
    } finally {
      setLoading(false);
    }
  }

  async function transfer(item: EnhPanSouItem) {
    setTransferring(item.url);
    setMessage("");
    try {
      const res = await transferPanSou({ url: item.url, password: item.password, title: item.note });
      setMessage(`已转存 ${res.savedCount} 项到「${res.folderPath}」${res.scanScheduled ? "，正在扫描入库，稍后可在海报墙看到" : ""}`);
    } catch (err) {
      setMessage(err instanceof Error ? err.message : "转存失败");
    } finally {
      setTransferring(null);
    }
  }

  return (
    <div className="enh-page">
      <div className="enh-body">
        <div className="enh-manage__head">
          <div>
            <h1>资源搜索</h1>
            <p>通过 PanSou 搜索夸克网盘资源，转存到「影库资源」后自动扫描入库</p>
          </div>
          <Link className="enh-btn enh-btn--ghost" to="/wall">返回海报墙</Link>
        </div>
        <div className="enh-search-bar">
          <input
            className="enh-input"
            placeholder="输入片名，例如：地球脉动"
            value={query}
            onChange={(event) => setQuery(event.target.value)}
            onKeyDown={(event) => { if (event.key === "Enter") void search(); }}
          />
          <button type="button" className="enh-btn enh-btn--primary" disabled={loading} onClick={() => void search()}>
            {loading ? "搜索中…" : "搜索"}
          </button>
        </div>
        {message && <div className="enh-error">{message}</div>}
        {searched && !loading && items.length === 0 && !message && (
          <div className="enh-empty"><strong>没有找到夸克资源</strong><span>换个关键词试试。</span></div>
        )}
        {items.length > 0 && (
          <>
            <div className="enh-search-count">找到 {total} 条结果 · 仅展示夸克网盘资源</div>
            <div className="enh-search-list">
              {items.map((item, index) => (
                <div className="enh-search-row" key={item.url + index}>
                  <div className="enh-search-main">
                    <div className="enh-search-note">{item.note || item.url}</div>
                    <div className="enh-search-meta">
                      <span>{item.source || "pansou"}</span>
                      {item.datetime && <span>{String(item.datetime).slice(0, 10)}</span>}
                      {item.password && <span className="enh-search-pwd">提取码 {item.password}</span>}
                    </div>
                  </div>
                  <div className="enh-search-actions">
                    <a className="enh-btn enh-btn--ghost enh-btn--sm" href={item.url} target="_blank" rel="noreferrer">查看</a>
                    <button type="button" className="enh-btn enh-btn--primary enh-btn--sm" disabled={transferring !== null} onClick={() => void transfer(item)}>
                      {transferring === item.url ? "转存中…" : "转存到网盘"}
                    </button>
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
