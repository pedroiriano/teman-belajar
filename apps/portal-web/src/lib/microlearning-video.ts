export function microlearningVideoSource(value: string, start = 0): { kind: "embed" | "file"; url: string } | null {
  try {
    const url = new URL(value);
    if (url.protocol !== "https:" || url.username || url.password) return null;
    const host = url.hostname.toLowerCase();
    if (["youtube.com", "www.youtube.com", "m.youtube.com", "youtu.be", "www.youtube-nocookie.com"].includes(host)) {
      const id = host === "youtu.be" ? url.pathname.slice(1) : url.pathname === "/watch" ? url.searchParams.get("v") : url.pathname.match(/^\/(?:embed|shorts)\/([^/]+)/)?.[1];
      if (!id || !/^[A-Za-z0-9_-]{11}$/.test(id)) return null;
      return { kind: "embed", url: `https://www.youtube-nocookie.com/embed/${id}?start=${Math.max(0, Math.floor(start))}` };
    }
    if (["vimeo.com", "www.vimeo.com", "player.vimeo.com"].includes(host)) {
      const id = url.pathname.match(/^\/(?:video\/)?(\d{1,16})\/?$/)?.[1];
      if (!id) return null;
      return { kind: "embed", url: `https://player.vimeo.com/video/${id}?dnt=1#t=${Math.max(0, Math.floor(start))}s` };
    }
    return { kind: "file", url: url.toString() };
  } catch { return null; }
}
