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
