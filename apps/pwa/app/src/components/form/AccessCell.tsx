import { Row } from "@app/ui";
import type { Access } from "../machines/machineAccess.ts";
import { Popup } from "./Popup.tsx";

const words: Record<Access, string> = { always: "Always", once: "This thread", ask: "Ask" };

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
  if (fixed) return <Row label={label} sub={sub} value={words[access]} testId={testId} />;
  const options = (["always", "once", "ask"] as const)
    .filter((a) => a !== "once" || access === "once")
    .map((a) => ({ value: a, label: words[a], disabled: a === "once" }));
  return (
    <Row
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
