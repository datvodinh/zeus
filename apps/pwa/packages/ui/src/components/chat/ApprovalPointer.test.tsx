import { render, screen } from "@testing-library/react";
import { expect, test } from "vitest";
import { ApprovalPointer } from "./ApprovalPointer.tsx";

const text = () => screen.getByTestId("approval-pointer").textContent;

test.each([
  [undefined, "Waiting for approval · deploy"],
  ["", "Waiting for approval · deploy"],
  ["pending", "Waiting for approval · deploy"],
  ["allowed", "Approved · deploy"],
  ["denied", "Denied · deploy"],
  ["expired", "Expired · deploy"],
  ["anything_else", "Expired · deploy"],
])("status %j reads %j", (status, want) => {
  render(<ApprovalPointer action="deploy" thread="" status={status} />);
  expect(text()).toBe(want);
});

test("names the thread after the action when there is one", () => {
  render(<ApprovalPointer action="deploy" thread="Ship v2" status="allowed" />);
  expect(text()).toBe("Approved · deploy · Ship v2");
});
