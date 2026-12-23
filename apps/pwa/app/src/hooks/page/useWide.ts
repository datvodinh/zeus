import { useDesk } from "@app/ui";
import { usePlace } from "./usePlace.ts";

export const useWideWindow = useDesk;

export function useWide(): boolean {
  const wide = useDesk();
  const place = usePlace();
  return wide && place === "main";
}
