import type { QuestionVm } from "@app/client";
import { QuestionPanel } from "../../feed/question/QuestionPanel.tsx";
import { useNow } from "../../hooks/useNow.ts";
import { age } from "../../lib/format.ts";
import { ItemHead } from "./ItemHead.tsx";

/** A question's page: the head, the question as the title, then its options and your own words. */
export function QuestionPage({ q }: { q: QuestionVm }) {
  const now = useNow(30000);
  return (
    <div className="iitem" data-testid="question-page">
      <ItemHead
        project={q.project}
        projectName={q.projectName || "Coordinator"}
        from={q.from === "coordinator" ? "Coordinator" : q.threadTitle}
        age={age(q.createdMs, now)}
        title={q.items[0]?.prompt ?? ""}
      />
      <QuestionPanel q={q} from="inbox" variant="page" />
    </div>
  );
}
