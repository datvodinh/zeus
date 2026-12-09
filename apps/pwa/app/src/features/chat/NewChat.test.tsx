import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { NewChat } from "./NewChat.tsx";

const starts = () => screen.getAllByTestId("first-message").map((b) => b.textContent);

test("a project with a repository offers first messages about its code and names repository and computer", () => {
  render(<NewChat name="Site" repos={["acme/site"]} host="Studio" away={false} onSend={() => {}} />);
  expect(starts()).toEqual(["Look around the code", "Run the tests", "What changed this week?"]);
  expect(screen.getByTestId("new-chat-line").textContent).toBe("site · Studio");
  expect(screen.getByText("Site").tagName).toBe("B");
});

test("a project without a repository offers general first messages and shows only the computer", () => {
  render(<NewChat name="Site" repos={[]} host="Studio" away={false} onSend={() => {}} />);
  expect(starts()).toEqual(["What can you do?", "Help me plan something", "Look something up"]);
  expect(screen.getByTestId("new-chat-line").textContent).toBe("Studio");
});

test("clicking a first message sends its text", async () => {
  const onSend = vi.fn();
  render(<NewChat name="Site" repos={["acme/site"]} host="" away={false} onSend={onSend} />);
  await userEvent.click(screen.getByRole("button", { name: "Run the tests" }));
  expect(onSend).toHaveBeenCalledExactlyOnceWith("Run the tests");
});

test("while the coordinator's computer is away no first message is offered", () => {
  render(<NewChat name="Site" repos={["acme/site"]} host="Studio" away onSend={() => {}} />);
  expect(screen.queryByTestId("first-messages")).toBeNull();
});
