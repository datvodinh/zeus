import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test } from "vitest";
import { RelayRow } from "./Relay.tsx";

test("the sender's side says Sent to the thread by its title, with the gist, and can open the thread", async () => {
  render(
    <RelayRow sent thread="t2" title="Fix currency" gist="Please rebase">
      <p>whole message</p>
    </RelayRow>,
  );
  const row = screen.getByTestId("relay-sent");
  expect(row.querySelector("summary")?.textContent).toContain("Sent to Fix currency");
  expect(row.querySelector(".relay-gist")?.textContent).toBe("Please rebase");
  expect(screen.getByTestId("relay-body").textContent).toContain("whole message");
  await userEvent.click(screen.getByRole("button", { name: "Open thread" }));
  expect(location.pathname).toBe("/t/t2");
});

test("it starts folded and a click on the line opens it", async () => {
  render(
    <RelayRow sent thread="t2" title="x" gist="g">
      body
    </RelayRow>,
  );
  const row = screen.getByTestId<HTMLDetailsElement>("relay-sent");
  expect(row.open).toBe(false);
  await userEvent.click(row.querySelector("summary") as HTMLElement);
  expect(row.open).toBe(true);
});

test("a thread without a title is called Thread", () => {
  render(
    <RelayRow sent thread="t2" title="" gist="">
      body
    </RelayRow>,
  );
  expect(screen.getByTestId("relay-sent").querySelector("b")?.textContent).toBe("Thread");
});

test("the receiving side says From the coordinator and offers no thread to open", () => {
  render(
    <RelayRow sent={false} thread="" title="ignored" gist="Rebase">
      body
    </RelayRow>,
  );
  expect(screen.getByTestId("relay-received").querySelector("summary")?.textContent).toContain(
    "From the coordinator",
  );
  expect(screen.queryByRole("button", { name: "Open thread" })).toBeNull();
});
