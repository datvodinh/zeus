import { projectAvatarLooks } from "@app/ui";
import { MochiBust } from "../../components/mochi/Avatar.tsx";

// A box of its own: on an inline span the shadow follows the line boxes and draws as "( )".
const ring = (on: boolean) => ({
  display: "inline-flex",
  borderRadius: "50%",
  padding: 4,
  boxShadow: on ? "0 0 0 2.5px var(--l1)" : "none",
});

/** Project Settings › Mascot (design system 31): the twelve busts at 72 with their names in four columns, then the
 * three circle fills. */
export function MascotPicker({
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
    <div className="col" style={{ gap: 16, padding: "16px 8px" }} data-testid="mascot-picker">
      <div style={{ display: "grid", gridTemplateColumns: "repeat(4, 1fr)", gap: "14px 8px" }}>
        {Object.entries(projectAvatarLooks).map(([key, name]) => (
          <button
            type="button"
            key={key}
            className="col"
            style={{ alignItems: "center", gap: 6, background: "none", border: 0, cursor: "pointer" }}
            aria-label={name}
            aria-pressed={look === key}
            onClick={() => onLook(key)}
            data-testid={`mascot-${key}`}
          >
            <span style={ring(look === key)}>
              <MochiBust look={key} tone={tone} size={72} />
            </span>
            <small className={look === key ? "" : "l2"} style={{ fontSize: 13, whiteSpace: "nowrap" }}>
              {name}
            </small>
          </button>
        ))}
      </div>
      <div className="row" style={{ gap: 18, justifyContent: "center" }}>
        {["1", "2", "3"].map((t) => (
          <button
            type="button"
            key={t}
            style={{ background: "none", border: 0, cursor: "pointer" }}
            aria-label={`Fill ${t}`}
            aria-pressed={tone === t}
            onClick={() => onTone(t)}
            data-testid={`mascot-fill-${t}`}
          >
            <span style={ring(tone === t)}>
              <MochiBust look={look} tone={t} size={44} />
            </span>
          </button>
        ))}
      </div>
    </div>
  );
}
