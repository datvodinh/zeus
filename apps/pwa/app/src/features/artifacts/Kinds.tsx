import type { ArtifactBodyVm } from "@app/client";
import { cx } from "@app/ui";
import type { ReactNode } from "react";
import {
  ChartView,
  DiagramView,
  MediaView,
  type Parts,
  pictures,
  SlideCard,
  TableView,
  usePart,
  type Version,
} from "../../components/artifacts/index.ts";
import { markdown } from "../../feed/Markdown.tsx";

export interface Marks extends Required<Parts> {
  made: Required<Parts>["pin"];
}

function Block({
  anchor,
  label,
  m,
  line,
  children,
}: {
  anchor: string;
  label: string;
  m: Marks;
  line?: string;
  children: ReactNode;
}) {
  const part = usePart(m, anchor, label);
  return (
    <div className={cx("kpart", line && "lined")} {...part} data-testid="artifact-block">
      {children}
      {line && <p className="t-sub t3 one">{line}</p>}
      {anchor && m.pin(anchor, label)}
    </div>
  );
}

function Head({ b, title }: { b: ArtifactBodyVm; title: string }) {
  return (
    <header className="khead">
      <h1 className="t-title">{b.title || title}</h1>
      {b.caption && <p className="t-sub t2">{b.caption}</p>}
    </header>
  );
}

export function KindBody({ b, v, m }: { b: ArtifactBodyVm; v: Version; m: Marks }) {
  switch (b.kind) {
    case "deck":
      return (
        <div className="kbody" data-testid="artifact-deck">
          {b.slides.map((s, i) => (
            <Block
              key={s.anchor}
              anchor={s.anchor}
              label={s.label}
              m={m}
              line={`${i + 1}. ${s.title || s.id}`}
            >
              <SlideCard s={s} v={v} />
            </Block>
          ))}
        </div>
      );
    case "media":
      return (
        <div className="kbody" data-testid="artifact-media">
          <Head b={b} title={v.title} />
          {b.items.map((it) => (
            <Block key={it.anchor} anchor={it.anchor} label={it.label} m={m}>
              <MediaView item={it} v={v} />
            </Block>
          ))}
        </div>
      );
    case "doc":
      return (
        <div className="kbody docbody" data-testid="artifact-doc">
          {b.sections.map((s) => (
            <Block key={s.anchor || "intro"} anchor={s.anchor} label={s.label} m={m}>
              {markdown(s.markdown, undefined, pictures(v))}
            </Block>
          ))}
        </div>
      );
    case "chart":
    case "table":
    case "diagram":
      return (
        <div className="kbody" data-testid={`artifact-${b.kind}`}>
          <Head b={b} title={v.title} />
          <div className="card kcard">
            {b.chart && <ChartView c={b.chart} />}
            {b.table && <TableView t={b.table} comment={m.comment} pin={m.pin} />}
            {b.diagram && <DiagramView d={b.diagram} comment={m.comment} pin={m.made} />}
          </div>
        </div>
      );
    default:
      return null;
  }
}
