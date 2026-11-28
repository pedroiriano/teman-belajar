import type { ReactNode } from "react";
import { MarkdownImage } from "@/components/markdown-image";

function mediaPreviewURL(value: string) { return /^(https?:\/\/|\/(?!\/)|#)/i.test(value.trim()) ? value.trim() : "#"; }

/**
 * Zero-dependency public Markdown renderer, aligned with the existing editor.
 * Images keep browser events inside MarkdownImage; article rendering stays server-side.
 * Supports: headings, bold, italic, inline code, links, images, bullet/numbered lists,
 * code fences, blockquotes, horizontal rules, and paragraphs.
 */

/* ── Inline parsing ────────────────────────────────────────────── */

function markdownLabel(value: string) { return value.replace(/\\([\\[\]])/g, "$1"); }

function parseInline(text: string): ReactNode[] {
  const nodes: ReactNode[] = [];
  const pattern = /!\[((?:\\.|[^\]])*)\]\(([^)]+)\)|\[((?:\\.|[^\]])+)\]\(([^)]+)\)|`([^`]+)`|\*\*(.+?)\*\*|__(.+?)__|\*(.+?)\*|_(.+?)_/g;
  let cursor = 0;
  for (const match of text.matchAll(pattern)) {
    if (match.index > cursor) nodes.push(text.slice(cursor, match.index));
    const key = match.index;
    if (match[1] !== undefined) {
      nodes.push(<span key={key} className="inline-block">
        <MarkdownImage key={match[2]} src={mediaPreviewURL(match[2])} alt={markdownLabel(match[1])} />
      </span>);
    } else if (match[3] !== undefined) {
      nodes.push(<a key={key} href={mediaPreviewURL(match[4])} className="text-[var(--portal-primary)] underline underline-offset-2" target="_blank" rel="noopener noreferrer">{markdownLabel(match[3])}</a>);
    } else if (match[5] !== undefined) {
      nodes.push(<code key={key} className="rounded bg-slate-100 dark:bg-slate-800 px-1.5 py-0.5 font-mono text-sm">{match[5]}</code>);
    } else if (match[6] !== undefined || match[7] !== undefined) {
      nodes.push(<strong key={key}>{parseInline(match[6] ?? match[7])}</strong>);
    } else {
      nodes.push(<em key={key}>{parseInline(match[8] ?? match[9])}</em>);
    }
    cursor = match.index + match[0].length;
  }
  if (cursor < text.length) nodes.push(text.slice(cursor));
  return nodes;
}

/* ── Heading ID generation ─────────────────────────────────────── */

function headingId(text: string, index: number): string {
  const slug = text
    .toLowerCase()
    .normalize("NFKD")
    .replace(/[^a-z0-9\s-]/g, "")
    .trim()
    .replace(/\s+/g, "-")
    .slice(0, 72);
  return `${slug || "bagian"}-${index + 1}`;
}

/* ── Block-level parser ────────────────────────────────────────── */

interface ParsedBlock {
  sourceIndex: number;
  type: "heading" | "bullet" | "numbered" | "code" | "blockquote" | "hr" | "image" | "paragraph" | "empty";
  content: string;
  level?: number;
  lines?: string[];
}

function parseBlocks(content: string): ParsedBlock[] {
  const lines = content.split("\n");
  const blocks: ParsedBlock[] = [];
  let i = 0;

  while (i < lines.length) {
    const line = lines[i];
    const sourceIndex = i;

    // Code fence ```
    if (line.trim().startsWith("```")) {
      const codeLines: string[] = [];
      i++;
      while (i < lines.length && !lines[i].trim().startsWith("```")) {
        codeLines.push(lines[i]);
        i++;
      }
      i++; // skip closing ```
      blocks.push({ sourceIndex, type: "code", content: codeLines.join("\n") });
      continue;
    }

    // Heading # ## ###
    const headingMatch = line.match(/^(#{1,3})\s+(.+)$/);
    if (headingMatch) {
      blocks.push({ sourceIndex,
        type: "heading",
        content: headingMatch[2].trim(),
        level: headingMatch[1].length,
      });
      i++;
      continue;
    }

    // Horizontal rule ---  ***  ___
    if (/^([-*_])\1{2,}\s*$/.test(line.trim())) {
      blocks.push({ sourceIndex, type: "hr", content: "" });
      i++;
      continue;
    }

    // Blockquote >
    if (line.startsWith("> ") || line === ">") {
      const quoteLines: string[] = [];
      while (i < lines.length && (lines[i].startsWith("> ") || lines[i] === ">")) {
        quoteLines.push(lines[i].replace(/^>\s?/, ""));
        i++;
      }
      blocks.push({ sourceIndex, type: "blockquote", content: quoteLines.join("\n"), lines: quoteLines });
      continue;
    }

    // Bullet list - or *
    if (/^[-*]\s+/.test(line)) {
      const listLines: string[] = [];
      while (i < lines.length && /^[-*]\s+/.test(lines[i])) {
        listLines.push(lines[i].replace(/^[-*]\s+/, ""));
        i++;
      }
      blocks.push({ sourceIndex, type: "bullet", content: "", lines: listLines });
      continue;
    }

    // Numbered list 1. 2. etc.
    if (/^\d+\.\s+/.test(line)) {
      const listLines: string[] = [];
      while (i < lines.length && /^\d+\.\s+/.test(lines[i])) {
        listLines.push(lines[i].replace(/^\d+\.\s+/, ""));
        i++;
      }
      blocks.push({ sourceIndex, type: "numbered", content: "", lines: listLines });
      continue;
    }

    // Full-line image ![alt](url)
    const imgMatch = line.trim().match(/^!\[((?:\\.|[^\]])*)\]\(([^)]+)\)$/);
    if (imgMatch) {
      blocks.push({ sourceIndex, type: "image", content: imgMatch[2], lines: [markdownLabel(imgMatch[1])] });
      i++;
      continue;
    }

    // Empty line
    if (line.trim() === "") {
      blocks.push({ sourceIndex, type: "empty", content: "" });
      i++;
      continue;
    }

    // Paragraph (default)
    blocks.push({ sourceIndex, type: "paragraph", content: line });
    i++;
  }

  return blocks;
}

