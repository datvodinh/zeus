import type { PullVm, ThreadVm } from "@app/client";
import type { Opened } from "./calls/opened.ts";
import type { StepsOf } from "./calls/useSteps.ts";
import type { Live } from "./calls/words.ts";

export interface At {
  stream: string;
  project: string;
  inThread: boolean;
  thread?: ThreadVm | null;
  threads: ThreadVm[];
  pulls: PullVm[];
  base: string;
  /** It came while the page was open. */
  isNew: (id: string) => boolean;
  live: Live;
  steps: StepsOf;
  onEdit?: (text: string) => void;
  opened: Opened;
}
