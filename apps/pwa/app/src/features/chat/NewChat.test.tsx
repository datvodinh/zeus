import { render, screen } from "@testing-library/react";
import { expect, test } from "vitest";
import { NewChat } from "./NewChat.tsx";

const starts = () => screen.getAllByTestId("first-message").map((b) => b.textContent);

test("a project without a repository offers general first messages and shows only the computer", () => {
  render(<NewChat name="Site" repos={[]} host="Studio" away={false} onSend={() => {}} />);
  expect(starts()).toEqual(["What can you do?", "Help me plan something", "Look something up"]);
  expect(screen.getByTestId("new-chat-line").textContent).toBe("Studio");
});
