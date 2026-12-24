import { type Client, stepped } from "@app/client";
import type { Machine } from "@app/protocol";
import { toast } from "../../lib/toast.ts";

export type Pictures = "on" | "off" | undefined;

export function picturesOf(m: Machine | undefined): Pictures {
  const state = m?.screen?.snapshots?.state;
  return state === "on" || state === "off" ? state : undefined;
}

export async function keepPictures(c: Client, machine: string, on: boolean) {
  const send = () =>
    c.request("machineDecide", { machine, decision: "update", harnesses: [], screenSnapshots: on });
  try {
    await (on ? stepped(send) : send());
  } catch (e) {
    toast((e as Error).message);
  }
}
