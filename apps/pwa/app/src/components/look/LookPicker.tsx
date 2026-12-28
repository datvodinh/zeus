import { cx, glassColors, hats, keepsakes, type Look, Segmented } from "@app/ui";
import { type ReactNode, useState } from "react";
import { Face } from "../glass/index.ts";
import { itemStyle } from "./items.ts";

const racks = ["Hat", "Holding"] as const;

export function LookPicker({ look, onLook }: { look: Look; onLook: (look: Look) => void }) {
  const [rack, setRack] = useState<(typeof racks)[number]>("Hat");
  const cell = (key: string, name: string, on: boolean, next: Partial<Look>, inside: ReactNode) => (
    <button
      key={key}
      type="button"
      role="radio"
      aria-checked={on}
      aria-label={name}
      title={name}
      className={cx("press", on && "picked")}
      onClick={() => onLook({ ...look, ...next })}
      data-testid={`look-${key || "none"}`}
    >
      {inside}
    </button>
  );
  return (
    <div className="look" data-testid="look-picker">
      <div className="fit">
        <Face look={look} whole follow />
      </div>
      <div className="tints" role="radiogroup" aria-label="Color">
        {Object.entries(glassColors).map(([key, name]) => (
          <button
            key={key}
            type="button"
            role="radio"
            aria-checked={look.color === key}
            aria-label={name}
            title={name}
            className={cx("press", look.color === key && "on")}
            data-tone={key}
            onClick={() => onLook({ ...look, color: key })}
            data-testid={`tint-${key}`}
          />
        ))}
      </div>
      <Segmented
        options={racks}
        value={rack}
        onChange={setRack}
        place="wide"
        label="Appearance"
        testIds={(r) => (r === "Hat" ? "rack-hat" : "rack-item")}
      />
      <div className="rack">
        <div className={cx("faces", rack === "Hat" && "on")} role="radiogroup" aria-label="Hat">
          {Object.entries(hats).map(([hat, name]) =>
            cell(hat, name, look.hat === hat, { hat }, <Face look={{ ...look, hat, item: "" }} />),
          )}
        </div>
        <div className={cx("faces", rack === "Holding" && "on")} role="radiogroup" aria-label="Holding">
          {cell("", "Nothing", !look.item, { item: "" }, <Face look={{ ...look, item: "" }} />)}
          {Object.entries(keepsakes).map(([item, name]) =>
            cell(item, name, look.item === item, { item }, <i className="pict" style={itemStyle(item)} />),
          )}
        </div>
      </div>
    </div>
  );
}
