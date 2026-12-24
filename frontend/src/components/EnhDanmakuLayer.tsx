import { useEffect, useRef, useState } from "react";
import {
  bindEnhDanmaku,
  fetchEnhDanmaku,
  searchEnhDanmaku,
  type EnhDanmakuItem,
  type EnhDanmakuSearchItem,
} from "@/lib/enhApi";

type ArtLike = { video: HTMLVideoElement };
type Kind = "roll" | "top" | "bottom";
type ActiveItem = {
  item: EnhDanmakuItem;
  kind: Kind;
  width: number;
  born: number;
  duration: number;
  lane: number;
  fontSize: number;
  laneHeight: number;
};

const SIZE_OPTIONS = [0.82, 1, 1.22];
const SPEED_OPTIONS = [0.78, 1, 1.35];
const LINES_OPTIONS = [4, 6, 10];
const REGION_OPTIONS = [0.25, 0.5, 1];
const MAX_ON_SCREEN = 24;

function lowerBound(items: EnhDanmakuItem[], time: number): number {
  let lo = 0;
  let hi = items.length;
  while (lo < hi) {
    const mid = (lo + hi) >> 1;
    if (items[mid].time <= time) lo = mid + 1;
    else hi = mid;
  }
  return lo;
}

export function EnhDanmakuLayer({ videoId, art, title }: { videoId?: string; art: ArtLike | null; title?: string }) {
  const canvasRef = useRef<HTMLCanvasElement | null>(null);
  const itemsRef = useRef<EnhDanmakuItem[]>([]);
  const activeRef = useRef<ActiveItem[]>([]);
  const cursorRef = useRef(0);
  const lastTimeRef = useRef(-1);
  const laneCursorRef = useRef(0);
  const topCursorRef = useRef(0);
  const bottomCursorRef = useRef(0);
  const [enabled, setEnabled] = useState(true);
  const enabledRef = useRef(true);
  const [bound, setBound] = useState(false);
  const [ready, setReady] = useState(false);
  const [panelOpen, setPanelOpen] = useState(false);
  const [query, setQuery] = useState(title || "");
  const [candidates, setCandidates] = useState<EnhDanmakuSearchItem[]>([]);
  const [searching, setSearching] = useState(false);
  const [source, setSource] = useState<{ animeTitle: string; episodeTitle: string; episodeId: string } | null>(null);
  const [message, setMessage] = useState("");
  const [opacity, setOpacity] = useState(90);
  const [sizeIdx, setSizeIdx] = useState(1);
  const [speedIdx, setSpeedIdx] = useState(1);
  const [linesIdx, setLinesIdx] = useState(1);
  const [regionIdx, setRegionIdx] = useState(1);
  const [keyword, setKeyword] = useState("");
  const settingsRef = useRef({ opacity: 0.9, size: 1, speed: 1, lines: 6, region: 0.5, blocked: [] as string[] });

  useEffect(() => {
    settingsRef.current = {
      opacity: opacity / 100,
      size: SIZE_OPTIONS[sizeIdx],
      speed: SPEED_OPTIONS[speedIdx],
      lines: LINES_OPTIONS[linesIdx],
      region: REGION_OPTIONS[regionIdx],
      blocked: keyword.split(/[,\s，]+/).map((s) => s.trim().toLowerCase()).filter(Boolean),
    };
  }, [opacity, sizeIdx, speedIdx, linesIdx, regionIdx, keyword]);

  useEffect(() => {
    try {
      const raw = localStorage.getItem("enh-danmaku-settings");
      if (!raw) return;
      const saved = JSON.parse(raw) as Record<string, unknown>;
      if (typeof saved.opacity === "number") setOpacity(saved.opacity);
      if (typeof saved.sizeIdx === "number") setSizeIdx(saved.sizeIdx);
      if (typeof saved.speedIdx === "number") setSpeedIdx(saved.speedIdx);
      if (typeof saved.linesIdx === "number") setLinesIdx(saved.linesIdx);
      if (typeof saved.regionIdx === "number") setRegionIdx(saved.regionIdx);
      if (typeof saved.keyword === "string") setKeyword(saved.keyword);
    } catch { /* ignore */ }
  }, []);
  useEffect(() => {
    try {
      localStorage.setItem("enh-danmaku-settings", JSON.stringify({ opacity, sizeIdx, speedIdx, linesIdx, regionIdx, keyword }));
    } catch { /* ignore */ }
  }, [opacity, sizeIdx, speedIdx, linesIdx, regionIdx, keyword]);

  async function load(refresh = false) {
    if (!videoId) return;
    try {
      const res = await fetchEnhDanmaku(videoId, refresh);
      setBound(res.bound);
      setSource(res.source || null);
      itemsRef.current = res.items || [];
      activeRef.current = [];
      cursorRef.current = 0;
      lastTimeRef.current = -1;
      setReady(true);
    } catch {
      setBound(false);
      setSource(null);
      itemsRef.current = [];
      setReady(true);
    }
  }

  useEffect(() => {
    setReady(false);
    setCandidates([]);
    setMessage("");
    setQuery(title || "");
    void load();
  }, [videoId]);

  useEffect(() => {
    setQuery(title || "");
  }, [title]);

  useEffect(() => {
    if (!videoId || !art?.video) return;
    const video = art.video;
    let raf = 0;
    const draw = () => {
      raf = requestAnimationFrame(draw);
      const canvas = canvasRef.current;
      const host = canvas?.parentElement;
      if (!canvas || !host) return;
      const rect = host.getBoundingClientRect();
      const dpr = Math.min(2, window.devicePixelRatio || 1);
      if (canvas.width !== Math.round(rect.width * dpr) || canvas.height !== Math.round(rect.height * dpr)) {
        canvas.width = Math.round(rect.width * dpr);
        canvas.height = Math.round(rect.height * dpr);
      }
      const ctx = canvas.getContext("2d");
      if (!ctx) return;
      const w = rect.width;
      const h = rect.height;
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
      ctx.clearRect(0, 0, w, h);
      if (!enabledRef.current || !bound) return;

      const t = video.currentTime;
      const cfg = settingsRef.current;
      const fontSize = 18 * cfg.size * Math.max(0.78, w / 1280);
      const laneHeight = fontSize * 1.45 + 4;
      const topMargin = 12;
      const bottomMargin = Math.min(70, Math.max(44, h * 0.09));
      const fullH = Math.max(laneHeight, h - topMargin - bottomMargin);
      const renderH = Math.max(laneHeight, Math.min(fullH, h * cfg.region));
      const maxLines = Math.min(cfg.lines, Math.max(1, Math.floor(renderH / laneHeight)));
      const duration = 8 / cfg.speed;

      // Seek / large jump: clear active comments and rewind cursor.
      if (t + 0.5 < lastTimeRef.current || t > lastTimeRef.current + 1.5) {
        activeRef.current = [];
        cursorRef.current = lowerBound(itemsRef.current, t);
        laneCursorRef.current = 0;
      }
      lastTimeRef.current = t;

      const active = activeRef.current;
      for (let i = active.length - 1; i >= 0; i--) {
        const p = (t - active[i].born) / active[i].duration;
        if (p >= 1 || p < -0.3) active.splice(i, 1);
      }

      ctx.font = `600 ${fontSize.toFixed(1)}px "PingFang SC","Microsoft YaHei",sans-serif`;
      const items = itemsRef.current;
      while (cursorRef.current < items.length && items[cursorRef.current].time <= t) {
        const item = items[cursorRef.current++];
        if (cfg.blocked.some((word) => item.text.toLowerCase().includes(word))) continue;
        if (active.length >= MAX_ON_SCREEN) continue;
        const textWidth = ctx.measureText(item.text).width;
        const kind: Kind = item.mode === 4 ? "bottom" : item.mode === 5 ? "top" : "roll";
        let lane = -1;
        if (kind === "roll") {
          const lastByLane: Array<ActiveItem | null> = new Array(maxLines).fill(null);
          for (const a of active) {
            if (a.kind !== "roll" || a.lane >= maxLines) continue;
            const prev = lastByLane[a.lane];
            if (!prev || a.born > prev.born) lastByLane[a.lane] = a;
          }
          // Prefer empty lanes first.
          for (let i = 0; i < maxLines; i++) {
            if (!lastByLane[i]) { lane = i; break; }
          }
          // Otherwise reuse a lane whose previous comment has fully entered the screen.
          if (lane < 0) {
            for (let k = 0; k < maxLines; k++) {
              const i = (laneCursorRef.current + k) % maxLines;
              const last = lastByLane[i];
              if (!last) { lane = i; break; }
              const p = (t - last.born) / last.duration;
              const rightEdge = w - p * (w + last.width) + last.width;
              if (rightEdge <= w - 18) {
                lane = i;
                laneCursorRef.current = (i + 1) % maxLines;
                break;
              }
            }
          }
          if (lane < 0) continue; // all lanes busy: drop this comment
        } else {
          const subLanes = Math.max(1, Math.floor(maxLines / 2));
          if (kind === "top") {
            lane = topCursorRef.current++ % subLanes;
            const occupied = active.some((a) => a.kind === "top" && a.lane === lane && t - a.born < 3);
            if (occupied) continue;
          } else {
            lane = bottomCursorRef.current++ % subLanes;
            const occupied = active.some((a) => a.kind === "bottom" && a.lane === lane && t - a.born < 3);
            if (occupied) continue;
          }
        }
        active.push({
          item, kind, width: textWidth, born: item.time,
          duration: kind === "roll" ? duration : 4,
          lane, fontSize, laneHeight,
        });
      }

      ctx.textBaseline = "middle";
      for (const a of active) {
        const p = (t - a.born) / a.duration;
        if (p < 0 || p > 1) continue;
        let x: number;
        let y: number;
        if (a.kind === "roll") {
          x = w - p * (w + a.width);
          y = topMargin + a.lane * a.laneHeight + a.fontSize;
        } else if (a.kind === "top") {
          x = (w - a.width) / 2;
          y = topMargin + a.lane * a.laneHeight + a.fontSize;
        } else {
          x = (w - a.width) / 2;
          y = h - bottomMargin - (a.lane + 1) * a.laneHeight + a.fontSize * 0.6;
        }
        if (x + a.width < 0 || x > w) continue;
        ctx.globalAlpha = cfg.opacity;
        ctx.lineWidth = Math.max(2, a.fontSize * 0.15);
        ctx.strokeStyle = "rgba(0,0,0,0.62)";
        ctx.strokeText(a.item.text, x, y);
        ctx.fillStyle = a.item.color || "#FFFFFF";
        ctx.fillText(a.item.text, x, y);
      }
      ctx.globalAlpha = 1;
    };
    raf = requestAnimationFrame(draw);
    return () => cancelAnimationFrame(raf);
  }, [videoId, art, bound]);

  useEffect(() => { enabledRef.current = enabled; }, [enabled]);

  useEffect(() => {
    const toggle = () => {
      setEnabled((v) => {
        const next = !v;
        enabledRef.current = next;
        return next;
      });
    };
    const openPanel = () => setPanelOpen((v) => !v);
    const closePanel = () => setPanelOpen(false);
    window.addEventListener("enh:dm-toggle", toggle);
    window.addEventListener("enh:dm-panel", openPanel);
    window.addEventListener("enh:skip-panel", closePanel);
    return () => {
      window.removeEventListener("enh:dm-toggle", toggle);
      window.removeEventListener("enh:dm-panel", openPanel);
      window.removeEventListener("enh:skip-panel", closePanel);
    };
  }, []);

  async function runSearch() {
    const keyword = query.trim();
    if (!keyword || searching) return;
    setSearching(true);
    setMessage("");
    try {
      const list = await searchEnhDanmaku(keyword);
      setCandidates(list || []);
      if ((list || []).length === 0) setMessage("没有找到匹配的弹幕，换个名字试试");
    } catch (err) {
      setCandidates([]);
      setMessage(err instanceof Error ? err.message : "搜索失败");
    } finally {
      setSearching(false);
    }
  }
  async function pick(c: EnhDanmakuSearchItem) {
    if (!videoId) return;
    try {
      await bindEnhDanmaku(videoId, { episodeId: c.episodeId, animeId: c.animeId, animeTitle: c.animeTitle, episodeTitle: c.episodeTitle });
      setCandidates([]);
      setPanelOpen(false);
      setMessage("已绑定弹幕");
      await load(true);
    } catch (err) {
      setMessage(err instanceof Error ? err.message : "绑定失败");
    }
  }

  if (!videoId) return null;
  return (
    <div className="enh-dm-layer">
      <canvas ref={canvasRef} className="enh-dm-canvas" aria-hidden="true" />
      {ready && !bound && !panelOpen && (
        <button type="button" className="enh-dm-hint" onClick={() => setPanelOpen(true)}>未自动匹配到弹幕 · 手动搜索</button>
      )}
      {panelOpen && (
        <div className="enh-dm-panel">
          <div className="enh-dm-info">
            {bound
              ? "弹幕来源：" + (source?.animeTitle || "已匹配") + (source?.episodeTitle ? " · " + source.episodeTitle : "")
              : "未自动匹配到弹幕，可输入剧名或「剧名 第1集」手动搜索。"}
          </div>
          <div className="enh-dm-search">
            <input value={query} onChange={(e) => setQuery(e.target.value)} placeholder={bound ? "更换剧名重新搜索…" : "输入剧名搜索…"} onKeyDown={(e) => { if (e.key === "Enter") void runSearch(); }} />
            <button type="button" disabled={searching} onClick={() => void runSearch()}>{searching ? "搜索中…" : "搜索"}</button>
          </div>
          {candidates.length > 0 && (
            <div className="enh-dm-candidates">
              {candidates.map((c) => (
                <button type="button" className="enh-dm-candidate" key={c.episodeId} onClick={() => void pick(c)}>
                  <strong>{c.animeTitle}</strong>
                  <span>{c.episodeTitle} · {c.provider || "LogVar"} · {c.danmakuCount} 条</span>
                </button>
              ))}
            </div>
          )}
          {bound && (
            <>
              <label className="enh-dm-row"><span>透明度</span><input type="range" min={30} max={100} value={opacity} onChange={(e) => setOpacity(Number(e.target.value))} /><b>{opacity}%</b></label>
              <div className="enh-dm-row"><span>字号</span><div className="enh-dm-seg">{[0, 1, 2].map((i) => (<button key={i} type="button" className={sizeIdx === i ? "is-active" : ""} onClick={() => setSizeIdx(i)}>{["小", "中", "大"][i]}</button>))}</div></div>
              <div className="enh-dm-row"><span>速度</span><div className="enh-dm-seg">{[0, 1, 2].map((i) => (<button key={i} type="button" className={speedIdx === i ? "is-active" : ""} onClick={() => setSpeedIdx(i)}>{["慢", "中", "快"][i]}</button>))}</div></div>
              <div className="enh-dm-row"><span>行数</span><div className="enh-dm-seg">{[0, 1, 2].map((i) => (<button key={i} type="button" className={linesIdx === i ? "is-active" : ""} onClick={() => setLinesIdx(i)}>{LINES_OPTIONS[i]} 行</button>))}</div></div>
              <div className="enh-dm-row"><span>显示区域</span><div className="enh-dm-seg">{[0, 1, 2].map((i) => (<button key={i} type="button" className={regionIdx === i ? "is-active" : ""} onClick={() => setRegionIdx(i)}>{["1/4", "1/2", "全屏"][i]}</button>))}</div></div>
              <label className="enh-dm-row"><span>屏蔽词</span><input type="text" value={keyword} placeholder="逗号分隔" onChange={(e) => setKeyword(e.target.value)} /></label>
            </>
          )}
          {message && <div className="enh-dm-msg">{message}</div>}
        </div>
      )}
    </div>
  );
}
