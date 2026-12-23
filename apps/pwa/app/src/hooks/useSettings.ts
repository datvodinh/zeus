import type { Client } from "@app/client";
import type { Settings } from "@app/protocol";
import { useMemo } from "react";
import { toast } from "../lib/toast.ts";
import { kept } from "./kept.ts";
import { useClient } from "./useClient.ts";

export type Save = (patch: Partial<Settings>) => void;

const settings = kept((c) => c.call("settingsGet", {}, "settings"));

export async function putSettings(c: Client, patch: Partial<Settings>) {
  const next = { ...(settings.now(c) ?? (await settings.read(c))), ...patch };
  await settings.change(c, next, () => c.request("settingsSet", next));
}

export function useSettings(): {
  s: Settings | undefined;
  put: (patch: Partial<Settings>) => Promise<void>;
  save: Save;
} {
  const c = useClient();
  const s = settings.useNow();
  const does = useMemo(() => {
    const put = (patch: Partial<Settings>) => putSettings(c, patch);
    return { put, save: (patch: Partial<Settings>) => void put(patch).catch((e: Error) => toast(e.message)) };
  }, [c]);
  return { s, ...does };
}
