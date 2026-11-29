import type { ReactNode } from "react";
import { cx } from "../../lib/cx.ts";

export function Pill({ label, inverted }: { label: ReactNode; inverted?: boolean }) {
  return <span className={cx("pillx", inverted && "inv")}>{label}</span>;
}
