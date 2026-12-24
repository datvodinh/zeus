import * as fc from "fast-check";
import { expect, test } from "vitest";
import { type CodeStep, type CodeTurn, nextCode } from "./usePairCode.ts";

const step: fc.Arbitrary<CodeStep> = fc.oneof(
  fc.record({ kind: fc.constant("tick" as const), ranOut: fc.boolean(), started: fc.boolean() }),
  fc.constant({ kind: "new" as const }),
  fc.constant({ kind: "copy" as const }),
);

// Bug: a setup code ran out and was renewed silently, so the command copied before failed (guided-onboarding W2).
// Fix: a code that ran out unused is replaced with the old command marked expired (D6); a used one never is.
test("a code is never replaced without the card marking the old command expired", () => {
  // Property: the code changes only on New Command or a tick where it ran out unused; the notice is up from such a
  // tick until the next Copy or New Command, and at no other time.
  fc.assert(
    fc.property(fc.array(step, { maxLength: 60 }), (steps) => {
      let s: CodeTurn = { n: 0, expired: false };
      let owed = false;
      for (const st of steps) {
        const next = nextCode(s, st);
        const ranOutUnused = st.kind === "tick" && st.ranOut && !st.started;
        if (next.n !== s.n) {
          expect(next.n).toBe(s.n + 1);
          expect(st.kind === "new" || ranOutUnused).toBe(true);
        }
        if (ranOutUnused) owed = true;
        if (st.kind === "new" || st.kind === "copy") owed = false;
        expect(next.expired).toBe(owed);
        s = next;
      }
    }),
  );
});
