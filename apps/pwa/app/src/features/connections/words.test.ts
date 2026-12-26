import { ConnectionUseSchema, CredentialInfoSchema } from "@app/protocol";
import { create } from "@bufbuild/protobuf";
import { expect, test } from "vitest";
import { allowedLine, firstLine, hostsOf, placeLine, ready, revokeAllWords } from "./words.ts";

const used = (
  u: Partial<{ thread: string; schedule: string; projectName: string; running: boolean; sinceMs: bigint }>,
) => create(ConnectionUseSchema, u);
const conn = (allowed: ReturnType<typeof used>[]) =>
  create(CredentialInfoSchema, { kind: "connection", name: "stripe", allowed });

test("a row says where a connection is allowed, threads then schedules", () => {
  expect(allowedLine(conn([]))).toBe("Nowhere yet");
  expect(allowedLine(conn([used({ thread: "t1" })]))).toBe("1 thread");
  expect(allowedLine(conn([used({ schedule: "s1" })]))).toBe("1 schedule");
  expect(allowedLine(conn([used({ thread: "t1" }), used({ thread: "t2" }), used({ schedule: "s1" })]))).toBe(
    "2 threads, 1 schedule",
  );
});

test("a row shows the description's first line that has words", () => {
  expect(firstLine("")).toBe("");
  expect(firstLine("\n  Payments in test mode \nnever live charges")).toBe("Payments in test mode");
});

test("a use names its project and since when, one in a schedule only that", () => {
  const now = Date.UTC(2026, 11, 14, 12);
  const line = (u: Parameters<typeof used>[0]) => placeLine(used(u), now);
  const billing = { thread: "t1", projectName: "Billing web" };
  expect(line({ ...billing, sinceMs: BigInt(now - 2 * 3600_000) })).toBe("Billing web, allowed 2 h ago");
  expect(line({ thread: "t1", sinceMs: BigInt(now - 10_000) })).toBe("allowed now");
  expect(line({ ...billing, running: true })).toBe("Billing web, in use");
  expect(line({ schedule: "s1", projectName: "Billing web" })).toBe("Billing web, schedule");
});

test("taking it from every thread says who loses it and who keeps it", () => {
  const two = [used({ thread: "t1" }), used({ thread: "t2" })];
  expect(revokeAllWords(conn([...two, used({ schedule: "s1" })])).words).toBe(
    "2 threads lose it and ask again. Schedules keep it.",
  );
  expect(revokeAllWords(conn([used({ thread: "t1" })])).words).toBe("1 thread loses it and asks again.");
});

test("a new connection needs words and a value under a name a shell takes", () => {
  const value = { key: "STRIPE_KEY", value: "sk_test" };
  expect(ready("Payments", [value])).toBe(true);
  expect(ready("  ", [value])).toBe(false);
  expect(ready("Payments", [])).toBe(false);
  expect(ready("Payments", [value, { key: "stripe key", value: "x" }])).toBe(false);
  expect(ready("Payments", [{ ...value, value: " " }])).toBe(false);
  expect(hostsOf(" API.stripe.com, files.stripe.com\n")).toEqual(["api.stripe.com", "files.stripe.com"]);
});
