import type { ArtifactBodyVm } from "@app/client";
import type { ReactNode } from "react";
import {
  ChartView,
  DiagramView,
  kindWord,
  MediaView,
  pickKeys,
  pictures,
  SlideCard,
  TableView,
  type Version,
} from "../../components/artifacts/index.ts";
import { markdown } from "../../feed/Markdown.tsx";

/** What the viewer adds to the body: comment mode, each part's pin, and what opens under a part (the Mac's sizes). */
export interface Marks {
  picking: boolean;
  pick: (anchor: string, label: string) => void;
  pins: ReadonlyMap<string, ReactNode>;
  inline: { anchor: string; node: ReactNode } | null;
}

/** The composer or the comments of a part, under it, when one of `anchors` is the part they belong to. */
function Under({ m, anchors }: { m: Marks; anchors: string[] }) {
  if (!m.inline || !anchors.includes(m.inline.anchor)) return null;
  return (
    <div className="kinline" data-testid="artifact-inline">
      {m.inline.node}
    </div>
  );
}

/** A part commented on as one: a slide, a section, an item, or a whole chart, table, diagram or page. */
export function Block({
  anchor,
  label,
  m,
  line,
  card = false,
  children,
}: {
  anchor: string;
  label: string;
  m: Marks;
  line?: string;
  card?: boolean;
  children: ReactNode;
}) {
  return (
    <div className="kblock" data-testid="artifact-block">
      <div
        className={`kpart${card ? " kcard" : ""}${m.picking ? " pickable" : ""}`}
        data-anchor={anchor}
        {...pickKeys(m.picking ? m.pick : undefined, anchor, label)}
      >
        {children}
        {m.pins.get(anchor)}
      </div>
      {line && <div className="kline1">{line}</div>}
      <Under m={m} anchors={[anchor]} />
    </div>
  );
}

/** The whole artifact's pin, over parts that each take their own. */
function Whole({ v, m }: { v: Version; m: Marks }) {
  const pin = m.pins.get("");
  if (!pin) return null;
  return (
    <div className="kblock">
      <div className="kwhole">
        <span>On the whole {kindWord(v.kind).toLowerCase()}</span>
        {pin}
      </div>
      <Under m={m} anchors={[""]} />
    </div>
  );
}

function Head({ b }: { b: ArtifactBodyVm }) {
  if (!b.title && !b.caption) return null;
  return (
    <header className="khead">
      {b.title && <h2>{b.title}</h2>}
      {b.caption && <p>{b.caption}</p>}
    </header>
  );
}

/** A typed kind or a doc drawn by the app from the core's view, with comment mode and pins on its parts. */
export function KindBody({ b, v, m }: { b: ArtifactBodyVm; v: Version; m: Marks }) {
  const rows = b.table?.rows.map((r) => r.anchor) ?? [];
  const nodes = b.diagram?.nodes.map((n) => n.anchor) ?? [];
  const parts = { pick: m.picking ? m.pick : undefined, pins: m.pins };
  switch (b.kind) {
    case "deck":
      return (
        <div className="kbody deck" data-testid="artifact-deck">
          <Whole v={v} m={m} />
          {b.slides.map((s, i) => (
            <Block
              key={s.anchor}
              anchor={s.anchor}
              label={s.label}
              m={m}
              line={`${i + 1} · ${s.title || s.id}`}
            >
              <SlideCard s={s} v={v} />
            </Block>
          ))}
        </div>
      );
    case "media":
      return (
        <div className="kbody" data-testid="artifact-media">
          <Head b={b} />
          <Whole v={v} m={m} />
          {b.items.map((it) => (
            <Block key={it.anchor} anchor={it.anchor} label={it.label} m={m}>
              <MediaView item={it} v={v} />
            </Block>
          ))}
        </div>
      );
    case "doc": {
      const intro = b.sections[0]?.anchor === "";
      return (
        <div className="kbody adocv" data-testid="artifact-doc">
          {!intro && <Whole v={v} m={m} />}
          {b.sections.map((s) => (
            <Block key={s.anchor || "intro"} anchor={s.anchor} label={s.anchor ? s.label : v.title} m={m}>
              <div className="ksection">{markdown(s.markdown, undefined, pictures(v))}</div>
            </Block>
          ))}
        </div>
      );
    }
    case "chart":
      return (
        <div className="kbody" data-testid="artifact-chart">
          <Block anchor="" label={v.title} m={m} card>
            <Head b={b} />
            {b.chart && <ChartView c={b.chart} />}
          </Block>
        </div>
      );
    case "table":
    case "diagram":
      return (
        <div className="kbody" data-testid={`artifact-${b.kind}`}>
          <div className="kblock">
            <div className="kpart kcard">
              <Head b={b} />
              {b.table && <TableView t={b.table} {...parts} />}
              {b.diagram && <DiagramView d={b.diagram} {...parts} />}
              {m.pins.get("")}
            </div>
            <Under m={m} anchors={["", ...rows, ...nodes]} />
          </div>
        </div>
      );
    default:
      return null;
  }
}
