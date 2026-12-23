export type TitleSource = { title?: string; videoTitle?: string; fileName?: string };

export function hasCjk(value: string): boolean {
  return /[\u3400-\u9fff]/.test(value);
}

export function cleanRawTitle(raw?: string): string {
  if (!raw) return "";
  let name = raw.trim();
  if (!name) return "";
  const dot = name.lastIndexOf(".");
  if (dot > 0) {
    const ext = name.slice(dot + 1).toLowerCase();
    if (ext.length >= 2 && ext.length <= 5 && !/\s/.test(ext) && !ext.includes("/") && !ext.includes("\\") && !/^\d+$/.test(ext)) {
      name = name.slice(0, dot);
    }
  }
  name = name.replace(/\[[^\]]*\]|【[^】]*】|（[^）]*）|\([^)]*\)/g, " ");
  name = name.replace(/(^|[^a-z0-9])s\d{1,2}[\s._-]*e\d{1,3}(?=$|[^a-z0-9])/gi, "$1 ");
  name = name.replace(/第\s*\d{1,3}\s*[集话話]/g, " ");
  name = name.replace(/(?:^|[\s._-])ep?\d{1,3}(?:[\s._-]|$)/gi, " ");
  name = name.replace(/(?:^|[\s._-])(?:2160p|1440p|1080p|720p|480p|4k|8k|hdr10\+?|hdr|dv|dovi|web-dl|webrip|bluray|blu-ray|bdrip|remux|x264|x265|h264|h265|h\.?264|h\.?265|hevc|avc|av1|10bit|8bit|aac|ac3|eac3|ddp?\d*(?:\.\d+)?|dts(?:-hd)?|truehd|atmos|flac|mp3|chs|cht|gb|big5|简繁|中字|国粤|国语|粤语|双语|无删减|中英字幕|中文字幕|内封|内嵌|proper|repack|extended|unrated|internal)(?=[\s._-]|$)/gi, " ");
  name = name.replace(/-[A-Za-z0-9@￡]+$/g, " ");
  name = name.replace(/^\s*0*\d{1,2}\s*[.、_:：-]\s*/, "");
  name = name.replace(/[._]+/g, " ").replace(/\s+/g, " ").trim();
  return name;
}

export function displayTitleFrom(metaTitle?: string, seriesTitle?: string, videoTitle?: string): string {
  const candidates = [metaTitle, seriesTitle, videoTitle].map(cleanRawTitle).filter(Boolean);
  return candidates.find((value) => hasCjk(value)) || candidates[0] || "正在播放";
}

export function episodeDisplayTitle(ep: TitleSource, showTitle: string): string {
  const showNorm = cleanRawTitle(showTitle).replace(/\s+/g, "").toLowerCase();
  const candidates: string[] = [];
  for (const raw of [ep.title, ep.videoTitle, ep.fileName]) {
    const cleaned = cleanRawTitle(raw);
    if (!cleaned) continue;
    const norm = cleaned.replace(/\s+/g, "").toLowerCase();
    const rest = showNorm && norm.startsWith(showNorm) ? norm.slice(showNorm.length) : "";
    if (showNorm && norm.startsWith(showNorm) && /^第?[0-9一二三四五六七八九十两]*季?$/.test(rest)) continue;
    if (candidates.includes(cleaned)) continue;
    candidates.push(cleaned);
  }
  return candidates.find((value) => hasCjk(value)) || candidates[0] || "";
}
export function mediaBadgeLabel(mediaType?: string, season?: number, episode?: number): string {
  if (mediaType === "tv") {
    if (season && season > 0) {
      return "S" + String(season).padStart(2, "0") + "E" + String(episode || 0).padStart(2, "0");
    }
    return "剧集";
  }
  if (mediaType === "movie") return "电影";
  return "视频";
}