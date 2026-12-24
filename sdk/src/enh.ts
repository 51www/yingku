import type { Transport } from "./http.js";
import type { Schema } from "./contract.js";

export type EnhStatus = Schema<"enhStatus">;
export type EnhSettings = Schema<"enhSettings">;
export type EnhSettingsUpdate = Schema<"enhSettingsUpdate">;
export type EnhPendingItem = Schema<"enhPendingItem">;
export type EnhCandidate = Schema<"enhCandidate">;
export type EnhDoubanCandidate = Schema<"enhDoubanCandidate">;
export type EnhScrapeRequest = Schema<"enhScrapeRequest">;
export type EnhScrapeResponse = Schema<"enhScrapeResponse">;
export type EnhBindRequest = Schema<"enhBindRequest">;
export type EnhBindResult = Schema<"enhBindResult">;
export type EnhWallItem = Schema<"enhWallItem">;
export type EnhWallResponse = Schema<"enhWallResponse">;
export type EnhContinueItem = Schema<"enhContinueItem">;
export type EnhDiscoverItem = Schema<"enhDiscoverItem">;
export type EnhDiscoverResponse = Schema<"enhDiscoverResponse">;
export type EnhVariant = Schema<"enhVariant">;
export type EnhFollowItem = Schema<"enhFollowItem">;
export type EnhFollowRequest = Schema<"enhFollowRequest">;
export type EnhPanSouItem = Schema<"enhPanSouItem">;
export type EnhPanSouSearchResponse = Schema<"enhPanSouSearchResponse">;
export type EnhPanSouTransferRequest = Schema<"enhPanSouTransferRequest">;
export type EnhPanSouTransferResponse = Schema<"enhPanSouTransferResponse">;
export type EnhMediaDetail = Schema<"enhMediaDetail">;
export type EnhSkip = Schema<"enhSkip">;
export type EnhSkipRequest = Schema<"enhSkipRequest">;
export type EnhProgress = Schema<"enhProgress">;
export type EnhProgressRequest = Schema<"enhProgressRequest">;
export type EnhDanmakuItem = Schema<"enhDanmakuItem">;
export type EnhSubtitleItem = Schema<"SubtitleDTO">;
export type EnhDanmakuResponse = Schema<"enhDanmakuResponse">;
export type EnhDanmakuSearchItem = Schema<"enhDanmakuSearchItem">;
export type EnhDanmakuBindRequest = Schema<"enhDanmakuBindRequest">;
export type EnhDanmakuBind = Schema<"enhDanmakuBind">;
export type EnhTvDetail = Schema<"enhTvDetail">;
export type EnhFolderDrive = Schema<"enhFolderDrive">;
export type EnhFolderEntry = Schema<"enhFolderEntry">;
export type EnhFolderFile = Schema<"enhFolderFile">;
export type EnhFolderResponse = Schema<"enhFolderResponse">;

