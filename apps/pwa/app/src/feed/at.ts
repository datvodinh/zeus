import type { PullVm, ThreadVm } from "@app/client";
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
  asking: ReadonlySet<string>;
  live: Live;
  steps: StepsOf;
  onEdit?: (text: string) => void;
  open: ReadonlySet<string>;
  toggle: (id: string) => void;
}
