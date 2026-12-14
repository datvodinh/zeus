import { ConnectionUseSchema, CredentialInfoSchema } from "@app/protocol";
import { create } from "@bufbuild/protobuf";
import { expect, test } from "vitest";
import {
  allowedLine,
  connectionsOf,
  deleteWords,
  firstLine,
  placeLine,
  revokeAllWords,
  revokeWords,
} from "./words.ts";

const use = (
  u: Partial<{ thread: string; schedule: string; projectName: string; title: string; sinceMs: bigint }>,
) => create(ConnectionUseSchema, u);
const conn = (allowed: ReturnType<typeof use>[]) =>
  create(CredentialInfoSchema, { kind: "connection", name: "stripe", allowed });

test("a row says where a connection is allowed, threads then schedules", () => {
  expect(allowedLine(conn([]))).toBe("Not allowed anywhere yet");
  expect(allowedLine(conn([use({ thread: "t1" })]))).toBe("Allowed in 1 thread");
  expect(allowedLine(conn([use({ schedule: "s1" })]))).toBe("Allowed in 1 schedule");
  expect(allowedLine(conn([use({ thread: "t1" }), use({ thread: "t2" }), use({ schedule: "s1" })]))).toBe(
    "Allowed in 2 threads · 1 schedule",
  );
});

test("a row shows the description's first line that has words", () => {
  expect(firstLine("")).toBe("");
  expect(firstLine("\n  Payments in test mode \nnever live charges")).toBe("Payments in test mode");
});

test("the list holds connections only: the GitHub token is not one", () => {
  const all = [
    create(CredentialInfoSchema, { kind: "github_token", name: "github" }),
    create(CredentialInfoSchema, { kind: "connection", name: "stripe" }),
  ];
  expect(connectionsOf(all).map((c) => c.name)).toEqual(["stripe"]);
});

test("a use names its project, what it is and since when", () => {
  const now = Date.UTC(2026, 11, 14, 12);
  expect(
    placeLine(use({ thread: "t1", projectName: "Billing web", sinceMs: BigInt(now - 2 * 3600_000) }), now),
  ).toBe("Billing web · thread · allowed 2h ago");
  expect(placeLine(use({ thread: "t1", sinceMs: BigInt(now - 10_000) }), now)).toBe("thread · allowed now");
  expect(placeLine(use({ schedule: "s1", projectName: "Billing web", sinceMs: BigInt(now) }), now)).toMatch(
    /^Billing web · schedule · saved /,
  );
});

test("each confirmation says what it ends", () => {
  expect(revokeWords("stripe", "Fix refund rounding")).toEqual({
    title: "Revoke stripe in “Fix refund rounding”?",
    message: "Its run stops and its file goes. The thread asks you again the next time it needs stripe.",
  });
  const c = conn([use({ thread: "t1" }), use({ thread: "t2" }), use({ schedule: "s1" })]);
  expect(revokeAllWords(c).message).toBe(
    "2 threads lose it and ask again. Schedules that name it keep it: change them in Schedules.",
  );
  expect(deleteWords(c)).toEqual({
    title: "Delete stripe?",
    message: "2 threads lose it, 1 schedule no longer names it, and its values are deleted from the vault.",
  });
  expect(deleteWords(conn([])).message).toBe("Its values are deleted from the vault.");
});
