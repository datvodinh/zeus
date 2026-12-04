import type { CSSProperties, ReactNode } from "react";

const vars = (values: Record<string, string | number>) => values as CSSProperties;

/** A web page with a form, and a pointer that presses its button. */
function Web() {
  return (
    <div className="v web">
      <div className="bar">
        <b />
        <b />
        <b />
        <em />
      </div>
      <div className="pg">
        <i className="h" />
        <i style={{ width: "82%" }} />
        <i style={{ width: "64%" }} />
        <i className="in" />
        <i className="bt" />
      </div>
      <span className="cur" />
    </div>
  );
}

/** A list of people, each ticked off in turn. */
function Rows() {
  return (
    <div className="v rows">
      {[52, 40, 60, 46, 34].map((width, n) => (
        <div key={width} style={vars({ "--n": n })}>
          <b />
          <i style={{ flex: `0 0 ${width}%` }} />
          <span style={{ flex: 1 }} />
          <u />
        </div>
      ))}
    </div>
  );
}

/** A conversation: a message in, an answer out. */
function Chat() {
  const bubbles: [boolean, string][] = [
    [false, "52%"],
    [true, "64%"],
    [false, "38%"],
    [true, "56%"],
    [false, "30%"],
  ];
  return (
    <div className="v chat">
      {bubbles.map(([mine, width], n) => (
        <i key={width} className={mine ? "me" : undefined} style={vars({ "--n": n, width })} />
      ))}
    </div>
  );
}

/** A chart: bars that grow under a rising line. */
function Plot() {
  const bars = [
    [14, 62, 38],
    [38, 50, 50],
    [62, 56, 44],
    [86, 38, 62],
    [110, 30, 70],
    [134, 18, 82],
  ];
  return (
    <div className="v plot">
      <svg viewBox="0 0 160 100" preserveAspectRatio="none" aria-hidden="true">
        <path className="g" d="M0 25H160M0 50H160M0 75H160" />
        {bars.map(([x, y, height], k) => (
          <rect key={x} style={vars({ "--k": k })} x={x} y={y} width="14" height={height} rx="2" />
        ))}
        <path className="l" d="M6 70 L32 54 L58 60 L84 40 L110 30 L154 10" />
      </svg>
    </div>
  );
}

/** A board with three columns, and a card that moves across them. */
function Board() {
  return (
    <div className="v kan">
      <div>
        <i />
        <i />
        <i className="mv" />
      </div>
      <div>
        <i />
        <i />
      </div>
      <div>
        <i />
        <i className="d" />
        <i className="d" />
      </div>
    </div>
  );
}

/** A document that writes itself, line by line. */
function Doc() {
  const lines = ["46%", "88%", "76%", "84%", "58%", "80%", "40%"];
  return (
    <div className="v doc">
      {lines.map((width, n) => (
        <i key={width} className={n === 0 ? "h" : undefined} style={vars({ "--n": n, "--w": width })} />
      ))}
    </div>
  );
}

/** The kinds of work a small screen can show. */
export type ScreenKind = "web" | "rows" | "chat" | "plot" | "board" | "doc";

const DRAWINGS: Record<ScreenKind, () => ReactNode> = {
  web: Web,
  rows: Rows,
  chat: Chat,
  plot: Plot,
  board: Board,
  doc: Doc,
};

/** A small drawn screen of an agent at work, with the tick that covers it when the work is done. */
export function Screen({ kind }: { kind: ScreenKind }) {
  const Drawing = DRAWINGS[kind];
  return (
    <div className="scr">
      <Drawing />
      <div className="ok">
        <svg viewBox="0 0 24 24" aria-hidden="true">
          <path d="M5 12.5l4.5 4.5L19 7.5" />
        </svg>
      </div>
    </div>
  );
}
