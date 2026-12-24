import { useEffect, useState } from "react";
import {
  bindEnhMedia,
  fetchEnhPending,
  fetchEnhSettings,
  scrapeEnhBatch,
  searchTMDB,
  updateEnhSettings,
  type EnhCandidate,
  type EnhPendingItem,
  type EnhSettings,
} from "@/lib/enhApi";
import "@/styles/enh-wall.css";

export default function EnhManagePage() {
  const [pending, setPending] = useState<EnhPendingItem[]>([]);
  const [settings, setSettings] = useState<EnhSettings | null>(null);
  const [message, setMessage] = useState("");
  const [busy, setBusy] = useState(false);
  const [active, setActive] = useState<EnhPendingItem | null>(null);
  const [query, setQuery] = useState("");
  const [searchYear, setSearchYear] = useState("");
  const [searchType, setSearchType] = useState("all");
  const [candidates, setCandidates] = useState<EnhCandidate[]>([]);
  const [tmdbKey, setTmdbKey] = useState("");
  const [tmdbApiBase, setTmdbApiBase] = useState("https://api.themoviedb.org");
  const [logvarUrl, setLogvarUrl] = useState("");
  const [logvarToken, setLogvarToken] = useState("");
  const [pansouUrl, setPansouUrl] = useState("");
  const [pansouSharecode, setPansouSharecode] = useState("");
  const [pansouTargetDir, setPansouTargetDir] = useState("影库资源");

  async function loadPending() {
    try {
      setPending(await fetchEnhPending());
    } catch (err) {
      setMessage(err instanceof Error ? err.message : "加载待整理失败");
    }
  }

  useEffect(() => {
    void loadPending();
    fetchEnhSettings()
      .then((data) => {
        setSettings(data);
        setTmdbApiBase(data.tmdbApiBase || "https://api.themoviedb.org");
        setLogvarUrl(data.logvarBaseUrl);
        setPansouUrl(data.pansouBaseUrl || "");
        setPansouSharecode(data.pansouSharecode || "");
        setPansouTargetDir(data.pansouTargetDir || "影库资源");
      })
      .catch((err: unknown) => setMessage(err instanceof Error ? err.message : "加载设置失败"));
  }, []);

  async function runSearch(q: string) {
    if (!q.trim()) return;
    setBusy(true);
    try {
      const y = Number(searchYear);
      setCandidates(await searchTMDB(q.trim(), { year: Number.isFinite(y) && y > 0 ? y : undefined, type: searchType }));
    } catch (err) {
      setMessage(err instanceof Error ? err.message : "搜索失败");
    } finally {
      setBusy(false);
    }
  }

  function openBind(item: EnhPendingItem) {
    setActive(item);
    const initial = (item.videoTitle || item.fileName || "").replace(/\.(mkv|mp4|avi|mov|webm)$/i, "").replace(/[._]/g, " ");
    setQuery(initial);
    setCandidates([]);
    void runSearch(initial);
  }

  async function choose(candidate: EnhCandidate) {
    if (!active) return;
    setBusy(true);
    try {
      await bindEnhMedia(active.videoId, {
        tmdbId: candidate.tmdbId,
        mediaType: candidate.mediaType,
        season: candidate.mediaType === "tv" ? 1 : 0,
        episode: candidate.mediaType === "tv" ? 1 : 0,
      });
      setMessage(`已绑定《${candidate.title}》`);
      setActive(null);
      await loadPending();
    } catch (err) {
      setMessage(err instanceof Error ? err.message : "绑定失败");
    } finally {
      setBusy(false);
    }
  }

  async function runScrape(scope: "pending" | "all" = "pending") {
    setBusy(true);
    try {
      const res = await scrapeEnhBatch(scope, 200);
      const prefix = scope === "all" ? "重新刮削完成" : "刮削完成";
      setMessage(`${prefix}：匹配 ${res.matched} · 待确认 ${res.pending} · 失败 ${res.failed}`);
      await loadPending();
    } catch (err) {
      setMessage(err instanceof Error ? err.message : "刮削失败");
    } finally {
      setBusy(false);
    }
  }

  async function saveSettings() {
    setBusy(true);
    try {
      const payload: Partial<EnhSettings> = {
        logvarBaseUrl: logvarUrl.trim(),
        pansouBaseUrl: pansouUrl.trim(),
        pansouSharecode: pansouSharecode.trim(),
        pansouTargetDir: pansouTargetDir.trim() || "影库资源",
      };
      if (tmdbKey.trim()) payload.tmdbApiKey = tmdbKey.trim();
      payload.tmdbApiBase = tmdbApiBase.trim() || "https://api.themoviedb.org";
      if (logvarToken.trim()) payload.logvarToken = logvarToken.trim();
      const updated = await updateEnhSettings(payload);
      setSettings(updated);
      setTmdbKey("");
      setLogvarToken("");
      setMessage("设置已保存");
    } catch (err) {
      setMessage(err instanceof Error ? err.message : "保存失败");
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="enh-page">
      <div className="enh-body">
        <div className="enh-manage__head">
          <div>
            <h1>设置与整理</h1>
            <p>个人影库 · 只保留必要的管理项</p>
          </div>
          <div style={{ display: "flex", gap: 8 }}>
            <button type="button" className="enh-btn enh-btn--ghost" disabled={busy} onClick={() => void runScrape("all")}>
              {busy ? "处理中…" : "重新刮削全部"}
            </button>
            <button type="button" className="enh-btn enh-btn--primary" disabled={busy} onClick={() => void runScrape("pending")}>
              {busy ? "处理中…" : "刮削待整理"}
            </button>
          </div>
        </div>

        {message && <div className="enh-error">{message}</div>}

        <div className="enh-manage">
          <section className="enh-panel">
            <h2>待整理 <span>{pending.length}</span></h2>
            {pending.length === 0 ? (
              <div className="enh-empty"><strong>全部整理完毕</strong></div>
            ) : (
              pending.map((item) => (
                <div className="enh-pending" key={item.videoId}>
                  <div>
                    <div className="enh-pending__name">{item.videoTitle || item.fileName}</div>
                    <div className="enh-pending__file">{item.fileName}</div>
                    <div className="enh-pending__meta">
                      {item.matchStatus === "failed" ? "匹配失败" : "低置信度"} · {Math.round((item.matchScore || 0) * 100)}%
                    </div>
                  </div>
                  <button type="button" className="enh-btn enh-btn--ghost" onClick={() => openBind(item)}>搜索匹配</button>
                </div>
              ))
            )}
          </section>

          <aside>
            <section className="enh-panel">
              <h2>刮削与弹幕</h2>
              <label className="enh-field">
                <span>TMDB API Key（可选，留空则仅用豆瓣刮削）{settings?.tmdbApiKeySet ? "（已设置）" : ""}</span>
                <input
                  type="password"
                  className="enh-input"
                  placeholder={settings?.tmdbApiKeySet ? "留空保持不变" : "留空即仅用豆瓣，无需 TMDB"}
                  value={tmdbKey}
                  onChange={(event) => setTmdbKey(event.target.value)}
                />
              </label>
              <label className="enh-field">
                <span>TMDB API 地址（服务器无法直连时可填镜像/反代）</span>
                <input
                  className="enh-input"
                  placeholder="https://api.themoviedb.org"
                  value={tmdbApiBase}
                  onChange={(event) => setTmdbApiBase(event.target.value)}
                />
              </label>
              <label className="enh-field">
                <span>LogVar 地址</span>
                <input
                  className="enh-input"
                  placeholder="https://..."
                  value={logvarUrl}
                  onChange={(event) => setLogvarUrl(event.target.value)}
                />
              </label>
              <label className="enh-field">
                <span>LogVar Token {settings?.logvarTokenSet ? "（已设置）" : ""}</span>
                <input
                  type="password"
                  className="enh-input"
                  placeholder={settings?.logvarTokenSet ? "留空保持不变" : "Token"}
                  value={logvarToken}
                  onChange={(event) => setLogvarToken(event.target.value)}
                />
              </label>
              <div className="enh-field"><span>PanSou 地址</span><input className="enh-input" placeholder="https://pansou.example.com" value={pansouUrl} onChange={(event) => setPansouUrl(event.target.value)} /></div>
              <div className="enh-field"><span>PanSou Sharecode</span><input className="enh-input" placeholder="sharecode" value={pansouSharecode} onChange={(event) => setPansouSharecode(event.target.value)} /></div>
              <div className="enh-field"><span>转存目标目录</span><input className="enh-input" placeholder="影库资源" value={pansouTargetDir} onChange={(event) => setPansouTargetDir(event.target.value)} /></div>
              <button type="button" className="enh-btn enh-btn--primary" disabled={busy} onClick={() => void saveSettings()}>
                保存设置
              </button>
            </section>
          </aside>
        </div>

        {active && (
          <div className="enh-modal" role="dialog" aria-modal="true" aria-label="搜索匹配">
            <div className="enh-modal__panel">
              <h2>搜索匹配</h2>
              <div className="enh-modal__file">{active.fileName}</div>
              <div className="enh-modal__search">
                <input
                  className="enh-input"
                  placeholder="片名 / IMDb tt... / TMDB ID"
                  value={query}
                  onChange={(event) => setQuery(event.target.value)}
                  onKeyDown={(event) => { if (event.key === "Enter") void runSearch(query); }}
                />
                <button type="button" className="enh-btn enh-btn--ghost" onClick={() => void runSearch(query)}>搜索</button>
              </div>
              <div className="enh-modal__filters">
                <div className="enh-modal__seg">
                  {[["all", "全部"], ["movie", "电影"], ["tv", "剧集"]].map(([value, label]) => (
                    <button key={value} type="button" className={searchType === value ? "is-active" : ""} onClick={() => setSearchType(value)}>{label}</button>
                  ))}
                </div>
                <input
                  className="enh-input enh-modal__year"
                  placeholder="年份"
                  inputMode="numeric"
                  value={searchYear}
                  onChange={(event) => setSearchYear(event.target.value.replace(/\D/g, "").slice(0, 4))}
                />
              </div>
              {candidates.map((candidate) => (
                <button type="button" className="enh-candidate" key={`${candidate.mediaType}-${candidate.tmdbId}`} onClick={() => void choose(candidate)}>
                  <div className="enh-candidate__poster">
                    {candidate.posterUrl ? <img src={candidate.posterUrl} alt="" /> : null}
                  </div>
                  <div>
                    <div className="enh-candidate__title">{candidate.title}</div>
                    <div className="enh-candidate__sub">
                      {candidate.year} · {candidate.mediaType === "tv" ? "剧集" : "电影"} · ★ {candidate.voteAverage.toFixed(1)}
                    </div>
                  </div>
                </button>
              ))}
              <div className="enh-modal__actions">
                <button type="button" className="enh-btn enh-btn--ghost" onClick={() => setActive(null)}>取消</button>
              </div>
            </div>
          </div>
        )}
      </div>
    </div>
  );
}