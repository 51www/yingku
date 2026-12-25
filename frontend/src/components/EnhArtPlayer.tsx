import { useEffect, useMemo, useRef, useState } from "react";
import { useNavigate } from "react-router";
import Artplayer from "artplayer";
import Hls from "hls.js";
import { Maximize, Minimize, Pause, Play, Volume2, VolumeX } from "lucide-react";
import { EnhPlayerOverlay } from "@/components/EnhPlayerOverlay";
import { EnhDanmakuLayer } from "@/components/EnhDanmakuLayer";
import { putEnhProgress, searchEnhSubtitles, type EnhVariant } from "@/lib/enhApi";

type SubtitleItem = { url: string; name?: string; label?: string; type: string; language?: string; ext?: string; source?: string };

type Props = {
  src: string;
  poster?: string;
  title: string;
  videoId?: string;
  subtitles?: SubtitleItem[];
  nextVideoId?: string;
  nextTitle?: string;
  variants?: EnhVariant[];
};

function formatClock(seconds: number): string {
  if (!Number.isFinite(seconds) || seconds < 0) return "00:00";
  const total = Math.floor(seconds);
  const h = Math.floor(total / 3600);
  const m = Math.floor((total % 3600) / 60);
  const s = total % 60;
  const mm = String(m).padStart(2, "0");
  const ss = String(s).padStart(2, "0");
  return h > 0 ? `${h}:${mm}:${ss}` : `${mm}:${ss}`;
}

