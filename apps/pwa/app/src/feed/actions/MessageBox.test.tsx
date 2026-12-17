import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, test } from "vitest";
import { draftOf, keepDraft } from "../../lib/drafts.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { wrapper } from "../../test/render.tsx";
import { MessageBox } from "./MessageBox.tsx";

let drawn = 0;

function Screen() {
  drawn++;
  return <MessageBox stream="thread:t1" send={async () => {}} />;
}

afterEach(() => {
  cleanup();
  keepDraft("thread:t1", "");
  drawn = 0;
});

test("typing redraws the box and not the screen that holds it", async () => {
  render(<Screen />, { wrapper: wrapper({ client: new FakeClient() }).Wrap });
  const before = drawn;
  const field = screen.getByRole<HTMLTextAreaElement>("textbox", { name: "Message" });
  await userEvent.type(field, "Hello there");
  expect(field.value).toBe("Hello there");
  expect(draftOf("thread:t1")).toBe("Hello there");
  expect(drawn).toBe(before);
});
