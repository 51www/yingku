export type EnhStatus = {
  enabled: boolean;
  autoScrapeOnScan: boolean;
  workerConcurrency: number;
};

export type EnhWallItem = {
  videoId: string;
  title: string;
  originalTitle: string;
  year: number;
  mediaType: string;
  tmdbId: number;
  overview: string;
  posterUrl: string;
  backdropUrl: string;
  thumbUrl: string;
  voteAverage: number;
  season: number;
  episode: number;
  episodeCount: number;
  matchStatus: string;
  matchScore: number;
  locked: boolean;
  fileName: string;
  publishedAt: number;
};

export type EnhWallResponse = {
  items: EnhWallItem[];
  total: number;
  page: number;
  size: number;
};

export type EnhPendingItem = {
  videoId: string;
  videoTitle: string;
  fileName: string;
  matchStatus: string;
  matchScore: number;
  tmdbId: number;
  mediaType: string;
  titleCn: string;
  year: number;
};

export type EnhCandidate = {
  tmdbId: number;
  mediaType: string;
  title: string;
  originalTitle: string;
  year: number;
  overview: string;
  posterUrl: string;
  backdropUrl: string;
  voteAverage: number;
  popularity: number;
};

export type EnhDoubanCandidate = {
  doubanId: string;
  mediaType: string;
  title: string;
  originalTitle: string;
  year: number;
  posterUrl: string;
  voteAverage: number;
};

export type EnhScrapeResponse = {
  results: Array<{ videoId: string; status: string; title: string; tmdbId: number; score: number; error?: string }>;
  total: number;
  matched: number;
  pending: number;
  failed: number;
};

export type EnhSettings = {
  tmdbApiKey: string;
  tmdbApiKeySet: boolean;
  tmdbLanguage: string;
  tmdbApiBase: string;
  tmdbImageBase: string;
  tmdbQpsLimit: number;
  scrapeMinScore: number;
  logvarBaseUrl: string;
  logvarToken: string;
  logvarTokenSet: boolean;
  logvarTimeout: number;
  danmakuMaxItems: number;
  danmakuCacheTtl: number;
  danmakuDefaultOn: boolean;
  danmakuOpacity: number;
  pansouBaseUrl: string;
  pansouSharecode: string;
  pansouTargetDir: string;
};

export type EnhTvEpisode = {
  videoId: string;
  season: number;
  episode: number;
  title: string;
  videoTitle: string;
  fileName: string;
  overview: string;
  matchStatus: string;
  voteAverage: number;
};

export type EnhTvDetail = {
  tmdbId: number;
  title: string;
  year: number;
  overview: string;
  posterUrl: string;
  backdropUrl: string;
  voteAverage: number;
  episodes: EnhTvEpisode[];
  doubanRating?: number;
  doubanUrl?: string;
  genres?: string[];
  directors?: string[];
  actors?: string[];
  doubanSummary?: string;
};

export type EnhWallParams = {
  page?: number;
  size?: number;
  type?: string;
  genre?: string;
  sort?: string;
  q?: string;
};

async function getJSON<T>(url: string, init?: RequestInit): Promise<T> {
  const response = await fetch(url, { credentials: "same-origin", ...init });
  if (!response.ok) {
    let message = "请求失败";
    try {
      const body = (await response.json()) as { error?: string };
      if (body?.error) message = body.error;
    } catch {
      // ignore non-json error bodies
    }
    throw new Error(message);
  }
  return (await response.json()) as T;
}

export function fetchEnhStatus(): Promise<EnhStatus> {
  return getJSON<EnhStatus>("/api/enh/status");
}

export function fetchEnhWall(params: EnhWallParams): Promise<EnhWallResponse> {
  const query = new URLSearchParams();
  if (params.page) query.set("page", String(params.page));
  if (params.size) query.set("size", String(params.size));
  if (params.type) query.set("type", params.type);
  if (params.genre) query.set("genre", params.genre);
  if (params.sort) query.set("sort", params.sort);
  if (params.q) query.set("q", params.q);
  const suffix = query.toString() ? "?" + query.toString() : "";
  return getJSON<EnhWallResponse>("/api/enh/wall" + suffix);
}
export function fetchEnhPending(): Promise<EnhPendingItem[]> {
  return getJSON<EnhPendingItem[]>("/admin/api/enh/pending");
}

export function searchDouban(q: string): Promise<EnhDoubanCandidate[]> {
  return getJSON<EnhDoubanCandidate[]>("/admin/api/enh/douban/search?q=" + encodeURIComponent(q));
}
export function searchTMDB(q: string, opts?: { year?: number; type?: string }): Promise<EnhCandidate[]> {
  const params = new URLSearchParams({ q });
  if (opts?.year) params.set("year", String(opts.year));
  if (opts?.type && opts.type !== "all") params.set("type", opts.type);
  return getJSON<EnhCandidate[]>("/admin/api/enh/tmdb/search?" + params.toString());
}

