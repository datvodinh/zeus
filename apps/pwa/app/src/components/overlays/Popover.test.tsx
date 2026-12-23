import { Sheet } from "@app/ui";
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { expect, test } from "vitest";
import { renderScreen } from "../../test/render.tsx";
import { Popover } from "./Popover.tsx";

function Both() {
  const [from, setFrom] = useState<HTMLElement | null>(null);
  const [asks, setAsks] = useState(false);
  return (
    <>
      <button type="button" onClick={(e) => setFrom(e.currentTarget)}>
        Settings
      </button>
      {from && (
        <Popover from={from} label="Settings" onClose={() => setFrom(null)} testId="settings">
          <button type="button" onClick={() => setAsks(true)}>
            Restore
          </button>
          {asks && (
            <Sheet title="Phrase" onClose={() => setAsks(false)} testId="phrase">
              <p>Twelve words</p>
            </Sheet>
          )}
        </Popover>
      )}
    </>
  );
}

test("Escape closes the sheet a popover opened, then the popover", async () => {
  const user = userEvent.setup();
  renderScreen(<Both />, { wide: true });
  await user.click(screen.getByRole("button", { name: "Settings" }));
  await user.click(screen.getByRole("button", { name: "Restore" }));
  expect(screen.getByTestId("phrase")).toBeTruthy();
  await user.keyboard("{Escape}");
  expect(screen.queryByTestId("phrase")).toBeNull();
  expect(screen.getByTestId("settings")).toBeTruthy();
  await user.keyboard("{Escape}");
  expect(screen.queryByTestId("settings")).toBeNull();
});
