import { type ReactNode, useEffect, useRef, useState } from "react";
import { TableView } from "../../../components/artifacts/index.ts";
import { markdown } from "../../../feed/Markdown.tsx";
import { useClient } from "../../../hooks/useClient.ts";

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

function useFound(line: number) {
  const box = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (line > 0) box.current?.querySelector(".at")?.scrollIntoView({ block: "center" });
  }, [line]);
  return box;
}

function Titled({ name, children }: { name: string; children: ReactNode }) {
  return (
    <>
      <h1 className="t-title">{name}</h1>
      {children}
    </>
  );
}

export function MarkdownDoc({ name, text, line = 0 }: { name: string; text: string; line?: number }) {
  const blocks = chunks(text);
  const at = line > 0 ? blocks.findLast((b) => b.line <= line)?.line : undefined;
  const box = useFound(line);
  const [first] = blocks;
  const head = first && /^#\s+(.+)$/.exec(first.text.trim());
  return (
    <div ref={box} data-testid="file-markdown">
      <Titled name={head?.[1] ?? name}>
        {(head ? blocks.slice(1) : blocks).map((b) => (
          <div key={b.line} className={b.line === at ? "part at" : "part"} data-line={b.line}>
            {markdown(b.text)}
          </div>
        ))}
      </Titled>
    </div>
  );
}

export function TextDoc({ name, text, line = 0 }: { name: string; text: string; line?: number }) {
  const box = useFound(line);
  const lines = text.replace(/\n$/, "").split("\n");
  return (
    <div ref={box} data-testid="file-text">
      <Titled name={name}>
        <div className="card source mono">
          {lines.map((words, i) => (
            <div key={i} className={i + 1 === line ? "at" : undefined} data-line={i + 1}>
              {words || " "}
            </div>
          ))}
        </div>
      </Titled>
    </div>
  );
}

export function TableDoc({ name, text }: { name: string; text: string }) {
  const { table } = useClient().core.artifactBody("table", "table.csv", text);
  if (!table) return <TextDoc name={name} text={text} />;
  return (
    <div data-testid="file-table">
      <Titled name={name}>
        <TableView t={table} />
      </Titled>
    </div>
  );
}

export function PdfDoc({ src, name }: { src: string; name: string }) {
  return <embed className="shown pdf" src={src} type="application/pdf" title={name} data-testid="file-pdf" />;
}

export function PictureDoc({ src, name }: { src: string; name: string }) {
  const [full, setFull] = useState(false);
  return (
    <button
      type="button"
      className={full ? "shown picture big" : "shown picture"}
      onClick={() => setFull(!full)}
      aria-label={full ? "Fit" : "Zoom"}
      data-testid="file-image"
    >
      <img src={src} alt={name} />
    </button>
  );
}
