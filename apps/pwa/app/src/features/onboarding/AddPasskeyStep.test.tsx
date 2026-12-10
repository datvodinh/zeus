import { addPasskey, newRecoveryCodes } from "@app/client";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, test, vi } from "vitest";
import { AddPasskeyStep } from "./AddPasskeyStep.tsx";
import { OnbStep } from "./Onb.tsx";

vi.mock("@app/client", async (orig) => ({
  ...(await orig<typeof import("@app/client")>()),
  addPasskey: vi.fn(),
  newRecoveryCodes: vi.fn(),
}));

const codes = ["aaaa-bbbb-cccc", "dddd-eeee-ffff"];
beforeEach(() => {
  vi.mocked(addPasskey).mockReset().mockResolvedValue({ recoveryCodes: codes });
  vi.mocked(newRecoveryCodes).mockReset().mockResolvedValue({ recoveryCodes: codes });
});

function step() {
  const onDone = vi.fn();
  render(
    <OnbStep value={2}>
      <AddPasskeyStep onDone={onDone} />
    </OnbStep>,
  );
  return { onDone };
}

describe("AddPasskeyStep", () => {
  test("is step 2 of 5, with the step's bars", () => {
    step();
    expect(screen.getByTestId("onb-step").textContent).toBe("Step 2 of 5");
    expect([...document.querySelectorAll(".steps i")].map((i) => i.className)).toEqual([
      "d",
      "n",
      "",
      "",
      "",
    ]);
  });

  test.each([
    ["Add Passkey", () => addPasskey],
    ["Not on This Device", () => newRecoveryCodes],
  ])("%s shows the recovery codes once, then goes on", async (name, call) => {
    const { onDone } = step();
    await userEvent.click(screen.getByRole("button", { name }));
    expect(call()).toHaveBeenCalledTimes(1);
    expect(screen.getByTestId("recovery-codes").textContent).toContain("aaaa-bbbb-cccc");
    expect(onDone).not.toHaveBeenCalled();
    await userEvent.click(screen.getByTestId("codes-continue"));
    expect(onDone).toHaveBeenCalledTimes(1);
  });

  test("a passkey that comes with no new codes goes straight on", async () => {
    vi.mocked(addPasskey).mockResolvedValue({ recoveryCodes: [] });
    const { onDone } = step();
    await userEvent.click(screen.getByRole("button", { name: "Add Passkey" }));
    expect(onDone).toHaveBeenCalledTimes(1);
  });

  test("a failure stays on the step with the words", async () => {
    vi.mocked(addPasskey).mockRejectedValue(new Error("No passkey was made"));
    const { onDone } = step();
    await userEvent.click(screen.getByRole("button", { name: "Add Passkey" }));
    expect((await screen.findByTestId("error")).textContent).toBe("No passkey was made");
    expect(onDone).not.toHaveBeenCalled();
  });
});
