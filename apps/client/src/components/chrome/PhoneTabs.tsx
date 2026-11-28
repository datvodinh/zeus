import { navigate } from "../../lib/router.ts";
import { Seg } from "./Seg.tsx";

/** Phone: Threads and Schedules are two tabs of one sheet over the chat (iPhone board). */
export function PhoneTabs({ project, on }: { project: string; on: "Threads" | "Schedules" }) {
  return (
    <span style={{ display: "inline-block", width: 210 }}>
      <Seg
        options={["Threads", "Schedules"] as const}
        value={on}
        onChange={(v) => navigate(`/p/${project}/${v.toLowerCase()}`, true)}
      />
    </span>
  );
}
