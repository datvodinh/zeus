import type { PullVm, ThreadVm } from "@app/client";
import { Fragment, type ReactNode } from "react";
import { CopyButton } from "../components/form/CopyButton.tsx";
import { type Block, blocks } from "./markdownBlocks.ts";
import { tagged } from "./tagged.tsx";

interface At {
  threads: ThreadVm[];
  pulls: PullVm[];
  base: string;
}

// Code first, so marks inside it stay as typed; then links, an address typed bare, bold, italic and strike.
const mark =
  /`([^`\n]+)`|\b(https?:\/\/[^\s<>()]*[^\s<>().,;:!?'"])|\[([^\]\n]+)\]\((https?:[^)\s]+)\)|\*\*([^\n]+?)\*\*|__([^\n]+?)__|\*([^*\s][^*\n]*?)\*|\b_([^_\s][^_\n]*?)_\b|~~([^\n]+?)~~/g;

/** The inline marks of one stretch of words: code, links, bold, italic and strike. */
function inline(text: string, key: string): ReactNode[] {
  const out: ReactNode[] = [];
  let at = 0;
  let n = 0;
  for (const m of text.matchAll(mark)) {
    if (m.index > at) out.push(text.slice(at, m.index));
    const k = `${key}.${n++}`;
    if (m[1] !== undefined) out.push(<code key={k}>{m[1]}</code>);
    else if (m[2] !== undefined)
      // A bare address reads as code and opens like a link.
      out.push(
        <a key={k} className="md-url" href={m[2]} target="_blank" rel="noreferrer">
          <code>{m[2]}</code>
        </a>,
      );
    else if (m[3] !== undefined)
      out.push(
        <a key={k} href={m[4]} target="_blank" rel="noreferrer">
          {inline(m[3], k)}
        </a>,
      );
    else if (m[5] !== undefined || m[6] !== undefined)
      out.push(<strong key={k}>{inline(m[5] ?? m[6] ?? "", k)}</strong>);
    else if (m[7] !== undefined || m[8] !== undefined)
      out.push(<em key={k}>{inline(m[7] ?? m[8] ?? "", k)}</em>);
    else out.push(<s key={k}>{inline(m[9] ?? "", k)}</s>);
    at = m.index + m[0].length;
  }
  if (at < text.length) out.push(text.slice(at));
  return out;
}

/** Words with their tags (threads, pull requests, commits) and their inline marks. */
function words(text: string, at: At | undefined, key: string): ReactNode {
  const parts = at ? tagged(text, at) : text;
  if (typeof parts === "string") return inline(parts, key);
  if (!Array.isArray(parts)) return parts;
  return parts.map((p, i) =>
    typeof p === "string" ? <Fragment key={i}>{inline(p, `${key}.${i}`)}</Fragment> : p,
  );
}

/** Where a document's picture is: its own file's address, or undefined for one it does not hold. */
export type Pictures = (src: string) => string | undefined;

function block(b: Block, at: At | undefined, key: string, pics?: Pictures): ReactNode {
  switch (b.kind) {
    case "heading": {
      const level = Math.min(b.level, 3);
      return (
        <div key={key} className={`md-h md-h${level}`} role="heading" aria-level={b.level}>
          {words(b.text, at, key)}
        </div>
      );
    }
    case "para":
      return (
        <p key={key} className="md-p">
          {words(b.text, at, key)}
        </p>
      );
    case "list":
      return (
        <div key={key} className="md-list" role="list" data-testid="markdown-list">
          {b.items.map((it, i) => (
            <div
              key={i}
              className={it.check === true ? "md-item done" : "md-item"}
              role="listitem"
              style={{ paddingLeft: it.level * 18 }}
            >
              {it.check === undefined ? (
                <span className="md-mark">{it.marker}</span>
              ) : (
                <span
                  className={it.check ? "md-box on" : "md-box"}
                  role="img"
                  aria-label={it.check ? "Done" : "Not done"}
                />
              )}
              <span>{words(it.text, at, `${key}.${i}`)}</span>
            </div>
          ))}
        </div>
      );
    case "code":
      return (
        <div key={key} className="md-code" data-testid="markdown-code">
          <div className="md-lang">
            <span>{b.lang}</span>
            <CopyButton text={b.text} />
          </div>
          <pre>{b.text}</pre>
        </div>
      );
    case "quote":
      return (
        <blockquote key={key} className="md-quote" data-testid="markdown-quote">
          {b.blocks.map((x, i) => block(x, at, `${key}.${i}`, pics))}
        </blockquote>
      );
    case "table":
      return (
        <div key={key} className="md-table" data-testid="markdown-table">
          <table>
            <thead>
              <tr>
                {b.head.map((c, i) => (
                  <th key={i} style={{ textAlign: b.align[i] }}>
                    {inline(c, `${key}.h${i}`)}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody>
              {b.rows.map((row, r) => (
                <tr key={r}>
                  {row.map((c, i) => (
                    <td key={i} style={{ textAlign: b.align[i] }}>
                      {inline(c, `${key}.${r}.${i}`)}
                    </td>
                  ))}
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      );
    case "rule":
      return <hr key={key} className="md-rule" />;
    case "image": {
      const src = pics?.(b.src);
      if (!src)
        return (
          <p key={key} className="md-p">
            {b.alt || b.text}
          </p>
        );
      return (
        <img key={key} className="md-img" src={src} alt={b.alt} loading="lazy" data-testid="markdown-image" />
      );
    }
  }
}

/** A message's text as Markdown (design system 58): headings, lists, tasks, code, quotes, tables and rules, with
 * the threads, pull requests and commits it names as live tags. Blocks sit 14 apart at 21, and code has Copy.
 * `pics`: a document's pictures, drawn only from the files it holds; a message draws none. */
export function markdown(text: string, at?: At, pics?: Pictures): ReactNode {
  const all = blocks(text, !!pics);
  const first = all[0];
  // One paragraph is the common case: no wrapper, the words flow as before.
  if (all.length === 1 && first?.kind === "para")
    return <span className="md-line">{words(first.text, at, "0")}</span>;
  return <div className="md">{all.map((b, i) => block(b, at, String(i), pics))}</div>;
}
