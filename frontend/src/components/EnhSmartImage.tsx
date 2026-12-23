import { useEffect, useState } from "react";

type EnhSmartImageProps = {
  sources: Array<string | undefined | null>;
  fallback: string;
  alt?: string;
  loading?: "lazy" | "eager";
  className?: string;
};

function resolveImageSource(src: string): string {
  if (!/^https?:\/\//i.test(src)) return src;
  try {
    const host = new URL(src).hostname.toLowerCase();
    if (host === "doubanio.com" || host.endsWith(".doubanio.com") || host === "image.tmdb.org" || host.endsWith(".tmdb.org")) {
      return "/api/enh/poster?u=" + encodeURIComponent(src);
    }
  } catch {
    return src;
  }
  return src;
}

export function EnhSmartImage({ sources, fallback, alt = "", loading = "lazy", className }: EnhSmartImageProps) {
  const list = Array.from(new Set(sources.filter((value): value is string => Boolean(value && value.trim()))));
  const key = list.join("|");
  const [index, setIndex] = useState(0);

  useEffect(() => {
    setIndex(0);
  }, [key]);

  const src = index < list.length ? resolveImageSource(list[index]) : fallback;
  return (
    <img
      src={src}
      alt={alt}
      loading={loading}
      className={className}
      onError={() => {
        if (index < list.length) setIndex(index + 1);
      }}
    />
  );
}