export function EnhArtPlayer({ src, poster, title, videoId, subtitles, nextVideoId, nextTitle, variants }: Props) {
  const navigate = useNavigate();
  const shellRef = useRef<HTMLDivElement | null>(null);
  const mountRef = useRef<HTMLDivElement | null>(null);
  const barRef = useRef<HTMLDivElement | null>(null);
  const artRef = useRef<Artplayer | null>(null);
  const idleTimer = useRef<number | null>(null);
  const [art, setArt] = useState<Artplayer | null>(null);
  const [playing, setPlaying] = useState(false);
  const [time, setTime] = useState(0);
  const [duration, setDuration] = useState(0);
  const [muted, setMuted] = useState(false);
  const [volume, setVolume] = useState(0.85);
  const [idle, setIdle] = useState(false);
  const [fullscreen, setFullscreen] = useState(false);
  const [error, setError] = useState("");
  const [subtitleIndex, setSubtitleIndex] = useState(-1);
  const [subMenuOpen, setSubMenuOpen] = useState(false);
  const [subtitleOffset, setSubtitleOffset] = useState(0);
  const [nextCountdown, setNextCountdown] = useState<number | null>(null);
  const [lineMenuOpen, setLineMenuOpen] = useState(false);
  const [extraSubtitles, setExtraSubtitles] = useState<SubtitleItem[]>([]);
  const [subQuery, setSubQuery] = useState(title || "");
  const [subSearching, setSubSearching] = useState(false);
  const [subMessage, setSubMessage] = useState("");
  const subtitleInitRef = useRef(false);
  const allSubtitles = useMemo(() => {
    const seen = new Set<string>();
    const list: SubtitleItem[] = [];
    for (const item of [...(subtitles || []), ...extraSubtitles]) {
      if (!item || !item.url) continue;
      const key = item.url + "|" + (item.name || item.label || "");
      if (seen.has(key)) continue;
      seen.add(key);
      list.push(item);
    }
    return list;
  }, [subtitles, extraSubtitles]);

  useEffect(() => {
    setExtraSubtitles([]);
    setSubMessage("");
    setSubtitleIndex(-1);
    setSubMenuOpen(false);
    subtitleInitRef.current = false;
  }, [src, videoId]);

  useEffect(() => {
    setSubQuery(title || "");
  }, [title]);

  useEffect(() => {
    const mount = mountRef.current;
    if (!mount || !src) return;
    mount.innerHTML = "";
    let instance: Artplayer | null = null;
    try {
      instance = new Artplayer({
        container: mount,
        url: src,
        poster: poster || "",
        autoplay: false,
        volume: 0.85,
        controls: [],
        setting: false,
        pip: false,
        hotkey: false,
        contextmenu: [],
        fullscreen: false,
        theme: "#6B9CFF",
        customType: {
          m3u8(video: HTMLVideoElement, url: string, player: Artplayer) {
            if (Hls.isSupported()) {
              const hls = new Hls();
              hls.loadSource(url);
              hls.attachMedia(video);
              player.on("destroy", () => hls.destroy());
            } else {
              video.src = url;
            }
          },
        },
      });
    } catch (err) {
      setError(err instanceof Error ? err.message : "播放器初始化失败");
      return;
    }
    artRef.current = instance;
    const onReady = () => {
      const video = instance?.video;
      if (!video) return;
      const sync = () => {
        setPlaying(!video.paused);
        setTime(video.currentTime || 0);
        setDuration(Number.isFinite(video.duration) ? video.duration : 0);
        setMuted(video.muted);
        setVolume(video.volume);
      };
      video.addEventListener("loadedmetadata", sync);
      video.addEventListener("timeupdate", sync);
      video.addEventListener("play", sync);
      video.addEventListener("pause", sync);
      video.addEventListener("volumechange", sync);
      setArt(instance);
      sync();
    };
    instance.on("ready", onReady);
    const poll = window.setInterval(() => {
      if (instance?.video && instance.video.readyState >= 1) {
        window.clearInterval(poll);
        onReady();
      }
    }, 150);
    const onFs = () => setFullscreen(Boolean(document.fullscreenElement));
    document.addEventListener("fullscreenchange", onFs);
    return () => {
      window.clearInterval(poll);
      document.removeEventListener("fullscreenchange", onFs);
      if (idleTimer.current) window.clearTimeout(idleTimer.current);
      if (instance) {
        try { instance.destroy(false); } catch { /* ignore */ }
      }
      artRef.current = null;
    };
  }, [src]);

  useEffect(() => {
    if (art && !playing) {
      setPlaying(false);
    }
  }, [art, playing]);

  const pushIdle = () => {
    setIdle(false);
    if (idleTimer.current) window.clearTimeout(idleTimer.current);
    idleTimer.current = window.setTimeout(() => {
      if (artRef.current && !artRef.current.video.paused) setIdle(true);
    }, 2800);
  };

  useEffect(() => {
    pushIdle();
    return () => { if (idleTimer.current) window.clearTimeout(idleTimer.current); };
  }, [art]);

  useEffect(() => {
    if (!videoId) return;
    try {
      const saved = Number(localStorage.getItem(`enh-sub-offset:${videoId}`) || "0");
      setSubtitleOffset(Number.isFinite(saved) ? saved : 0);
    } catch { /* ignore */ }
  }, [videoId]);

  const changeSubtitleOffset = (next: number) => {
    const clamped = Math.round(Math.min(30, Math.max(-30, next)) * 10) / 10;
    setSubtitleOffset(clamped);
    if (videoId) {
      try { localStorage.setItem(`enh-sub-offset:${videoId}`, String(clamped)); } catch { /* ignore */ }
    }
  };

  useEffect(() => {
    if (subtitleInitRef.current || !art || allSubtitles.length === 0) return;
    subtitleInitRef.current = true;
    setSubtitleIndex(0);
  }, [art, allSubtitles]);

  useEffect(() => {
    if (!art) return;
    const plugin = art.subtitle as unknown as { show: boolean; switch?: (url: string, options: Record<string, unknown>) => Promise<unknown> };
    const sub = subtitleIndex >= 0 ? allSubtitles[subtitleIndex] : undefined;
    const switchSub = plugin.switch;
    if (!sub || !switchSub) {
      plugin.show = false;
      return;
    }
    plugin.show = true;
    let cancelled = false;
    let objectUrl: string | null = null;
    const apply = async () => {
      let url = sub.url;
      let type = sub.type;
      if (sub.type !== "ass") {
        try {
          const res = await fetch(sub.url, { credentials: "same-origin" });
          if (!res.ok) throw new Error("subtitle fetch failed");
          const buffer = await res.arrayBuffer();
          let text = decodeSubtitleBuffer(buffer);
          if (subtitleOffset !== 0) text = shiftSubtitleText(text, sub.type, subtitleOffset);
          objectUrl = URL.createObjectURL(new Blob([text], { type: "text/vtt;charset=utf-8" }));
          url = objectUrl;
          type = sub.type === "vtt" ? "vtt" : "srt";
        } catch { /* fall back to original subtitle */ }
      }
      if (cancelled) return;
      try {
        await switchSub(url, { name: `${sub.name || sub.label || "字幕"}${subtitleOffset !== 0 ? ` (${subtitleOffset > 0 ? "+" : ""}${subtitleOffset.toFixed(1)}s)` : ""}`, type, encoding: "utf-8", escape: true });
      } catch { /* ignore */ }
    };
    void apply();
    return () => {
      cancelled = true;
      if (objectUrl) URL.revokeObjectURL(objectUrl);
    };
  }, [art, subtitleIndex, allSubtitles, subtitleOffset]);

  useEffect(() => {
    setNextCountdown(null);
  }, [src]);

  useEffect(() => {
    if (!art || !nextVideoId) return;
    const video = art.video;
    const onEnded = () => setNextCountdown(5);
    video.addEventListener("ended", onEnded);
    return () => video.removeEventListener("ended", onEnded);
  }, [art, nextVideoId]);

  useEffect(() => {
    if (nextCountdown === null) return;
    if (nextCountdown <= 0) {
      if (nextVideoId) navigate(`/wall/play/${encodeURIComponent(nextVideoId)}`);
      setNextCountdown(null);
      return;
    }
    const timer = window.setTimeout(() => setNextCountdown((c) => (c === null ? null : c - 1)), 1000);
    return () => window.clearTimeout(timer);
  }, [nextCountdown, nextVideoId, navigate]);

  const toggle = () => {
    const player = artRef.current;
    if (!player) return;
    if (player.video.paused) void player.play();
    else player.pause();
  };

  const seekTo = (next: number) => {
    const player = artRef.current;
    if (!player) return;
    const video = player.video;
    const total = Number.isFinite(video.duration) && video.duration > 0 ? video.duration : player.duration;
    if (!Number.isFinite(total) || total <= 0) return;
    const target = Math.max(0, Math.min(total, next));
    video.currentTime = target;
    setTime(target);
    pushIdle();
  };

  const setVolumeTo = (next: number) => {
    const player = artRef.current;
    if (!player) return;
    const video = player.video;
    const clamped = Math.max(0, Math.min(1, Math.round(next * 100) / 100));
    video.volume = clamped;
    if (clamped > 0 && video.muted) video.muted = false;
    setVolume(clamped);
    setMuted(clamped === 0 ? video.muted : false);
    pushIdle();
  };

  const adjustVolume = (delta: number) => {
    const player = artRef.current;
    if (!player) return;
    setVolumeTo(player.video.volume + delta);
  };

  const toggleMute = () => {
    const player = artRef.current;
    if (!player) return;
    const video = player.video;
    if (video.muted || video.volume === 0) {
      if (video.volume === 0) video.volume = 0.5;
      video.muted = false;
      setMuted(false);
      setVolume(video.volume);
    } else {
      video.muted = true;
      setMuted(true);
    }
  };

  const onProgressClick = (event: React.MouseEvent<HTMLDivElement>) => {
    const bar = barRef.current;
    if (!bar) return;
    const rect = bar.getBoundingClientRect();
    const ratio = Math.max(0, Math.min(1, (event.clientX - rect.left) / rect.width));
    seekTo(ratio * duration);
  };

  const toggleFullscreen = () => {
    if (document.fullscreenElement) {
      void document.exitFullscreen();
    } else {
      void shellRef.current?.requestFullscreen();
    }
  };

  const onStageClick = (event: React.MouseEvent<HTMLDivElement>) => {
    const target = event.target as HTMLElement | null;
    if (target && target.closest("button, input, select, textarea, a, .enh-dm-panel, .enh-player-panel, .enh-art-controls")) return;
    toggle();
  };

  useEffect(() => {
    if (!art) return;
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.defaultPrevented || event.ctrlKey || event.metaKey || event.altKey) return;
      const target = event.target as HTMLElement | null;
      if (target && (target.tagName === "INPUT" || target.tagName === "TEXTAREA" || target.tagName === "SELECT" || target.isContentEditable)) return;
      const key = event.key;
      if (key === " " || event.code === "Space") {
        if (target && target.closest("button, a")) return;
        event.preventDefault();
        toggle();
        return;
      }
      if (key === "ArrowLeft") {
        event.preventDefault();
        const video = artRef.current?.video;
        if (video) seekTo(video.currentTime - 5);
        return;
      }
      if (key === "ArrowRight") {
        event.preventDefault();
        const video = artRef.current?.video;
        if (video) seekTo(video.currentTime + 5);
        return;
      }
      if (key === "ArrowUp") {
        event.preventDefault();
        adjustVolume(0.05);
        return;
      }
      if (key === "ArrowDown") {
        event.preventDefault();
        adjustVolume(-0.05);
        return;
      }
      if (key === "f" || key === "F") {
        event.preventDefault();
        toggleFullscreen();
        return;
      }
      if (key === "m" || key === "M") {
        event.preventDefault();
        toggleMute();
      }
    };
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [art]);

  const runSubtitleSearch = async () => {
    if (!videoId || !subQuery.trim()) return;
    setSubSearching(true);
    setSubMessage("");
    try {
      const results = await searchEnhSubtitles(videoId, subQuery.trim());
      const normalized = (results || [])
        .filter((item) => item && item.url && (item.type === "vtt" || item.type === "srt" || item.type === "ass"))
        .map((item) => ({ ...item } as SubtitleItem));
      if (normalized.length === 0) {
        setSubMessage("没有找到匹配的字幕，试试输入更短的剧名");
      } else {
        setExtraSubtitles((prev) => {
          const seen = new Set(prev.map((item) => item.url + "|" + (item.name || item.label || "")));
          const fresh = normalized.filter((item) => !seen.has(item.url + "|" + (item.name || item.label || "")));
          return [...prev, ...fresh];
        });
        setSubMessage("在线搜索到 " + normalized.length + " 条字幕，点击列表选择");
      }
    } catch (err) {
      setSubMessage(err instanceof Error ? err.message : "字幕搜索失败");
    } finally {
      setSubSearching(false);
    }
  };

  const ratio = duration > 0 ? Math.min(1, Math.max(0, time / duration)) : 0;

  return (
    <div
      className="enh-art-shell"
      ref={shellRef}
      onMouseMove={pushIdle}
      onTouchStart={pushIdle}
    >
      <div className="enh-art-stage" onClick={onStageClick}>
        <div className="enh-art-mount" ref={mountRef} />
        {art ? (
          <>
            <EnhDanmakuLayer videoId={videoId} title={title} art={{ video: art.video }} />
            <EnhPlayerOverlay videoId={videoId} art={{ video: art.video }} />
          </>
        ) : null}
        {!art && !error && <div className="enh-art-loading">正在准备播放器…</div>}
        {error && <div className="enh-art-error">{error}</div>}
        {art && !playing && (
          <button type="button" className="enh-art-bigplay" onClick={toggle} aria-label="播放">
            <Play size={34} fill="currentColor" />
          </button>
        )}
        {nextCountdown !== null && nextVideoId && (
          <div className="enh-next-card">
            <div className="enh-next-card__title">即将播放下一集{nextTitle ? `《${nextTitle}》` : ""} · {nextCountdown}s</div>
            <div className="enh-next-card__actions">
              <button type="button" className="is-primary" onClick={() => { setNextCountdown(null); navigate(`/wall/play/${encodeURIComponent(nextVideoId)}`); }}>立即播放</button>
              <button type="button" onClick={() => setNextCountdown(null)}>取消</button>
            </div>
          </div>
        )}
        <div className={`enh-art-controls${idle && playing ? " is-idle" : ""}`}>
          <div className="enh-art-progress" ref={barRef} onClick={onProgressClick} role="slider" aria-label="播放进度" aria-valuemin={0} aria-valuemax={Math.round(duration)} aria-valuenow={Math.round(time)}>
            <div className="enh-art-progress__track">
              <span style={{ width: `${ratio * 100}%` }} />
            </div>
          </div>
          {lineMenuOpen && variants && variants.length > 1 && (
            <div className="enh-sub-menu enh-line-menu">
              <div className="enh-sub-menu__head">播放线路 / 版本</div>
              {variants.map((variant) => (
                <button
                  key={variant.videoId}
                  type="button"
                  className={variant.videoId === videoId ? "is-active" : ""}
                  onClick={() => {
                    setLineMenuOpen(false);
                    if (variant.videoId === videoId) return;
                    const video = artRef.current?.video;
                    if (video && video.currentTime > 1 && videoId) {
                      void putEnhProgress(variant.videoId, { positionS: video.currentTime, durationS: Number.isFinite(video.duration) ? video.duration : 0 }).catch(() => undefined);
                    }
                    navigate(`/wall/play/${encodeURIComponent(variant.videoId)}`);
                  }}
                >
                  <strong>{variant.quality}</strong>
                  <span style={{ color: "var(--text-muted)", marginLeft: 8, fontSize: 11 }}>{variant.fileName}</span>
                </button>
              ))}
            </div>
          )}
          {subMenuOpen && (
            <div className="enh-sub-menu">
              <div className="enh-sub-menu__head">选择字幕</div>
              <button type="button" className={subtitleIndex < 0 ? "is-active" : ""} onClick={() => { setSubtitleIndex(-1); setSubMenuOpen(false); }}>关闭字幕</button>
              {allSubtitles.length === 0 && <div className="enh-sub-empty">暂无自动字幕，可在下方手动搜索</div>}
              {allSubtitles.map((sub, index) => (
                <button key={sub.url + index} type="button" className={subtitleIndex === index ? "is-active" : ""} onClick={() => { subtitleInitRef.current = true; setSubtitleIndex(index); setSubMenuOpen(false); }}>
                  {sub.name || sub.label || sub.language || `字幕 ${index + 1}`}
                </button>
              ))}
              <div className="enh-sub-search">
                <input
                  type="text"
                  value={subQuery}
                  placeholder="输入剧名或文件名搜索字幕"
                  onChange={(event) => setSubQuery(event.target.value)}
                  onKeyDown={(event) => { if (event.key === "Enter") void runSubtitleSearch(); }}
                />
                <button type="button" disabled={subSearching} onClick={() => void runSubtitleSearch()}>{subSearching ? "搜索中…" : "搜索字幕"}</button>
              </div>
              {subMessage && <div className="enh-sub-msg">{subMessage}</div>}
              <div className="enh-sub-offset">
                <span>偏移 {subtitleOffset > 0 ? "+" : ""}{subtitleOffset.toFixed(1)}s</span>
                <div>
                  <button type="button" onClick={() => changeSubtitleOffset(subtitleOffset - 5)}>-5s</button>
                  <button type="button" onClick={() => changeSubtitleOffset(subtitleOffset - 0.5)}>-0.5</button>
                  <button type="button" onClick={() => changeSubtitleOffset(subtitleOffset + 0.5)}>+0.5</button>
                  <button type="button" onClick={() => changeSubtitleOffset(subtitleOffset + 5)}>+5s</button>
                  <button type="button" onClick={() => changeSubtitleOffset(0)}>归零</button>
                </div>
              </div>
            </div>
          )}
          <div className="enh-art-row">
            <button type="button" onClick={toggle} aria-label={playing ? "暂停" : "播放"}>
              {playing ? <Pause size={20} /> : <Play size={20} />}
            </button>
            <button type="button" onClick={toggleMute} aria-label={muted || volume <= 0 ? "取消静音" : "静音"}>
              {muted || volume <= 0 ? <VolumeX size={19} /> : <Volume2 size={19} />}
            </button>
            <div className="enh-art-volume">
              <input
                type="range"
                min={0}
                max={100}
                step={1}
                value={Math.round((muted ? 0 : volume) * 100)}
                onChange={(event) => setVolumeTo(Number(event.target.value) / 100)}
                aria-label="音量"
                title={`音量 ${Math.round((muted ? 0 : volume) * 100)}%`}
              />
            </div>
            <span className="enh-art-time">{formatClock(time)} / {formatClock(duration)}</span>
            <span className="enh-art-spacer" />
            <button type="button" className="enh-tool-text" onClick={() => window.dispatchEvent(new CustomEvent("enh:dm-toggle"))}>弹幕</button>
            <button type="button" className="enh-tool-text" onClick={() => window.dispatchEvent(new CustomEvent("enh:dm-panel"))}>弹幕设置</button>
            <button type="button" className="enh-tool-text" onClick={() => window.dispatchEvent(new CustomEvent("enh:skip-panel"))}>片头片尾</button>
            <button type="button" className="enh-tool-text" onClick={() => { setSubMenuOpen((v) => !v); setLineMenuOpen(false); }}>
              {subtitleIndex >= 0 ? `字幕 ${subtitleIndex + 1}` : "字幕"}
            </button>
            {variants && variants.length > 1 && (
              <button type="button" className="enh-tool-text" onClick={() => { setLineMenuOpen((v) => !v); setSubMenuOpen(false); }}>线路 {variants.length}</button>
            )}
            {nextVideoId && (
              <button type="button" className="enh-tool-text" onClick={() => navigate(`/wall/play/${encodeURIComponent(nextVideoId)}`)}>下一集</button>
            )}
            <button type="button" onClick={toggleFullscreen} aria-label={fullscreen ? "退出全屏" : "全屏"}>
              {fullscreen ? <Minimize size={19} /> : <Maximize size={19} />}
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}
function parseSubTime(value: string): number {
  const trimmed = value.trim().replace(",", ".");
  const parts = trimmed.split(":");
  let h = 0, m = 0, s = 0;
  if (parts.length === 3) { h = Number(parts[0]); m = Number(parts[1]); s = Number(parts[2]); }
  else if (parts.length === 2) { m = Number(parts[0]); s = Number(parts[1]); }
  else { s = Number(parts[0]); }
  if (![h, m, s].every(Number.isFinite)) return 0;
  return h * 3600 + m * 60 + s;
}

