import type { ChartSeriesVm, ChartVm } from "@app/client";
import type { CSSProperties, ReactNode } from "react";
import { useSize } from "./useWidth.ts";

// A chart drawn from the core's view: its ticks, its values as shown and one of the app's six chart grays a series,
// in pixels at the width it gets, so its words stay the app's size.
const charW = 6.6;
const shade = (n: number): CSSProperties => ({ ["--ink" as string]: `var(--chart${n})` });
const sliceShade = (i: number) => (i % 6) + 1;

const fit = (s: string, px: number) => {
  const n = Math.max(1, Math.floor(px / charW));
  return s.length <= n ? s : `${s.slice(0, Math.max(1, n - 1))}…`;
};

function Legend({ items }: { items: { name: string; shade: number; value?: string }[] }) {
  return (
    <ul className="klegend">
      {items.map((it, i) => (
        <li key={i} style={shade(it.shade)}>
          <i />
          <span>{it.name}</span>
          {it.value !== undefined && <b>{it.value}</b>}
        </li>
      ))}
    </ul>
  );
}

interface Frame {
  c: ChartVm;
  x: (i: number) => number;
  y: (v: number) => number;
  slot: number;
}

function Bars({ c, x, y, slot }: Frame) {
  const n = c.series.length;
  const group = slot * (c.stacked || n === 1 ? 0.6 : 0.78);
  const bw = c.stacked ? group : Math.max(1, (group - (n - 1) * 2) / n);
  const r = Math.min(3, bw / 2);
  const out: ReactNode[] = [];
  c.labels.forEach((label, i) => {
    let up = 0;
    let down = 0;
    c.series.forEach((s, k) => {
      const v = s.values[i];
      if (v == null) return;
      let from = 0;
      let to = v;
      if (c.stacked && v >= 0) [from, to, up] = [up, up + v, up + v];
      else if (c.stacked) [from, to, down] = [down, down + v, down + v];
      const top = y(Math.max(from, to));
      const left = x(i) - group / 2 + (c.stacked ? 0 : k * (bw + 2));
      out.push(
        <rect
          key={`${i}:${k}`}
          x={left}
          y={top}
          width={bw}
          height={Math.max(0.5, y(Math.min(from, to)) - top)}
          rx={r}
          className="kchbar"
          style={shade(s.shade)}
        >
          <title>{`${label} · ${s.name ? `${s.name}: ` : ""}${s.shown[i] ?? ""}`}</title>
        </rect>,
      );
    });
  });
  return <g>{out}</g>;
}

/** Each series' runs of values with no gap: a line breaks where a value is missing. */
function runs(s: ChartSeriesVm, base: number[], stacked: boolean) {
  const out: { i: number; top: number; floor: number }[][] = [];
  let run: { i: number; top: number; floor: number }[] = [];
  s.values.forEach((v, i) => {
    if (v == null) {
      if (run.length) out.push(run);
      run = [];
      return;
    }
    const floor = stacked ? (base[i] ?? 0) : 0;
    run.push({ i, top: floor + v, floor });
  });
  if (run.length) out.push(run);
  return out;
}

function Lines({ c, x, y }: Frame) {
  const base = c.labels.map(() => 0);
  const out: ReactNode[] = [];
  c.series.forEach((s, k) => {
    for (const [j, run] of runs(s, base, c.stacked).entries()) {
      const line = run.map((p) => `${x(p.i)},${y(p.top)}`).join(" ");
      const key = `${k}:${j}`;
      if (c.kind === "area") {
        const floor = run
          .toReversed()
          .map((p) => `${x(p.i)},${y(p.floor)}`)
          .join(" ");
        out.push(
          <polygon key={`a${key}`} points={`${line} ${floor}`} className="karea" style={shade(s.shade)} />,
        );
      }
      out.push(<polyline key={`l${key}`} points={line} className="kline" style={shade(s.shade)} />);
      if (run.length === 1 && run[0])
        out.push(
          <circle
            key={`d${key}`}
            cx={x(run[0].i)}
            cy={y(run[0].top)}
            r={3}
            className="kdot"
            style={shade(s.shade)}
          />,
        );
    }
    if (c.stacked)
      s.values.forEach((v, i) => {
        if (v != null) base[i] = (base[i] ?? 0) + v;
      });
  });
  return <g>{out}</g>;
}

