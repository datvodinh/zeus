import type { ThreadVm } from "@app/client";
import { LiveScreen } from "@app/ui";
import type { ReactNode } from "react";
import { lastTerminal, TerminalFace } from "../../components/thread/TerminalFace.tsx";
import { useView } from "../../hooks/useClient.ts";
import { useScreen } from "../../hooks/useScreen.ts";

/** The screen of the first of these threads that has one; else the last terminal lines of the first code thread
 * that has three (its cover, apps.md Covers); `none` when neither. */
export function FaceOf({ threads, none }: { threads: ThreadVm[]; none: ReactNode }) {
  const v = useView(
    threads.map((t) => `thread:${t.id}`),
    (c) => {
      const views = threads.map((t) => c.core.thread(t.id));
      const screen = views.map((tv) => tv.screen).find((s) => s) ?? null;
      const term = views.map(lastTerminal).find((t) => t.lines.length >= 3) ?? null;
      return { screen, term };
    },
  );
  const f = useScreen(v.screen?.run, !!v.screen?.live);
  if (v.screen) return <LiveScreen src={f?.url} live={!!f} caption={v.screen.caption} />;
  if (v.term) return <TerminalFace term={v.term} small />;
  return none;
}
