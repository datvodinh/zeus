import { openFile } from "../../lib/fileOpen.ts";
import { navigate } from "../../lib/router.ts";
import { seedThread } from "../../lib/threadSeed.ts";
import type { Hit } from "./hits.ts";

export function openHit(h: Hit, q: string) {
  if (h.kind === "new") seedThread({ words: q.trim() });
  if (h.file) openFile(h.file);
  else if (h.to) navigate(h.to);
}
