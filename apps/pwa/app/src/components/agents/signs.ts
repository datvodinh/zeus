import type { Machine, MachineSignIn } from "@app/protocol";
import { planName } from "../../lib/names.ts";

export function planOf(s: MachineSignIn | undefined): string {
  if (!s || s.state === "no") return "Not signed in";
  if (s.state !== "yes") return "Known once it runs";
  if (s.kind === "api_key") return "API key";
  return planName(s.plan) || s.account || "Signed in";
}

export const signInOn = (m: Machine, harness: string): MachineSignIn | undefined =>
  m.signIns.find((s) => s.harness === harness);

export function readyOn(machines: Machine[], harness: string): Machine | undefined {
  const state = (m: Machine) => signInOn(m, harness)?.state;
  return machines.find((m) => state(m) === "yes") ?? machines.find((m) => state(m) !== "no");
}
