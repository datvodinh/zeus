import { useRef } from "react";
import { markdown } from "../../feed/Markdown.tsx";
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
  if (kind !== "table") return <span className="lines mono">{text.split("\n").slice(0, 18).join("\n")}</span>;
  const cut = text.split("\n", 1)[0]?.includes("\t") ? "\t" : ",";
  return (
    <span className="grid">
      {text
        .split("\n")
        .slice(0, 7)
        .map((row, i) => (
          <span key={i}>
            {row
              .split(cut)
              .slice(0, 3)
              .map((cell, j) => (
                <span key={j}>{cell.replaceAll('"', "")}</span>
              ))}
          </span>
        ))}
    </span>
  );
}
