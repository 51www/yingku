import { useEffect, useRef, useState } from "react";
import { fetchEnhMedia, putEnhProgress, putEnhSkip, saveEnhProgressBeacon, type EnhMediaDetail } from "@/lib/enhApi";

type ArtLike = { video: HTMLVideoElement };

export function EnhPlayerOverlay({ videoId, art }: { videoId?: string; art: ArtLike | null }) {
  const mediaEl = art?.video ?? null;
  const [detail, setDetail] = useState<EnhMediaDetail | null>(null);
  const [introEnd, setIntroEnd] = useState(0);
  const [outroStart, setOutroStart] = useState(0);
  const [enabled, setEnabled] = useState(true);
  const [panelOpen, setPanelOpen] = useState(false);
  const [showIntro, setShowIntro] = useState(false);
  const [countdown, setCountdown] = useState(3);
  const [showOutro, setShowOutro] = useState(false);
  const [notice, setNotice] = useState("");
  const skippedRef = useRef(false);
  const lastSavedRef = useRef(0);
  const restoredRef = useRef(false);
  const detailRef = useRef<EnhMediaDetail | null>(null);
  const detailLoadedRef = useRef(false);
  const introRef = useRef(0);
  const outroRef = useRef(0);
  const enabledRef = useRef(true);

  useEffect(() => { introRef.current = introEnd; }, [introEnd]);
  useEffect(() => { outroRef.current = outroStart; }, [outroStart]);
  useEffect(() => {
    const openPanel = () => setPanelOpen((v) => !v);
    const closePanel = () => setPanelOpen(false);
    window.addEventListener("enh:skip-panel", openPanel);
    window.addEventListener("enh:dm-panel", closePanel);
    return () => {
      window.removeEventListener("enh:skip-panel", openPanel);
      window.removeEventListener("enh:dm-panel", closePanel);
    };
  }, []);

  useEffect(() => { enabledRef.current = enabled; }, [enabled]);

  useEffect(() => {
    if (!videoId) return;
    let active = true;
    detailLoadedRef.current = false;
    detailRef.current = null;
    fetchEnhMedia(videoId)
      .then((data) => {
        if (!active) return;
        detailRef.current = data;
        setDetail(data);
        setIntroEnd(data.introEnd || 0);
        setOutroStart(data.outroStart || 0);
        setEnabled(data.skipEnabled !== false);
      })
      .catch(() => { if (active) { detailRef.current = null; setDetail(null); } })
      .finally(() => { if (active) detailLoadedRef.current = true; });
    return () => { active = false; };
  }, [videoId]);

  useEffect(() => {
    if (!videoId || !mediaEl) return;
    const video = mediaEl;
    restoredRef.current = false;
    lastSavedRef.current = 0;
    skippedRef.current = false;

    const save = (keepalive = false) => {
      const positionS = video.currentTime;
      if (!Number.isFinite(positionS) || positionS <= 0) return;
      const durationS = Number.isFinite(video.duration) ? video.duration : 0;
      if (keepalive) {
        saveEnhProgressBeacon(videoId, positionS, durationS);
        return;
      }
      lastSavedRef.current = positionS;
      void putEnhProgress(videoId, { positionS, durationS }).catch(() => undefined);
    };

    const tryRestore = () => {
      if (restoredRef.current || !detailLoadedRef.current) return;
      if (!Number.isFinite(video.duration) || video.duration <= 0) return;
      restoredRef.current = true;
      const pos = detailRef.current?.positionS ?? 0;
      if (pos > 5 && pos < video.duration - 10) {
        try { video.currentTime = pos; } catch { /* ignore */ }
        setNotice("已从 " + formatClock(pos) + " 续播");
        window.setTimeout(() => setNotice(""), 2600);
      }
    };

    const onTime = () => {
      const t = video.currentTime;
      const duration = Number.isFinite(video.duration) ? video.duration : 0;
      tryRestore();
      const ie = introRef.current;
      const oe = outroRef.current;
      if (enabledRef.current && ie > 0 && !skippedRef.current && t < ie) {
        setShowIntro(true);
        const left = Math.max(1, Math.ceil(Math.min(3, ie) - t));
        setCountdown(left);
        if (t >= Math.min(3, ie)) {
          skippedRef.current = true;
          video.currentTime = ie;
          setShowIntro(false);
          setNotice("已跳过片头");
          window.setTimeout(() => setNotice(""), 1800);
        }
      } else {
        setShowIntro(false);
      }
      setShowOutro(enabledRef.current && oe > 0 && t >= oe && duration > 0 && t < duration - 1);
      if (t > 0 && Math.abs(t - lastSavedRef.current) >= 5) {
        lastSavedRef.current = t;
        void putEnhProgress(videoId, { positionS: t, durationS: duration || 0 }).catch(() => undefined);
      }
    };
    const onLoaded = () => tryRestore();
    const onPause = () => { if (video.currentTime > 0) save(); };
    const onSeeked = () => save();
    const onPageHide = () => save(true);
    const onVisibility = () => { if (document.visibilityState === "hidden") save(true); };
    const poll = window.setInterval(tryRestore, 200);
    video.addEventListener("timeupdate", onTime);
    video.addEventListener("loadedmetadata", onLoaded);
    video.addEventListener("durationchange", onLoaded);
    video.addEventListener("canplay", onLoaded);
    video.addEventListener("pause", onPause);
    video.addEventListener("seeked", onSeeked);
    window.addEventListener("pagehide", onPageHide);
    document.addEventListener("visibilitychange", onVisibility);
    return () => {
      window.clearInterval(poll);
      save(true);
      video.removeEventListener("timeupdate", onTime);
      video.removeEventListener("loadedmetadata", onLoaded);
      video.removeEventListener("durationchange", onLoaded);
      video.removeEventListener("canplay", onLoaded);
      video.removeEventListener("pause", onPause);
      video.removeEventListener("seeked", onSeeked);
      window.removeEventListener("pagehide", onPageHide);
      document.removeEventListener("visibilitychange", onVisibility);
    };
  }, [videoId, mediaEl]);

  if (!videoId) return null;
  const video = art?.video;
  const markIntro = () => { if (video) setIntroEnd(Math.round(video.currentTime)); };
  const markOutro = () => { if (video) setOutroStart(Math.round(video.currentTime)); };
  async function save(applySeason: boolean) {
    if (!videoId) return;
    try {
      const res = await putEnhSkip(videoId, { introEnd, outroStart, applySeason });
      skippedRef.current = video ? video.currentTime >= res.introEnd : false;
      setNotice(applySeason ? "已保存并应用到整季" : "已保存当前集设置");
      window.setTimeout(() => setNotice(""), 2200);
    } catch (err) {
      setNotice(err instanceof Error ? err.message : "保存失败");
    }
  }

  return (
    <div className="enh-player-overlay">
      {notice && <div className="enh-player-notice">{notice}</div>}
      {showIntro && (
        <button type="button" className="enh-player-pill" onClick={() => {
          if (!video) return;
          skippedRef.current = true;
          video.currentTime = introRef.current;
          setShowIntro(false);
        }}>
          跳过片头 <b>{countdown}</b>
        </button>
      )}
      {showOutro && (
        <button type="button" className="enh-player-pill" onClick={() => {
          if (!video) return;
          setShowOutro(false);
          video.currentTime = Math.max(0, (Number.isFinite(video.duration) ? video.duration : video.currentTime) - 0.2);
        }}>
          跳过片尾
        </button>
      )}
      {panelOpen && (
        <div className="enh-player-panel">
          <strong>{detail?.title || "当前视频"}</strong>
          <div className="enh-player-row"><span>片头结束</span><b>{introEnd > 0 ? formatClock(introEnd) : "未设置"}</b></div>
          <div className="enh-player-row"><span>片尾开始</span><b>{outroStart > 0 ? formatClock(outroStart) : "未设置"}</b></div>
          <div className="enh-player-actions">
            <button type="button" onClick={markIntro}>设为片头结束</button>
            <button type="button" onClick={markOutro}>设为片尾开始</button>
            <button type="button" onClick={() => { setIntroEnd(0); setOutroStart(0); }}>清除</button>
          </div>
          <label className="enh-player-toggle">
            <input type="checkbox" checked={enabled} onChange={(event) => setEnabled(event.target.checked)} />
            启用当前集跳过
          </label>
          <div className="enh-player-actions">
            <button type="button" className="is-primary" onClick={() => void save(false)}>保存当前集</button>
            <button type="button" onClick={() => void save(true)}>保存并应用到整季</button>
          </div>
        </div>
      )}
    </div>
  );
}

function formatClock(seconds: number): string {
  const m = Math.floor(seconds / 60);
  const s = Math.floor(seconds % 60);
  return `${String(m).padStart(2, "0")}:${String(s).padStart(2, "0")}`;
}