function Axes({ c, w, h }: { c: ChartVm; w: number; h: number }) {
  const n = Math.max(1, c.labels.length);
  const left = Math.ceil(Math.max(1, ...c.ticks.map((t) => t.label.length)) * charW + 10);
  const [right, top, bottom] = [8, 8, 24];
  const pw = Math.max(1, w - left - right);
  const ph = Math.max(1, h - top - bottom);
  const span = c.yMax - c.yMin || 1;
  const y = (v: number) => top + ph * (1 - (v - c.yMin) / span);
  const slot = pw / n;
  const x = (i: number) => left + slot * (i + 0.5);
  const widest = Math.max(1, ...c.labels.map((l) => l.length)) * charW + 10;
  const every = Math.max(1, Math.ceil(Math.min(widest, 96) / slot));
  const frame = { c, x, y, slot };
  return (
    <g>
      {c.ticks.map((t) => (
        <g key={t.value}>
          <line
            x1={left}
            x2={w - right}
            y1={y(t.value)}
            y2={y(t.value)}
            className={t.value === 0 ? "kzero" : "kgrid"}
          />
          <text x={left - 8} y={y(t.value) + 4} className="ktick">
            {t.label}
          </text>
        </g>
      ))}
      {c.kind === "bar" ? <Bars {...frame} /> : <Lines {...frame} />}
      {c.labels.map((l, i) =>
        i % every === 0 ? (
          <text key={i} x={x(i)} y={h - 6} className="kxlabel">
            {fit(l, slot * every - 6)}
          </text>
        ) : null,
      )}
    </g>
  );
}

function Pie({ c, d }: { c: ChartVm; d: number }) {
  const s = c.series[0];
  const values = (s?.values ?? []).map((v) => (v != null && v > 0 ? v : 0));
  const total = values.reduce((a, b) => a + b, 0);
  const r = d / 2 - 2;
  const starts: number[] = [];
  let turned = -Math.PI / 2;
  for (const v of values) {
    starts.push(turned);
    turned += total ? (v / total) * Math.PI * 2 : 0;
  }
  const at = (a: number) => `${d / 2 + r * Math.cos(a)} ${d / 2 + r * Math.sin(a)}`;
  return (
    <svg width={d} height={d} viewBox={`0 0 ${d} ${d}`} role="img" aria-label={c.title || "Chart"}>
      {values.map((v, i) => {
        if (!v || !total) return null;
        const label = `${c.labels[i] ?? ""}: ${s?.shown[i] ?? ""}`;
        if (v === total)
          return (
            <circle key={i} cx={d / 2} cy={d / 2} r={r} className="kslice" style={shade(sliceShade(i))}>
              <title>{label}</title>
            </circle>
          );
        const a0 = starts[i] ?? 0;
        const a1 = a0 + (v / total) * Math.PI * 2;
        const path = `M${d / 2} ${d / 2}L${at(a0)}A${r} ${r} 0 ${a1 - a0 > Math.PI ? 1 : 0} 1 ${at(a1)}Z`;
        return (
          <path key={i} d={path} className="kslice" style={shade(sliceShade(i))}>
            <title>{label}</title>
          </path>
        );
      })}
    </svg>
  );
}

/** A chart of any of the four kinds. `fill` takes the height of what holds it, as on a slide. */
export function ChartView({ c, fill = false }: { c: ChartVm; fill?: boolean }) {
  const { ref, w, h } = useSize<HTMLDivElement>({ w: 360, h: 200 });
  const pie = c.kind === "pie";
  const height = fill ? h : Math.min(320, Math.max(180, w * 0.5));
  const d = fill ? Math.min(h, w * 0.55) : Math.min(240, Math.max(120, w * 0.42));
  const legend = pie
    ? c.labels.map((name, i) => ({ name, shade: sliceShade(i), value: c.series[0]?.shown[i] ?? "" }))
    : c.series.filter((s) => s.name).map((s) => ({ name: s.name, shade: s.shade }));
  return (
    <div className={`kchart${fill ? " fill" : ""}${pie ? " pie" : ""}`} data-testid="chart">
      {!pie && legend.length > 1 && <Legend items={legend} />}
      <div ref={ref} className="kplot" style={fill || pie ? undefined : { height }}>
        {pie ? (
          <Pie c={c} d={Math.max(40, d)} />
        ) : (
          <svg
            width={w}
            height={height}
            viewBox={`0 0 ${w} ${height}`}
            role="img"
            aria-label={c.title || "Chart"}
          >
            <Axes c={c} w={w} h={height} />
          </svg>
        )}
        {pie && <Legend items={legend} />}
      </div>
    </div>
  );
}
