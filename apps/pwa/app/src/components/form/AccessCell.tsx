import type { Access } from "../machines/machineAccess.ts";
import { MCell } from "./MCell.tsx";
import { Popup } from "./Popup.tsx";

const words: Record<Access, string> = { always: "Always", once: "This thread", ask: "Ask" };

/** One machine a project may use, or one project that may use a machine (design system 72): Always, Ask, or This
 * thread while an open thread was allowed once. A fixed one, the coordinator's computer, has no menu. */
export function AccessCell({
  label,
  sub,
  access,
  fixed,
  onChange,
  testId,
}: {
  label: string;
  sub?: string;
  access: Access;
  fixed?: boolean;
  onChange: (to: "always" | "ask") => void;
  testId?: string;
}) {
  if (fixed) return <MCell label={label} sub={sub} value={words[access]} testId={testId} />;
  const options = (["always", "once", "ask"] as const)
    .filter((a) => a !== "once" || access === "once")
    .map((a) => ({ value: a, label: words[a], disabled: a === "once" }));
  return (
    <MCell
      label={label}
      sub={sub}
      right={
        <Popup
          label={`${label} access`}
          value={access}
          options={options}
          onChange={(to) => to !== "once" && onChange(to)}
          testId={testId}
        />
      }
    />
  );
}
