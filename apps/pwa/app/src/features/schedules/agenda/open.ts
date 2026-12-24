import type { Schedule } from "@app/protocol";
import { navigate } from "../../../lib/router.ts";
import { isBad } from "../words.ts";
import type { Slot } from "./day.ts";

export const schedulePath = (s: Schedule) => `/schedules/${s.project}/${s.id}`;

export function openSlot({ s, run }: Slot) {
  navigate(run?.thread && s.kind === "agent" && !isBad(run) ? `/t/${run.thread}` : schedulePath(s));
}
