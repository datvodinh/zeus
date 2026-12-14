import type { Approve } from "../../hooks/useApprove.ts";

/** Reject on the left, Approve and Add (Approve with Passkey for an owner with one) on the right; they never
 * scroll with the page. */
export function ApproveButtons({ approve }: { approve: Approve }) {
  return (
    <div className="pinrow">
      <button
        type="button"
        className="mbtn lg dest"
        onClick={() => approve.decide("revoke")}
        data-testid="reject"
      >
        Reject
      </button>
      <button
        type="button"
        className="mbtn pri lg"
        onClick={() => approve.decide("approve")}
        data-testid="approve-add"
      >
        {approve.passkey ? "Approve with Passkey" : "Approve and Add"}
      </button>
    </div>
  );
}
