import type { Item } from "@app/client";
import { Fragment, type ReactNode } from "react";
import { SentFiles } from "../../components/files/SentFiles.tsx";
import { Brief } from "./Brief.tsx";

export function Started({
  item,
  project,
  prose,
}: {
  item: Extract<Item, { type: "started" }>;
  project: string;
  prose: (text: string) => ReactNode;
}) {
  return (
    <div className="turn" data-testid="thread-start">
      {item.from.map((m, i) => (
        <Fragment key={m.id || i}>
          <SentFiles project={project} files={m.files} />
          {m.text && (
            <Brief mine testId="you-message" textId="start-text" moreId="start-more">
              {prose(m.text)}
            </Brief>
          )}
        </Fragment>
      ))}
      {item.brief && (
        <Brief mine={item.by === "you"} testId="thread-brief" textId="brief-text" moreId="brief-more">
          {prose(item.brief)}
        </Brief>
      )}
    </div>
  );
}
