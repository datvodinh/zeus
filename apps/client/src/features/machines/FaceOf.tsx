import type { ThreadVm } from "@app/client";
import { LiveScreen } from "@app/ui";
import { useView } from "../../hooks/useClient.ts";
import { useScreen } from "../../hooks/useScreen.ts";

export function FaceOf({ thread }: { thread: ThreadVm }) {
  const v = useView([`thread:${thread.id}`], (c) => c.core.thread(thread.id).screen);
  const f = useScreen(v?.run, !!v?.live);
  if (!v) return <span className="spin" />;
  return <LiveScreen src={f?.url} video={f?.video} live={!!f} caption={v.caption} />;
}
