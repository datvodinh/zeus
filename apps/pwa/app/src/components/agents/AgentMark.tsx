import { Icon } from "@app/ui";
import { marks } from "./marks.ts";

export function AgentMark({ harness }: { harness: string }) {
  const path = marks[harness];
  if (!path) return <Icon name={harness === "computer-use" ? "cursor" : "term"} size={24} className="mark" />;
  return (
    <svg className="mark" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
      <path d={path} />
    </svg>
  );
}
