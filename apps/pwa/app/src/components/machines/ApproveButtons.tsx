import { Button } from "@app/ui";
import type { Approve } from "../../hooks/machines/useApprove.ts";

export function ApproveButtons({ approve }: { approve: Approve }) {
  return (
    <div className="pair">
      <Button onClick={() => void approve.decide("revoke")} testId="reject">
        No
      </Button>
      <Button main onClick={() => void approve.decide("approve")} testId="approve-add">
        Yes, Add It
      </Button>
    </div>
  );
}
