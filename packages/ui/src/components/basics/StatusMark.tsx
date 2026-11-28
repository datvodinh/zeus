import { Icon } from "./Icon.tsx";

export function StatusMark({
  kind,
}: {
  kind: "spinner" | "live" | "dot" | "check" | "idle" | "off" | "err";
}) {
  switch (kind) {
    case "spinner":
      return <span className="spin" aria-label="Working" />;
    case "check":
      return <Icon name="check" size="s" />;
    case "live":
      return <span className="dot live" />;
    case "idle":
      return <span className="dot idle" />;
    case "off":
      return <span className="dot off" />;
    case "err":
      return <span className="dot err" />;
    default:
      return <span className="dot" />;
  }
}
