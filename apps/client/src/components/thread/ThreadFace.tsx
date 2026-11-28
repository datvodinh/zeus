import type { ThreadVm } from "@app/client";
import { Icon, LiveScreen } from "@app/ui";
import { useView } from "../../hooks/useClient.ts";
import { useScreen } from "../../hooks/useScreen.ts";
import { lastTerminal, TerminalFace } from "./TerminalFace.tsx";

/** A thread's face: its screen (live while a turn runs, its last frame held between turns), a code thread's last
 * terminal output, otherwise a state mark. The spinner and LIVE show only while a turn runs. Keeps the thread stream
 * while shown. */
export function ThreadFace({ thread, live = true }: { thread: ThreadVm; live?: boolean }) {
  const tv = useView([`thread:${thread.id}`], (c) => c.core.thread(thread.id));
  const v = tv.screen;
  const turn = thread.active && thread.state === "working";
  const frame = useScreen(v?.run, live && !!v?.live);
  if (thread.state === "paused") return <Icon name="pause" size="l" />;
  if (v && (frame || !v.live))
    return (
      <LiveScreen
        src={frame?.url}
        video={frame?.video}
        live={turn && !!v.live && !!frame}
        frozen={!thread.active}
      />
    );
  const term = lastTerminal(tv);
  if (term.caption && thread.state !== "done") return <TerminalFace term={term} busy={turn} small />;
  if (thread.state === "working") return turn ? <span className="spin" /> : null;
  if (thread.state === "needs_you" || thread.state === "failed") return <Icon name="warn" size="l" />;
  return <Icon name="check" size="l" />;
}
