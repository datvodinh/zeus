import { useEffect, useRef, useState } from "react";
import { markdown } from "../../feed/Markdown.tsx";

/** Markdown split into its blocks with the line each starts on, code fences kept whole. */
export function chunks(text: string): { line: number; text: string }[] {
  const out: { line: number; text: string }[] = [];
  let cur: string[] = [];
  let start = 1;
  let fence = false;
  const flush = () => {
    if (cur.some((l) => l.trim())) out.push({ line: start, text: cur.join("\n") });
    cur = [];
  };
  text.split("\n").forEach((l, i) => {
    if (!cur.length) start = i + 1;
    if (l.trim().startsWith("```")) fence = !fence;
    if (!fence && !l.trim()) {
      flush();
      return;
    }
    cur.push(l);
  });
  flush();
  return out;
}

/** Scrolls the element marked for `line` into view once the document is drawn. */
function useScrollTo(line: number) {
  const box = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (line <= 0) return;
    const b = box.current;
    const at = b?.querySelector<HTMLElement>(".at");
    if (b && at) b.scrollTop = Math.max(0, at.offsetTop - b.clientHeight / 2);
  }, [line]);
  return box;
}

/** Markdown at chat size (FileDocs.swift, MarkdownDoc); scrolls to the block holding `line`. */
export function MarkdownDoc({ text, line = 0 }: { text: string; line?: number }) {
  const blocks = chunks(text);
  const at = line > 0 ? blocks.findLast((b) => b.line <= line)?.line : undefined;
  const box = useScrollTo(line);
  return (
    <div className="fdoc fmd" ref={box} data-testid="file-markdown">
      {blocks.map((b) => (
        <div key={b.line} className={b.line === at ? "at" : undefined} data-line={b.line}>
          {markdown(b.text)}
        </div>
      ))}
    </div>
  );
}

/** Code and text in wrapped mono, line by line (TextDoc); the line search found is lit and scrolled to. */
export function TextDoc({ text, line = 0 }: { text: string; line?: number }) {
  const box = useScrollTo(line);
  return (
    <div className="fdoc fplain mono" ref={box} data-testid="file-text">
      {text
        .split("\n")
        .map((words, i) => ({ n: i + 1, words }))
        .map(({ n, words }) => (
          <div key={n} className={n === line ? "tl at" : "tl"} data-line={n}>
            {words || " "}
          </div>
        ))}
    </div>
  );
}

/** A PDF in the browser's own viewer. */
export function PdfDoc({ src, name }: { src: string; name: string }) {
  return <embed className="fdoc fpdf" src={src} type="application/pdf" title={name} data-testid="file-pdf" />;
}

/** An image that fits; a click shows it at its own size to scroll around, another fits it again. */
export function ImageDoc({ src, name }: { src: string; name: string }) {
  const [full, setFull] = useState(false);
  return (
    <div className={full ? "fdoc fimg full" : "fdoc fimg"} data-testid="file-image">
      <button type="button" onClick={() => setFull(!full)} aria-label={full ? "Fit" : "Zoom"}>
        <img src={src} alt={name} />
      </button>
    </div>
  );
}
