import { useClear } from "../../hooks/page/useClear.ts";
import { useConnections } from "../../hooks/useConnections.ts";

/** Whether there is no key, so that there is no list. */
export function useKeysClear(): boolean {
  const { list, loaded } = useConnections();
  return useClear(loaded, list.length);
}
