import type { SetupCodeVm } from "@app/client";

export type PairStage = "waiting" | "nocontact" | "joining" | "approve" | "approved" | "online" | "failed";

/** A minute with nothing from the computer: what happens before it reaches the broker can't be seen (D5). */
export const NO_CONTACT_MS = 60000;

/** Where the card is, from the broker's word on the code and how long it has heard nothing. */
export function pairStage(p: SetupCodeVm | undefined, quietFor: number): PairStage {
  switch (p?.state) {
    case "joining":
      return "joining";
    case "awaiting_approval":
      return "approve";
    case "approved":
      return "approved";
    case "online":
      return "online";
    case "failed":
      return p.failure === "code_expired" ? "waiting" : "failed";
    default:
      return quietFor >= NO_CONTACT_MS ? "nocontact" : "waiting";
  }
}

/** The heading and words of a failure, and whether Done stands beside New Command. */
export function failureCopy(
  failure: string,
  machine: string,
): { title: string; text: string; done: boolean } {
  const name = machine || "Your Computer";
  switch (failure) {
    case "code_used":
      return {
        title: "This Code Was Already Used",
        text: "Another computer used it first. If that wasn't you, nothing joined: you were never asked to approve it.",
        done: false,
      };
    case "approval_timeout":
      return {
        title: `${name} Stopped Waiting`,
        text: `No approval came within 15 minutes. Run the new command on ${machine || "it"}; it keeps its name.`,
        done: false,
      };
    case "stopped":
      return {
        title: `${name} Stopped Waiting`,
        text: `Its command stopped before you approved it. Run the new command on ${machine || "it"}; it keeps its name.`,
        done: false,
      };
    case "denied":
      return {
        title: `${name} Was Denied`,
        text: "It can't join with this code. To pair it after all, run a new command on it.",
        done: true,
      };
    default:
      return {
        title: "It Couldn't Prove Its Key",
        text: "What it signed doesn't match the key it joined with, so nothing joined. Run the new command on the computer you meant to add.",
        done: false,
      };
  }
}