export type MarkdownHeading = { id: string; text: string; level: 2 | 3 };
export function extractMarkdownHeadings(content: string): MarkdownHeading[] {
  return parseBlocks(content).flatMap(block => block.type === "heading" && (block.level === 2 || block.level === 3) ? [{ id: headingId(block.content, block.sourceIndex), text: block.content, level: block.level }] : []);
}

/* ── React component ───────────────────────────────────────────── */

export function MarkdownRenderer({ content }: { content: string }) {
  if (!content) {
    return (
      <div className="flex items-center justify-center py-12 text-sm text-slate-400 dark:text-slate-500 italic">
        Pratinjau akan muncul di sini saat Anda mulai menulis…
      </div>
    );
  }

  const blocks = parseBlocks(content);

  return (
    <div className="prose prose-slate dark:prose-invert max-w-none text-sm leading-7 text-slate-700 dark:text-slate-300 space-y-3">
      {blocks.map((block, i) => {
        switch (block.type) {
          case "heading": {
            const id = headingId(block.content, block.sourceIndex);
            if (block.level === 1)
              return <h1 key={i} id={id} className="text-2xl font-black text-slate-900 dark:text-white pt-4 pb-1 border-b border-slate-200 dark:border-slate-800">{block.content}</h1>;
            if (block.level === 2)
              return <h2 key={i} id={id} className="scroll-mt-28 text-xl font-black text-slate-900 dark:text-white pt-3">{block.content}</h2>;
            return <h3 key={i} id={id} className="scroll-mt-28 text-lg font-extrabold text-slate-900 dark:text-white pt-2">{block.content}</h3>;
          }

          case "bullet":
            return (
              <ul key={i} className="ml-5 list-disc space-y-1 marker:text-[var(--portal-primary)]">
                {block.lines?.map((item, j) => (
                  <li key={j} className="pl-1">{parseInline(item)}</li>
                ))}
              </ul>
            );

          case "numbered":
            return (
              <ol key={i} className="ml-5 list-decimal space-y-1 marker:text-sky-600 marker:font-bold">
                {block.lines?.map((item, j) => (
                  <li key={j} className="pl-1">{parseInline(item)}</li>
                ))}
              </ol>
            );

          case "code":
            return (
              <pre key={i} className="overflow-x-auto rounded-xl border border-slate-200 dark:border-slate-800 bg-slate-50 dark:bg-slate-900 p-4 text-[13px] font-mono leading-6 text-slate-800 dark:text-slate-200">
                <code>{block.content}</code>
              </pre>
            );

          case "blockquote":
            return (
              <blockquote key={i} className="border-l-4 border-sky-400 dark:border-sky-600 bg-sky-50/50 dark:bg-sky-950/20 rounded-r-lg pl-4 pr-3 py-2.5 text-slate-600 dark:text-slate-400 italic">
                {block.lines?.map((line, j) => (
                  <p key={j}>{parseInline(line)}</p>
                ))}
              </blockquote>
            );

          case "hr":
            return <hr key={i} className="border-slate-200 dark:border-slate-800 my-4" />;

          case "image":
            return (
              <figure key={i} className="my-4">
                <MarkdownImage key={block.content} src={mediaPreviewURL(block.content)} alt={block.lines?.[0] || ""} />
                {block.lines?.[0] && (
                  <figcaption className="text-center text-xs text-slate-500 dark:text-slate-400 mt-2">
                    {block.lines[0]}
                  </figcaption>
                )}
              </figure>
            );

          case "empty":
            return <div key={i} className="h-2" />;

          case "paragraph":
          default:
            return (
              <p key={i} className="leading-7">
                {parseInline(block.content)}
              </p>
            );
        }
      })}
    </div>
  );
}
