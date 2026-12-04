import type { Backup } from "@app/protocol";
import { useLoad } from "./useClient.ts";

/** The backups the broker keeps: whether backup is on (a key is set) and each project's newest one. */
export function useBackups(): { on: boolean; loaded: boolean; backups: Backup[]; reload: () => void } {
  const list = useLoad((c) => c.call("backupList", {}, "backups"), []);
  return {
    on: !!list.data?.publicKey,
    loaded: !!list.data,
    backups: list.data?.backups ?? [],
    reload: list.reload,
  };
}
