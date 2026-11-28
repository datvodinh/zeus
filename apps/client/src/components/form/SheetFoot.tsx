import { type ReactNode } from "react";
import { Back } from "../chrome/Back.tsx";

/** Footer row of a sheet: optional left extra, then Back/Cancel and the primary button. */
export function SheetFoot({
  left,
  back,
  onBack,
  primary,
  onPrimary,
  disabled,
  busy,
}: {
  left?: ReactNode;
  back?: string;
  onBack: () => void;
  primary: string;
  onPrimary: () => void;
  disabled?: boolean;
  busy?: boolean;
}) {
  return (
    <div className="row" style={{ gap: 8 }}>
      {left}
      <span className="sp" />
      <button type="button" className="mbtn lg" onClick={onBack}>
        {back ?? "Cancel"}
      </button>
      <button
        type="button"
        className="mbtn pri lg"
        onClick={onPrimary}
        disabled={disabled || busy}
        style={disabled || busy ? { opacity: 0.4 } : undefined}
        data-testid="sheet-primary"
      >
        {primary}
      </button>
    </div>
  );
}
