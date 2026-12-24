import type { SlideVm } from "@app/client";
import type { CSSProperties } from "react";
import { fileURL } from "../words.ts";
import { ChartView } from "./Chart.tsx";
import type { Version } from "./useBody.ts";

/** One slide at 16:9, its words sized to the slide's width so it reads the same in a card and on a wide screen. A
 * slide with only a title is a cover; a chart or a picture beside words takes the right half. */
export function SlideCard({ s, v }: { s: SlideVm; v: Version }) {
  const visual = s.chart ? (
    <ChartView c={s.chart} fill />
  ) : s.image ? (
    <img className="kslimg" src={fileURL(v.project, v.name, v.version, s.image)} alt="" />
  ) : null;
  const words = !!s.text || s.points.length > 0;
  const cover = !visual && !words && s.columns.length === 0;
  const form = cover ? "cover" : visual && words ? "split" : "stack";
  return (
    <div className="kslide" data-form={form} data-testid="slide">
      <div className="kslin">
        {s.eyebrow && <small className="ksley">{s.eyebrow}</small>}
        <div className="kslmain">
          <div className="kslwords">
            {s.title && <h3 className="kslt">{s.title}</h3>}
            {s.subtitle && <p className="ksls">{s.subtitle}</p>}
            {s.text && <p className="kslx">{s.text}</p>}
            {s.points.length > 0 && (
              <ul className="kslp">
                {s.points.map((p, i) => (
                  <li key={i}>{p}</li>
                ))}
              </ul>
            )}
          </div>
          {visual && <div className="kslvis">{visual}</div>}
        </div>
        {s.columns.length > 0 && (
          <div className="kslcols" style={{ "--n": s.columns.length } as CSSProperties}>
            {s.columns.map((c, i) => (
              <div key={i} className="kslcol">
                {c.title && <small>{c.title}</small>}
                {c.value && <b>{c.value}</b>}
                {c.text && <p>{c.text}</p>}
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  );
}
