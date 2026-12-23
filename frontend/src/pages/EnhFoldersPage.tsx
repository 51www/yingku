import { useEffect, useMemo, useState } from "react";
import { Link, useSearchParams } from "react-router";
import { fetchEnhFolders, fetchEnhStatus, type EnhFolderFile, type EnhFolderResponse } from "@/lib/enhApi";
import "@/styles/enh-wall.css";

function formatSize(bytes: number): string {
  if (!Number.isFinite(bytes) || bytes <= 0) return "";
  const units = ["B", "KB", "MB", "GB", "TB"];
  let value = bytes;
  let idx = 0;
  while (value >= 1024 && idx < units.length - 1) {
    value /= 1024;
    idx += 1;
  }
  return (value >= 100 || idx === 0 ? value.toFixed(0) : value.toFixed(1)) + " " + units[idx];
}

function fileTarget(file: EnhFolderFile): string {
  if (file.mediaType === "movie") {
    return "/wall/play/" + encodeURIComponent(file.videoId);
  }
  if (file.tmdbId > 0) {
    return "/wall/tv/" + file.tmdbId;
  }
  return "/wall/series/" + encodeURIComponent(file.videoId);
}

function fileTitle(file: EnhFolderFile): string {
  return (file.titleCn || file.title || file.fileName || "未命名视频").trim();
}

function fileTypeLabel(file: EnhFolderFile): string {
  if (file.mediaType === "tv") return "剧集";
  if (file.mediaType === "movie") return "电影";
  return "未分类";
}

function FolderIcon() {
  return (
    <svg viewBox="0 0 24 24" width="22" height="22" fill="none" stroke="currentColor" strokeWidth="1.7" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <path d="M3 7.5A1.5 1.5 0 0 1 4.5 6h4.2l2 2.2h8.8A1.5 1.5 0 0 1 21 9.7v7.8A1.5 1.5 0 0 1 19.5 19h-15A1.5 1.5 0 0 1 3 17.5z" />
    </svg>
  );
}

