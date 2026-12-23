import type { Machine, MachineSignIn } from "@app/protocol";

export function planOf(s: MachineSignIn | undefined): string {
  if (!s || s.state === "no") return "Not signed in";
  if (s.state !== "yes") return "Known once it runs";
  if (s.kind === "api_key") return "API key";
  return s.plan || s.account || "Signed in";
}

export const signInOn = (m: Machine, harness: string): MachineSignIn | undefined =>
  m.signIns.find((s) => s.harness === harness);

export const signedIn = (m: Machine, harness: string): boolean => signInOn(m, harness)?.state === "yes";
