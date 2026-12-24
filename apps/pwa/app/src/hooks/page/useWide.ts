import { useDesk } from "@app/ui";
import { usePlace } from "./usePlace.ts";

export function useWide(): boolean {
  const wide = useDesk();
  const place = usePlace();
  return wide && place === "main";
}
