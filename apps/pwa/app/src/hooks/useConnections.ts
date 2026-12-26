import type { CredentialInfo } from "@app/protocol";
import { useLater } from "../lib/later.ts";
import { kept } from "./kept.ts";

export const credentials = kept(async (c) => (await c.call("credentialList", {}, "credentials")).credentials);

export const connectionId = (name: string) => `connection:${name}`;

export function useConnections(): { list: CredentialInfo[]; loaded: boolean } {
  const all = credentials.useNow();
  const out = useLater();
  const list = (all ?? []).filter((c) => c.kind === "connection" && !out.has(connectionId(c.name)));
  return { list: list.toSorted((a, b) => a.name.localeCompare(b.name)), loaded: !!all };
}
