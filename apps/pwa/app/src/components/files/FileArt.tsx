import { useMemo, useRef } from "react";
import { markdown } from "../../feed/Markdown.tsx";
import { useClient } from "../../hooks/useClient.ts";
import { extOf, kindOf } from "./kind.ts";
import { Paper } from "./Paper.tsx";
import { usePeek } from "./peek.ts";
import { base, thumbURL } from "./words.ts";

export interface Drawn {
  path: string;
  mime: string;
  size: number;
  version?: number;
}

export function FileArt({ project, file }: { project: string; file: Drawn }) {
  const kind = kindOf(file.path, file.mime);
  if (kind === "picture")
    return (
      <img
        className="art"
        src={thumbURL(project, file.path)}
        alt=""
        loading="lazy"
        decoding="async"
        draggable={false}
      />
    );
  return <Words project={project} file={file} kind={kind} />;
}

const LINES = [92, 100, 64, 96, 88, 100, 72, 40];

function Words({ project, file, kind }: { project: string; file: Drawn; kind: string }) {
  const box = useRef<HTMLSpanElement>(null);
  const { path, size, version = 0 } = file;
  const text = usePeek(box, { project, path, size, version }, kind !== "other" && kind !== "pdf");
  return (
    <span className="art" ref={box}>
      <Paper>
        {text ? (
          <Start kind={kind} text={text} />
        ) : (
          <span className="blank">
            <b>{kind === "other" || kind === "pdf" ? extOf(path).toUpperCase() || "FILE" : base(path)}</b>
            {LINES.map((w, i) => (
              <i key={i} style={{ width: `${w}%` }} />
            ))}
          </span>
        )}
      </Paper>
    </span>
  );
}

function Start({ kind, text }: { kind: string; text: string }) {
  if (kind === "doc") return <span className="doc">{markdown(text.slice(0, 1200))}</span>;
  if (kind === "table") return <Grid text={text} />;
  return <Lines text={text} />;
}

const Lines = ({ text }: { text: string }) => (
  <span className="lines mono">{text.split("\n").slice(0, 18).join("\n")}</span>
);

function Grid({ text }: { text: string }) {
  const { core } = useClient();
  const table = useMemo(() => {
    const read = (part: string) => core.artifactBody("table", "table.csv", part).table;
    return read(text) ?? read(text.slice(0, text.lastIndexOf("\n") + 1));
  }, [core, text]);
  if (!table) return <Lines text={text} />;
  const rows = [table.columns.map((c) => c.label), ...table.rows.slice(0, 6).map((r) => r.cells)];
  return (
    <span className="grid">
      {rows.map((cells, i) => (
        <span key={i}>
          {cells.slice(0, 3).map((cell, j) => (
            <span key={j} className={table.columns[j]?.numeric ? "num" : undefined}>
              {cell}
            </span>
          ))}
        </span>
      ))}
    </span>
  );
}