export default function EnhFoldersPage() {
  const [searchParams, setSearchParams] = useSearchParams();
  const driveParam = searchParams.get("drive") || "";
  const pathParam = searchParams.get("path") || "";

  const [enabled, setEnabled] = useState<boolean | null>(null);
  const [data, setData] = useState<EnhFolderResponse | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    let active = true;
    fetchEnhStatus()
      .then((status) => { if (active) setEnabled(status.enabled); })
      .catch((err: unknown) => {
        if (active) {
          setEnabled(false);
          setError(err instanceof Error ? err.message : "增强服务不可用");
        }
      });
    return () => { active = false; };
  }, []);

  useEffect(() => {
    if (!enabled) return;
    let active = true;
    setLoading(true);
    setError("");
    fetchEnhFolders(driveParam || undefined, pathParam || undefined)
      .then((res) => { if (active) setData(res); })
      .catch((err: unknown) => { if (active) setError(err instanceof Error ? err.message : "加载目录失败"); })
      .finally(() => { if (active) setLoading(false); });
    return () => { active = false; };
  }, [enabled, driveParam, pathParam]);

  const activeDrive = data?.driveId || driveParam;
  const currentPath = data?.path ?? pathParam;

  const crumbs = useMemo(() => {
    const parts = currentPath ? currentPath.split("/").filter(Boolean) : [];
    const list: Array<{ name: string; path: string }> = [];
    let acc = "";
    for (const part of parts) {
      acc = acc ? acc + "/" + part : part;
      list.push({ name: part, path: acc });
    }
    return list;
  }, [currentPath]);

  function openPath(nextPath: string) {
    const params = new URLSearchParams();
    if (activeDrive) params.set("drive", activeDrive);
    if (nextPath) params.set("path", nextPath);
    setSearchParams(params);
  }

  function switchDrive(id: string) {
    const params = new URLSearchParams();
    if (id) params.set("drive", id);
    setSearchParams(params);
  }

  if (enabled === null) {
    return <div className="enh-page enh-state">正在打开影库…</div>;
  }
  if (!enabled) {
    return (
      <div className="enh-page enh-state">
        <h1>影库增强未开启</h1>
        <p>{error || "请在配置文件的 enhance.enable 开启后重启服务。"}</p>
      </div>
    );
  }

  const drives = data?.drives || [];
  const folders = data?.folders || [];
  const files = data?.files || [];
  const activeDriveInfo = drives.find((d) => d.id === activeDrive);
  const rootLabel = activeDriveInfo?.name || "全部资源";

  return (
    <div className="enh-page enh-folders-page">
      <div className="enh-body">
        <div className="enh-manage__head">
          <div>
            <h1>文件目录</h1>
            <p>按网盘原始目录浏览资源，点击视频或剧集入口进入剧集页面</p>
          </div>
          <div className="enh-folders-actions">
            <Link className="enh-btn enh-btn--ghost" to="/wall">返回海报墙</Link>
            <Link className="enh-btn enh-btn--ghost" to="/wall/manage">去整理</Link>
          </div>
        </div>

        {drives.length > 0 && (
          <div className="enh-folder-drives" role="tablist" aria-label="选择网盘">
            {drives.map((drive) => (
              <button
                key={drive.id}
                type="button"
                role="tab"
                aria-selected={drive.id === activeDrive}
                className={"enh-folder-drive" + (drive.id === activeDrive ? " is-active" : "")}
                onClick={() => switchDrive(drive.id)}
              >
                <span>{drive.name || drive.id}</span>
                <em>{drive.videoCount}</em>
              </button>
            ))}
          </div>
        )}

        <nav className="enh-breadcrumb" aria-label="目录路径">
          <button type="button" className="enh-crumb" onClick={() => openPath("")}>
            {rootLabel}
          </button>
          {crumbs.map((crumb, index) => (
            <span className="enh-crumb-wrap" key={crumb.path}>
              <span className="enh-crumb-sep">/</span>
              <button
                type="button"
                className={"enh-crumb" + (index === crumbs.length - 1 ? " is-current" : "")}
                onClick={() => openPath(crumb.path)}
              >
                {crumb.name}
              </button>
            </span>
          ))}
        </nav>

        <div className="enh-folder-summary">
          <span>{folders.length} 个文件夹</span>
          <span>{files.length} 个视频</span>
          {activeDriveInfo?.kind && <span>{activeDriveInfo.kind}</span>}
        </div>

        {error && <div className="enh-error">{error}</div>}

        {loading ? (
          <div className="enh-empty">正在加载目录…</div>
        ) : folders.length === 0 && files.length === 0 ? (
          <div className="enh-empty">
            <strong>{currentPath ? "这个目录里没有可显示的视频" : "网盘里还没有视频资源"}</strong>
            <span>完成网盘扫描后，原始目录结构会显示在这里。</span>
          </div>
        ) : (
          <>
            {folders.length > 0 && (
              <section className="enh-folder-section">
                <h2>文件夹</h2>
                <div className="enh-folder-grid">
                  {folders.map((folder) => (
                    <div className="enh-folder-card" key={folder.path}>
                      <button type="button" className="enh-folder-main" onClick={() => openPath(folder.path)}>
                        <span className="enh-folder-icon"><FolderIcon /></span>
                        <span className="enh-folder-info">
                          <strong title={folder.name}>{folder.name}</strong>
                          <span>
                            {folder.folderCount > 0 && folder.folderCount + " 个目录 · "}
                            {folder.videoCount} 个视频
                          </span>
                        </span>
                      </button>
                      {folder.seriesVideoId && (
                        <Link
                          className="enh-folder-series"
                          to={"/wall/series/" + encodeURIComponent(folder.seriesVideoId)}
                          title="进入剧集页面"
                        >
                          剧集
                        </Link>
                      )}
                    </div>
                  ))}
                </div>
              </section>
            )}

            {files.length > 0 && (
              <section className="enh-folder-section">
                <h2>视频文件</h2>
                <div className="enh-file-list">
                  {files.map((file) => {
                    const title = fileTitle(file);
                    const epLabel = file.season > 0 || file.episode > 0
                      ? "S" + String(file.season || 1).padStart(2, "0") + "E" + String(file.episode || 0).padStart(2, "0")
                      : "";
                    const size = formatSize(file.sizeBytes);
                    return (
                      <Link className="enh-file-card" key={file.videoId} to={fileTarget(file)}>
                        <span className="enh-file-thumb">
                          <span className="enh-file-fallback">{title.slice(0, 1) || "影"}</span>
                          {(file.thumbUrl || file.posterUrl) && (
                            <img
                              src={file.thumbUrl || file.posterUrl}
                              alt=""
                              loading="lazy"
                              onError={(event) => {
                                const img = event.currentTarget;
                                if (file.posterUrl && img.getAttribute("src") !== file.posterUrl) {
                                  img.src = file.posterUrl;
                                } else {
                                  img.style.display = "none";
                                }
                              }}
                            />
                          )}
                          <span className="enh-file-type">{fileTypeLabel(file)}</span>
                        </span>
                        <span className="enh-file-main">
                          <strong title={title}>{title}</strong>
                          <span className="enh-file-name" title={file.fileName}>{file.fileName}</span>
                          <span className="enh-file-meta">
                            {epLabel && <em>{epLabel}</em>}
                            {size && <em>{size}</em>}
                            {(file.matchStatus === "pending" || file.matchStatus === "failed") && <em>待整理</em>}
                          </span>
                        </span>
                        <span className="enh-file-go">{file.mediaType === "movie" ? "播放" : "选集"} ›</span>
                      </Link>
                    );
                  })}
                </div>
              </section>
            )}
          </>
        )}
      </div>
    </div>
  );
}
