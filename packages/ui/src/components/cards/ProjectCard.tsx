import { type ReactNode } from "react";

export function ProjectCard({
  name,
  status,
  needsYou,
  strip,
  onClick,
}: {
  name: string;
  status: string;
  needsYou: number;
  strip: ReactNode[];
  onClick?: () => void;
}) {
  return (
    <button
      type="button"
      className="pcard"
      onClick={onClick}
      style={{ textAlign: "left", width: "100%" }}
      data-testid="project-card"
    >
      <span className="row">
        <b className="t-t3">{name}</b>
        <span className="sp" />
        {needsYou > 0 && <span className="badge">{needsYou}</span>}
      </span>
      <span className="strip">
        {[0, 1, 2].map((i) => (
          <span key={i} className="scr" style={{ background: "var(--bg3)" }}>
            {strip[i]}
          </span>
        ))}
      </span>
      <small className="t-sub l2">{status}</small>
    </button>
  );
}
