import type { DiagramEdgeVm, DiagramNodeVm, DiagramVm, PointVm } from "@app/client";
import type { KeyboardEvent } from "react";
import type { At, Parts } from "./parts.ts";
import { useSize } from "./useWidth.ts";

// A diagram as the core laid it out, the same on every app: boxes, decisions and the arrows between them, at the
// app's own size, shrunk to the width it gets down to three quarters and scrolled past that.
const head = { long: 7, half: 4.5 };
const bend = 6;

const unit = (a: PointVm, b: PointVm) => {
  const n = Math.hypot(b.x - a.x, b.y - a.y) || 1;
  return { x: (b.x - a.x) / n, y: (b.y - a.y) / n, n };
};

/** The line with round bends, stopped where its arrowhead starts. */
function path(points: PointVm[]): { d: string; tip: string } {
  const last = points.at(-1);
  const prev = points.at(-2);
  if (!last || !prev) return { d: "", tip: "" };
  const u = unit(prev, last);
  const end = { x: last.x - u.x * head.long, y: last.y - u.y * head.long };
  const pts = [...points.slice(0, -1), end];
  let d = `M${pts[0]?.x} ${pts[0]?.y}`;
  for (let i = 1; i < pts.length - 1; i++) {
    const [a, p, b] = [pts[i - 1], pts[i], pts[i + 1]] as [PointVm, PointVm, PointVm];
    const u1 = unit(a, p);
    const u2 = unit(p, b);
    const r = Math.min(bend, u1.n / 2, u2.n / 2);
    d += `L${p.x - u1.x * r} ${p.y - u1.y * r}Q${p.x} ${p.y} ${p.x + u2.x * r} ${p.y + u2.y * r}`;
  }
  d += `L${end.x} ${end.y}`;
  const tip = `${last.x},${last.y} ${end.x - u.y * head.half},${end.y + u.x * head.half} ${end.x + u.y * head.half},${end.y - u.x * head.half}`;
  return { d, tip };
}

function Edge({ e }: { e: DiagramEdgeVm }) {
  const { d, tip } = path(e.points);
  if (!d) return null;
  return (
    <g>
      <path d={d} className="kedge" />
      <polygon points={tip} className="ktip" />
    </g>
  );
}

function EdgeLabel({ e }: { e: DiagramEdgeVm }) {
  if (!e.label || !e.labelAt) return null;
  const w = e.label.length * 6.4 + 12;
  return (
    <g>
      <rect x={e.labelAt.x - w / 2} y={e.labelAt.y - 9} width={w} height={18} rx={5} className="kelbg" />
      <text x={e.labelAt.x} y={e.labelAt.y + 4} className="kelabel">
        {e.label}
      </text>
    </g>
  );
}

const opens = (comment: (at: At) => void, { anchor, label }: DiagramNodeVm) => ({
  role: "button",
  tabIndex: 0,
  "aria-label": `Comment on ${label}`,
  onClick: (e: { currentTarget: SVGElement }) => comment({ anchor, label, from: e.currentTarget }),
  onKeyDown: (e: KeyboardEvent<SVGElement>) => {
    if (e.key !== "Enter" && e.key !== " ") return;
    e.preventDefault();
    comment({ anchor, label, from: e.currentTarget });
  },
});

function Node({ n, comment }: { n: DiagramNodeVm; comment: Parts["comment"] }) {
  const cx = n.x + n.w / 2;
  const cy = n.y + n.h / 2;
  const lines = n.lines.length ? n.lines : [n.label];
  return (
    <g
      className={comment ? "knode opens" : "knode"}
      data-anchor={n.anchor}
      {...(comment && opens(comment, n))}
    >
      {n.shape === "diamond" ? (
        <polygon
          points={`${cx},${n.y} ${n.x + n.w},${cy} ${cx},${n.y + n.h} ${n.x},${cy}`}
          className="kdia"
        />
      ) : (
        <rect x={n.x} y={n.y} width={n.w} height={n.h} rx={n.radius} className="kbox" />
      )}
      {lines.map((l, i) => (
        <text key={i} x={cx} y={cy + (i - (lines.length - 1) / 2) * 18 + 4.5} className="kntext">
          {l}
        </text>
      ))}
    </g>
  );
}

/** `whole` shrinks it to fit with no floor, as a card's preview does. */
export function DiagramView({ d, comment, pin, whole = false }: { d: DiagramVm; whole?: boolean } & Parts) {
  const { ref, w } = useSize<HTMLDivElement>({ w: d.width, h: 0 });
  const k = Math.min(1, whole ? w / d.width : Math.max(0.75, w / d.width));
  return (
    <div ref={ref} className="kdiagram" data-testid="diagram">
      <div className="kdgsheet" style={{ width: d.width * k, height: d.height * k }}>
        <svg
          viewBox={`0 0 ${d.width} ${d.height}`}
          width={d.width * k}
          height={d.height * k}
          role={comment ? "group" : "img"}
          aria-label={d.nodes.map((n) => n.label).join(", ")}
        >
          {d.edges.map((e, i) => (
            <Edge key={i} e={e} />
          ))}
          {d.nodes.map((n) => (
            <Node key={n.id} n={n} comment={comment} />
          ))}
          {d.edges.map((e, i) => (
            <EdgeLabel key={i} e={e} />
          ))}
        </svg>
        {pin &&
          d.nodes.map((n) => {
            const p = pin(n.anchor, n.label);
            return p ? (
              <span key={n.id} className="kdgpin" style={{ left: (n.x + n.w) * k, top: n.y * k }}>
                {p}
              </span>
            ) : null;
          })}
      </div>
    </div>
  );
}
