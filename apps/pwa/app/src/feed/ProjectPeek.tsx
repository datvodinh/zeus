import type { Project } from "@app/protocol";
import { cx } from "@app/ui";
import type { ReactNode } from "react";
import { useView } from "../hooks/useClient.ts";
import { nice } from "../lib/format.ts";
import { markdown } from "./Markdown.tsx";

const LAST = 6;

export function ProjectPeek({ p, children }: { p: Project; children: ReactNode }) {
  const items = useView([`chat:${p.id}`], (c) => c.core.chat(p.id).items);
  const said = items
    .flatMap((it) => {
      if (it.type === "message" && it.text && !it.marks?.deleted)
        return [{ id: it.id, mine: it.author === "human", text: it.text }];
      if (it.type === "question" && it.question.state === "open")
        return [{ id: it.id, mine: false, text: nice(it.question.items[0]?.prompt ?? "") }];
      return [];
    })
    .slice(-LAST);
  return (
    <div className="hrow" data-testid="project-peek">
      {children}
      {(said.length > 0 || !!p.lastMessage) && (
        <div className="peek">
          <div className="feed">
            {said.map((m) => (
              <div key={m.id} className={cx(m.mine ? "me" : "card says voice")}>
                {m.mine ? m.text : markdown(m.text)}
              </div>
            ))}
          </div>
        </div>
      )}
    </div>
  );
}
