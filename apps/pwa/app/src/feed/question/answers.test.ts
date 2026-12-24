import type { AnswerVm } from "@app/client";
import { expect, test } from "vitest";
import { questionVm } from "../../test/vm.ts";
import { blank, closedWords, isMachineAsk, outcome, pick, saidOf, systemName } from "./answers.ts";

const chose = (...chosen: number[]): AnswerVm => ({ chosen, text: "" });

const policy = questionVm({
  from: "policy",
  detail: "terraform apply",
  items: [
    {
      prompt: "Run this?",
      header: "",
      options: [
        { label: "Allow", detail: "" },
        { label: "Deny", detail: "" },
      ],
      recommended: 0,
      multi: false,
    },
  ],
});

const machine = questionVm({
  from: "coordinator",
  action: "machine",
  machines: [{ id: "m1", name: "box", os: "darwin", usedBy: "" }],
});

test("one choice takes the place of the last one, several are ticked and unticked", () => {
  const q = questionVm();
  const once = pick(blank(q), 0, 1, false);
  expect(once).toEqual([chose(1)]);
  expect(pick(once, 0, 0, false)).toEqual([chose(0)]);
  const two = pick(pick(blank(q), 0, 1, true), 0, 0, true);
  expect(two).toEqual([chose(1, 0)]);
  expect(pick(two, 0, 1, true)).toEqual([chose(0)]);
});

test("you said the labels you chose, with your own words under them", () => {
  const q = questionVm();
  expect(saidOf(q, 0, chose(0))).toBe("Postgres");
  expect(saidOf(q, 0, { chosen: [1], text: "on a volume" })).toBe("SQLite\non a volume");
  expect(saidOf(q, 0, chose(9))).toBe("");
  expect(saidOf(q, 0, undefined)).toBe("");
});

test("the Inbox says what an answer did", () => {
  expect(outcome(policy, [chose(0)])).toBe("Allowed");
  expect(outcome(policy, [chose(1)])).toBe("Not allowed");
  expect(isMachineAsk(machine)).toBe(true);
  expect([0, 1, 2].map((i) => outcome(machine, [chose(i)]))).toEqual([
    "Allowed once",
    "Always allowed",
    "Not allowed",
  ]);
  expect(isMachineAsk({ ...machine, machines: [] })).toBe(false);
  expect(outcome(questionVm(), [chose(0)])).toBe("Answered");
  expect(outcome(questionVm(), [{ chosen: [], text: "both" }])).toBe("Answered");
});

test("a system is named as its maker writes it, and an unknown one as it came", () => {
  expect(["macos", "Linux", "windows", "plan9", ""].map(systemName)).toEqual([
    "macOS",
    "Linux",
    "Windows",
    "plan9",
    "",
  ]);
});

test("a closed question says who closed it and where", () => {
  expect(closedWords(questionVm(), "chat")).toBe("Closed");
  expect(closedWords(questionVm({ answeredFrom: "chat" }), "chat")).toBe("Deleted");
  expect(closedWords(questionVm({ answeredFrom: "inbox" }), "chat")).toBe("Deleted in the Inbox");
});
