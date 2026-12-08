import type { ThreadVm } from "@app/client";
import { LiveScreen } from "@app/ui";
import type { ReactNode } from "react";
import { useView } from "../../hooks/useClient.ts";
import { useScreen } from "../../hooks/useScreen.ts";

/** The screen of the first of these threads that has one; `none` when none does (code threads have no screen). */
export function FaceOf({ threads, none }: { threads: ThreadVm[]; none: ReactNode }) {
  const v = useView(
    threads.map((t) => `thread:${t.id}`),
    (c) => threads.map((t) => c.core.thread(t.id).screen).find((s) => s) ?? null,
  );
  const f = useScreen(v?.run, !!v?.live);
  if (!v) return none;
  return <LiveScreen src={f?.url} video={f?.video} live={!!f} caption={v.caption} />;
}