export function scrapeEnhBatch(scope: string, limit = 50): Promise<EnhScrapeResponse> {
  return getJSON<EnhScrapeResponse>("/admin/api/enh/scrape/batch", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ scope, limit }),
  });
}

export function bindEnhMedia(
  videoId: string,
  body: { doubanId?: string; tmdbId?: number; mediaType: string; season?: number; episode?: number }
): Promise<{ ok: boolean }> {
  return getJSON<{ ok: boolean }>("/admin/api/enh/media/" + encodeURIComponent(videoId) + "/bind", {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
}

export function fetchEnhSettings(): Promise<EnhSettings> {
  return getJSON<EnhSettings>("/admin/api/enh/settings");
}

export function updateEnhSettings(body: Partial<EnhSettings>): Promise<EnhSettings> {
  return getJSON<EnhSettings>("/admin/api/enh/settings", {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
}
export function fetchEnhTvDetail(tmdbId: number): Promise<EnhTvDetail> {
  return getJSON<EnhTvDetail>("/api/enh/tv/" + tmdbId);
}
export type EnhMediaDetail = {
  videoId: string;
  title: string;
  fileName: string;
  mediaType: string;
  tmdbId: number;
  year: number;
  season: number;
  episode: number;
  matchStatus: string;
  matchScore: number;
  posterUrl: string;
  backdropUrl: string;
  introEnd: number;
  outroStart: number;
  skipSource: string;
  skipEnabled: boolean;
  positionS: number;
  durationS: number;
  danmakuBound: boolean;
  episodeId: string;
};

export function fetchEnhMedia(videoId: string): Promise<EnhMediaDetail> {
  return getJSON<EnhMediaDetail>("/api/enh/media/" + encodeURIComponent(videoId));
}

export function putEnhSkip(
  videoId: string,
  body: { introEnd: number; outroStart: number; applySeason?: boolean }
): Promise<{ videoId: string; introEnd: number; outroStart: number; source: string; enabled: boolean }> {
  return getJSON("/api/enh/skip/" + encodeURIComponent(videoId), {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
}

export function putEnhProgress(
  videoId: string,
  body: { positionS: number; durationS: number }
): Promise<{ videoId: string; positionS: number; durationS: number }> {
  return getJSON("/api/enh/progress/" + encodeURIComponent(videoId), {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
}

export function saveEnhProgressBeacon(videoId: string, positionS: number, durationS: number): void {
  if (!videoId || !Number.isFinite(positionS) || positionS <= 0) return;
  try {
    void fetch("/api/enh/progress/" + encodeURIComponent(videoId), {
      method: "PUT",
      credentials: "same-origin",
      keepalive: true,
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ positionS, durationS: Number.isFinite(durationS) ? durationS : 0 }),
    }).catch(() => undefined);
  } catch { /* ignore */ }
}

export type EnhSubtitleItem = {
  name: string;
  label: string;
  language?: string;
  ext: string;
  type: string;
  url: string;
  source: string;
};

export function searchEnhSubtitles(videoId: string, q: string): Promise<EnhSubtitleItem[]> {
  return getJSON<EnhSubtitleItem[]>("/api/enh/subtitles/" + encodeURIComponent(videoId) + "/search?q=" + encodeURIComponent(q));
}
export type EnhDanmakuItem = { time: number; mode: number; color: string; text: string };
export type EnhDanmakuResponse = {
  bound: boolean;
  items: EnhDanmakuItem[];
  count: number;
  cachedAt: number;
  stale: boolean;
  source: { animeTitle: string; episodeTitle: string; episodeId: string } | null;
};
export type EnhDanmakuSearchItem = {
  episodeId: string;
  animeId: string;
  animeTitle: string;
  episodeTitle: string;
  provider: string;
  danmakuCount: number;
};

export function fetchEnhDanmaku(videoId: string, refresh = false): Promise<EnhDanmakuResponse> {
  return getJSON<EnhDanmakuResponse>("/api/enh/danmaku/" + encodeURIComponent(videoId) + (refresh ? "?refresh=1" : ""));
}
export function searchEnhDanmaku(q: string): Promise<EnhDanmakuSearchItem[]> {
  return getJSON<EnhDanmakuSearchItem[]>("/api/enh/danmaku/search?q=" + encodeURIComponent(q));
}
export function bindEnhDanmaku(videoId: string, body: { episodeId: string; animeId?: string; animeTitle?: string; episodeTitle?: string }): Promise<{ ok?: boolean }> {
  return getJSON("/api/enh/danmaku/" + encodeURIComponent(videoId) + "/bind", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
}
export function fetchEnhSeries(videoId: string): Promise<EnhTvDetail> {
  return getJSON<EnhTvDetail>("/api/enh/series/" + encodeURIComponent(videoId));
}
export type EnhFolderDrive = {
  id: string;
  kind: string;
  name: string;
  videoCount: number;
};
export type EnhFolderEntry = {
  name: string;
  path: string;
  videoCount: number;
  folderCount: number;
  seriesVideoId: string;
};
export type EnhFolderFile = {
  videoId: string;
  fileName: string;
  title: string;
  dirPath: string;
  mediaType: string;
  tmdbId: number;
  titleCn: string;
  matchStatus: string;
  season: number;
  episode: number;
  posterUrl: string;
  thumbUrl: string;
  publishedAt: number;
  sizeBytes: number;
  durationSeconds: number;
};
export type EnhFolderResponse = {
  drives: EnhFolderDrive[];
  driveId: string;
  path: string;
  folders: EnhFolderEntry[];
  files: EnhFolderFile[];
};

export function fetchEnhFolders(drive?: string, path?: string): Promise<EnhFolderResponse> {
  const query = new URLSearchParams();
  if (drive) query.set("drive", drive);
  if (path) query.set("path", path);
  const suffix = query.toString() ? "?" + query.toString() : "";
  return getJSON<EnhFolderResponse>("/api/enh/folders" + suffix);
}
export type EnhContinueItem = {
  videoId: string;
  title: string;
  mediaType: string;
  tmdbId: number;
  year: number;
  season: number;
  episode: number;
  posterUrl: string;
  backdropUrl: string;
  positionS: number;
  durationS: number;
  progress: number;
  updatedAt: number;
};

export function fetchEnhContinue(): Promise<EnhContinueItem[]> {
  return getJSON<EnhContinueItem[]>("/api/enh/continue");
}
export function fetchEnhHistory(): Promise<EnhContinueItem[]> {
  return getJSON<EnhContinueItem[]>("/api/enh/history");
}
export function deleteEnhHistory(videoId: string): Promise<{ ok: boolean }> {
  return getJSON<{ ok: boolean }>("/api/enh/history/" + encodeURIComponent(videoId), { method: "DELETE" });
}
export function clearEnhHistory(): Promise<{ ok: boolean }> {
  return getJSON<{ ok: boolean }>("/api/enh/history", { method: "DELETE" });
}
export type EnhPanSouItem = {
  note: string;
  url: string;
  password: string;
  datetime: string;
  source: string;
};
export type EnhPanSouSearchResponse = { items: EnhPanSouItem[]; total: number };
export type EnhPanSouTransferResponse = {
  ok: boolean;
  folderPath: string;
  folderId: string;
  savedCount: number;
  scanScheduled: boolean;
};

export function searchPanSou(q: string): Promise<EnhPanSouSearchResponse> {
  return getJSON<EnhPanSouSearchResponse>("/api/enh/pansou/search?q=" + encodeURIComponent(q));
}
export function transferPanSou(body: { url: string; password?: string; title?: string }): Promise<EnhPanSouTransferResponse> {
  return getJSON<EnhPanSouTransferResponse>("/admin/api/enh/pansou/transfer", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
}
export type EnhDiscoverItem = {
  id: string;
  title: string;
  subtitle: string;
  year: string;
  type: string;
  rating: number;
  posterUrl: string;
  url: string;
};
export type EnhDiscoverResponse = { category: string; label: string; total: number; items: EnhDiscoverItem[] };
export type EnhVariant = { videoId: string; title: string; fileName: string; sizeBytes: number; quality: string };

export function fetchEnhDiscover(category: string, start = 0): Promise<EnhDiscoverResponse> {
  return getJSON<EnhDiscoverResponse>("/api/enh/discover?category=" + encodeURIComponent(category) + "&start=" + start);
}
export function fetchEnhVariants(videoId: string): Promise<EnhVariant[]> {
  return getJSON<EnhVariant[]>("/api/enh/variants/" + encodeURIComponent(videoId));
}
export type EnhFollowItem = { key: string; title: string; currentCount: number; lastSeen: number; newCount: number; updatedAt: number };
export function fetchEnhFollows(): Promise<EnhFollowItem[]> {
  return getJSON<EnhFollowItem[]>("/api/enh/follow");
}
export function followEnhSeries(body: { key: string; title?: string; episodeCount?: number }): Promise<{ ok: boolean; key: string; lastSeen: number }> {
  return getJSON("/api/enh/follow", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) });
}
export function unfollowEnhSeries(key: string): Promise<{ ok: boolean }> {
  return getJSON("/api/enh/follow/" + encodeURIComponent(key), { method: "DELETE" });
}