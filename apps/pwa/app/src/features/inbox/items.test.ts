import { expect, test } from "vitest";
import { approvalVm, inboxView, loginVm, questionVm } from "../../test/vm.ts";
import { aboutOf, inboxItems, named } from "./items.ts";

const none = () => false;

test("the newest first, and a step that asks by a question stands once, as that question", () => {
  const inbox = inboxView({
    pending: [
      approvalVm({ id: "a1", question: "q1", createdMs: 3 }),
      approvalVm({ id: "a2", createdMs: 1 }),
      approvalVm({ id: "a3", question: "gone", createdMs: 4 }),
    ],
    questions: [questionVm({ id: "q1", createdMs: 3 })],
    logins: [loginVm({ id: "l1", createdMs: 2 })],
  });
  const items = inboxItems(inbox, none);
  expect(items.map((it) => it.id)).toEqual(["a3", "q1", "l1", "a2"]);
  expect(named(items, "a1")?.id).toBe("q1");
});

test("what you answered is out of the list until it is sent or comes back", () => {
  const inbox = inboxView({ questions: [questionVm({ id: "q1" }), questionVm({ id: "q2" })] });
  expect(inboxItems(inbox, (id) => id === "q1").map((it) => it.id)).toEqual(["q2"]);
});

test("a row says what is asked and who asks", () => {
  const [step] = inboxItems(
    inboxView({ pending: [approvalVm({ why: "Push it?", projectName: "Site" })] }),
    none,
  );
  expect(step && aboutOf(step)).toMatchObject({ ask: "Push it?", from: "Site", thread: "t1" });
  const pair = approvalVm({ action: "pair", detail: "Mini", projectName: "", project: "" });
  const [machine] = inboxItems(inboxView({ pending: [pair] }), none);
  expect(machine && aboutOf(machine).from).toBe("New machine");
});

const step = (over: Parameters<typeof approvalVm>[0]) => inboxView({ pending: [approvalVm(over)] });

test.each([
  ["the code to compare", step({ action: "pair", detail: "Mini", fingerprint: "482 913" }), "482 913"],
  ["the first line that would run", step({ why: "Publish?", detail: "\n  cd docs\npnpm deploy" }), "cd docs"],
  ["nothing twice", step({ why: "Clean the build", detail: "Clean the build" }), ""],
  ["the code to type", inboxView({ logins: [loginVm({ code: "QZ7M-4KTB" })] }), "QZ7M-4KTB"],
  [
    "the command a question is about",
    inboxView({ questions: [questionVm({ detail: "git push" })] }),
    "git push",
  ],
  ["nothing for a plain question", inboxView({ questions: [questionVm()] }), ""],
])("a row adds %s", (_, inbox, want) => {
  const [it] = inboxItems(inbox, none);
  expect(it && aboutOf(it).fact).toBe(want);
});

const about = (inbox: Parameters<typeof inboxView>[0]) =>
  inboxItems(inboxView(inbox), none).map((it) => [aboutOf(it).machine, aboutOf(it).kind])[0];

test("a machine is named where no chat asks; the coordinator's own sign-in is not called one", () => {
  expect(about({ pending: [approvalVm({ action: "pair", detail: "Mini (linux amd64)" })] })).toEqual([
    "Mini",
    "New machine",
  ]);
  expect(about({ logins: [loginVm({ machineName: "Studio" })] })).toEqual(["Studio", "Machine"]);
  expect(about({ logins: [loginVm({ machine: "coordinator", machineName: "Coordinator" })] })).toEqual([
    "Coordinator",
    undefined,
  ]);
});
