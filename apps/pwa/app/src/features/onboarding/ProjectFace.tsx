import { projectAvatarLooks } from "@app/ui";
import { MochiBust } from "../../components/mochi/Avatar.tsx";

const looks = Object.keys(projectAvatarLooks);
const tones = ["1", "2", "3"];

/** The first look and tone no project wears yet, so a new project starts with its own face. */
export function freshFace(taken: string[]): { look: string; tone: string } {
  for (const tone of tones)
    for (const look of looks) if (!taken.includes(`${look}-${tone}`)) return { look, tone };
  return { look: looks[0] ?? "classic", tone: "1" };
}

/**
 * The project's Mochi on the Mac's New Project sheet (component 54): the twelve looks six across at 65, the chosen
 * one ringed, and under them the three fills as 40 circles.
 */
export function ProjectFace({
  look,
  tone,
  onLook,
  onTone,
}: {
  look: string;
  tone: string;
  onLook: (look: string) => void;
  onTone: (tone: string) => void;
}) {
  return (
    <div className="npface">
      <div className="nplooks" role="radiogroup" aria-label="Mochi">
        {looks.map((l) => (
          <button
            type="button"
            key={l}
            role="radio"
            aria-checked={l === look}
            aria-label={projectAvatarLooks[l]}
            className={l === look ? "on" : ""}
            onClick={() => onLook(l)}
            data-testid={`look-${l}`}
          >
            <MochiBust look={l} tone={tone} size={65} />
          </button>
        ))}
      </div>
      <div className="nptones" role="radiogroup" aria-label="Fill">
        {tones.map((t) => (
          <button
            type="button"
            key={t}
            role="radio"
            aria-checked={t === tone}
            aria-label={`Fill ${t}`}
            className={`tone-${t}${t === tone ? " on" : ""}`}
            onClick={() => onTone(t)}
            data-testid={`tone-${t}`}
          />
        ))}
      </div>
    </div>
  );
}
