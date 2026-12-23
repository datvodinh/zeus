import type { PullVm } from "@app/client";
import { Button } from "@app/ui";
import { useEffect } from "react";
import { useClient } from "../../hooks/useClient.ts";
import { pullKey } from "../../lib/git.ts";
import { later, undo, useStage } from "../../lib/later.ts";
import { isLive } from "./words.ts";

export type MergeStage = "none" | "ready" | "waits" | "sent" | "merged";

export function useMerge(pull: PullVm | undefined, onMerged: () => void) {
  const c = useClient();
  const id = pull ? `merge:${pullKey(pull)}` : "";
  const clock = useStage(id);
  const live = !!pull && isLive(pull.state);
  const late = !!pull && !live && clock === "waits";
  useEffect(() => {
    if (late) undo(id);
  }, [late, id]);
  const stage: MergeStage = live ? clock || "ready" : clock === "sent" ? "merged" : "none";
  return {
    stage,
    onPress: () => {
      if (!pull) return;
      if (stage === "waits") return undo(id);
      const { project, repo, number, headSha } = pull;
      later(id, "", async () => {
        await c.request("prMerge", { project, repo, number, headSha });
        onMerged();
      });
    },
  };
}

const words: Record<MergeStage, string> = {
  none: "",
  ready: "Merge",
  waits: "Undo",
  sent: "Merging",
  merged: "Merged",
};

export function MergeButton({
  pull,
  stage,
  onPress,
}: {
  pull: PullVm;
  stage: MergeStage;
  onPress: () => void;
}) {
  const held = pull.state === "draft" || pull.checks === "failed" || pull.checks === "running";
  return (
    <Button
      wide
      main={stage !== "waits"}
      disabled={stage === "ready" ? held : stage !== "waits"}
      onClick={onPress}
      className={stage === "merged" ? "went" : undefined}
      testId="merge"
    >
      {words[stage]}
    </Button>
  );
}