export function createEnhClient(http: Transport) {
  return {
    wall: (params: { page?: number; size?: number; type?: string; genre?: string; sort?: string; q?: string } = {}) => {
      const query = new URLSearchParams();
      if (params.page) query.set("page", String(params.page));
      if (params.size) query.set("size", String(params.size));
      if (params.type) query.set("type", params.type);
      if (params.genre) query.set("genre", params.genre);
      if (params.sort) query.set("sort", params.sort);
      if (params.q) query.set("q", params.q);
      const suffix = query.toString() ? "?" + query.toString() : "";
      return http.request<EnhWallResponse>("/api/enh/wall" + suffix);
    },
    status: () => http.request<EnhStatus>("/api/enh/status"),
    continueWatching: () => http.request<EnhContinueItem[]>("/api/enh/continue"),
    history: () => http.request<EnhContinueItem[]>("/api/enh/history"),
    listFollows: () => http.request<EnhFollowItem[]>("/api/enh/follow"),
    followSeries: (body: EnhFollowRequest) => http.request<{ ok: boolean; key: string; lastSeen: number }>("/api/enh/follow", { method: "POST", body: JSON.stringify(body) }),
    unfollowSeries: (key: string) => http.request<{ ok: boolean }>("/api/enh/follow/" + encodeURIComponent(key), { method: "DELETE" }),
    discover: (category = "movie_hot", start = 0) => http.request<EnhDiscoverResponse>("/api/enh/discover?category=" + encodeURIComponent(category) + "&start=" + start),
    variants: (videoId: string) => http.request<EnhVariant[]>("/api/enh/variants/" + encodeURIComponent(videoId)),
    poster: (u: string) => http.request<unknown>("/api/enh/poster?u=" + encodeURIComponent(u)),
    searchPanSou: (q: string) => http.request<EnhPanSouSearchResponse>("/api/enh/pansou/search?q=" + encodeURIComponent(q)),
    transferPanSou: (body: EnhPanSouTransferRequest) => http.request<EnhPanSouTransferResponse>("/admin/api/enh/pansou/transfer", { method: "POST", body: JSON.stringify(body) }),
    deleteHistory: (videoId: string) => http.request<{ ok: boolean }>("/api/enh/history/" + encodeURIComponent(videoId), { method: "DELETE" }),
    clearHistory: () => http.request<{ ok: boolean }>("/api/enh/history", { method: "DELETE" }),
    tv: (tmdbId: number) => http.request<EnhTvDetail>("/api/enh/tv/" + tmdbId),
    series: (videoId: string) => http.request<EnhTvDetail>("/api/enh/series/" + encodeURIComponent(videoId)),
    folders: (params: { drive?: string; path?: string } = {}) => {
      const query = new URLSearchParams();
      if (params.drive) query.set("drive", params.drive);
      if (params.path) query.set("path", params.path);
      const suffix = query.toString() ? "?" + query.toString() : "";
      return http.request<EnhFolderResponse>("/api/enh/folders" + suffix);
    },
    searchSubtitles: (videoId: string, q: string) =>
      http.request<EnhSubtitleItem[]>("/api/enh/subtitles/" + encodeURIComponent(videoId) + "/search?q=" + encodeURIComponent(q)),
    searchDanmaku: (q: string) => http.request<EnhDanmakuSearchItem[]>("/api/enh/danmaku/search?q=" + encodeURIComponent(q)),
    bindDanmaku: (videoId: string, body: EnhDanmakuBindRequest) =>
      http.request<EnhDanmakuBind>("/api/enh/danmaku/" + encodeURIComponent(videoId) + "/bind", { method: "POST", body: JSON.stringify(body) }),
    unbindDanmaku: (videoId: string) =>
      http.request<{ ok: boolean }>("/api/enh/danmaku/" + encodeURIComponent(videoId) + "/bind", { method: "DELETE" }),
    getDanmaku: (videoId: string, refresh = false) =>
      http.request<EnhDanmakuResponse>("/api/enh/danmaku/" + encodeURIComponent(videoId) + (refresh ? "?refresh=1" : "")),
    cleanCache: () => http.request<{ deleted: number }>("/admin/api/enh/cache/clean", { method: "POST" }),
    media: (videoId: string) => http.request<EnhMediaDetail>("/api/enh/media/" + encodeURIComponent(videoId)),
    putSkip: (videoId: string, body: EnhSkipRequest) =>
      http.request<EnhSkip>("/api/enh/skip/" + encodeURIComponent(videoId), { method: "PUT", body: JSON.stringify(body) }),
    putProgress: (videoId: string, body: EnhProgressRequest) =>
      http.request<EnhProgress>("/api/enh/progress/" + encodeURIComponent(videoId), { method: "PUT", body: JSON.stringify(body) }),
    getSettings: () => http.request<EnhSettings>("/admin/api/enh/settings"),
    updateSettings: (body: EnhSettingsUpdate) =>
      http.request<EnhSettings>("/admin/api/enh/settings", { method: "PUT", body: JSON.stringify(body) }),
    listPending: () => http.request<EnhPendingItem[]>("/admin/api/enh/pending"),
    searchDouban: (q: string) =>
      http.request<EnhDoubanCandidate[]>("/admin/api/enh/douban/search?q=" + encodeURIComponent(q)),
    searchTMDB: (params: { q: string; year?: number; type?: string }) => {
      const query = new URLSearchParams({ q: params.q });
      if (params.year) query.set("year", String(params.year));
      if (params.type) query.set("type", params.type);
      return http.request<EnhCandidate[]>("/admin/api/enh/tmdb/search?" + query.toString());
    },
    scrapeBatch: (body: EnhScrapeRequest) =>
      http.request<EnhScrapeResponse>("/admin/api/enh/scrape/batch", { method: "POST", body: JSON.stringify(body) }),
    bindMedia: (videoId: string, body: EnhBindRequest) =>
      http.request<EnhBindResult>("/admin/api/enh/media/" + encodeURIComponent(videoId) + "/bind", {
        method: "PUT",
        body: JSON.stringify(body),
      }),
    unbindMedia: (videoId: string) =>
      http.request<{ ok: boolean }>("/admin/api/enh/media/" + encodeURIComponent(videoId) + "/bind", { method: "DELETE" }),
  };
}