function formatSubTime(seconds: number, sep: string): string {
  const total = Math.max(0, seconds);
  const h = Math.floor(total / 3600);
  const m = Math.floor((total % 3600) / 60);
  const s = total % 60;
  const ss = Math.floor(s);
  const ms = Math.round((s - ss) * 1000);
  return `${String(h).padStart(2, "0")}:${String(m).padStart(2, "0")}:${String(ss).padStart(2, "0")}${sep}${String(ms).padStart(3, "0")}`;
}

function shiftSubtitleText(text: string, type: string, offset: number): string {
  const sep = type === "srt" ? "," : ".";
  return text.split(/\r?\n/).map((line) => {
    if (!line.includes("-->")) return line;
    return line.replace(/(\d{1,2}:)?\d{1,2}:\d{1,2}[.,]\d{1,3}/g, (match) => {
      const seconds = parseSubTime(match) + offset;
      return formatSubTime(seconds, sep);
    });
  }).join("\n");
}
function decodeSubtitleBuffer(buffer: ArrayBuffer): string {
  const attempts = ["utf-8", "gb18030", "big5"];
  for (const encoding of attempts) {
    try {
      return new TextDecoder(encoding, { fatal: encoding === "utf-8" }).decode(buffer);
    } catch { /* try next */ }
  }
  return new TextDecoder("utf-8").decode(buffer);
}
