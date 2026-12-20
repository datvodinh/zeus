import type { AnswerVm, QuestionVm } from "@app/client";
import { expect, test } from "vitest";
import { questionVm } from "../../test/vm.ts";
import { closedWords, folded, isMachineAsk, systemName } from "./answers.ts";

const said = (q: QuestionVm, a: AnswerVm | undefined) => folded(q, 0, a);
const pick = (...chosen: number[]): AnswerVm => ({ chosen, text: "" });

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

test("a question folds to its header, or its prompt, and the labels you chose with your own words last", () => {
  const q = questionVm();
  expect(said(q, pick(0))).toEqual({ small: "Database", said: "Postgres", no: false });
  expect(said(q, { chosen: [1], text: "on a volume" })).toEqual({
    small: "Database",
    said: "SQLite, on a volume",
    no: false,
  });
  expect(said(q, undefined).said).toBe("");
  const bare = questionVm();
  for (const it of bare.items) it.header = "";
  expect(said(bare, pick(9))).toEqual({ small: "Which database?", said: "", no: false });
});

test("a confirmation folds to the command and what happened to it", () => {
  expect(said(policy, pick(0))).toEqual({ small: "terraform apply", said: "Allowed", no: false });
  expect(said(policy, pick(1))).toEqual({ small: "terraform apply", said: "Not allowed", no: true });
});

test("a machine ask folds to the machine and one of three answers", () => {
  expect(isMachineAsk(machine)).toBe(true);
  expect(said(machine, pick(0))).toEqual({ small: "box · macOS", said: "Allowed once", no: false });
  expect(said(machine, pick(1)).said).toBe("Always allowed");
  expect(said(machine, pick(2))).toEqual({ small: "box · macOS", said: "Not allowed", no: true });
  expect(isMachineAsk({ ...machine, machines: [] })).toBe(false);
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
