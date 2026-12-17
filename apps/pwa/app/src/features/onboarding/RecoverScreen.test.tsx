import { recoverPasskey } from "@app/client";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, test, vi } from "vitest";
import { RecoverScreen } from "./RecoverScreen.tsx";

vi.mock("@app/client", async (orig) => ({
  ...(await orig<typeof import("@app/client")>()),
  recoverPasskey: vi.fn(),
}));

beforeEach(() => {
  vi.mocked(recoverPasskey).mockReset().mockResolvedValue({ recoveryCodes: [] });
});

describe("RecoverScreen", () => {
  test("Add Passkey sends the link's token and goes on", async () => {
    const onDone = vi.fn();
    render(<RecoverScreen token="link-1" onDone={onDone} />);
    await userEvent.click(screen.getByTestId("recover-add"));
    expect(recoverPasskey).toHaveBeenCalledWith("link-1");
    expect(onDone).toHaveBeenCalledTimes(1);
  });

  test("an owner with no recovery codes yet gets them once before going on", async () => {
    vi.mocked(recoverPasskey).mockResolvedValue({ recoveryCodes: ["aaaa-bbbb-cccc"] });
    const onDone = vi.fn();
    render(<RecoverScreen token="link-1" onDone={onDone} />);
    await userEvent.click(screen.getByTestId("recover-add"));
    expect(screen.getByTestId("recovery-codes").textContent).toContain("aaaa-bbbb-cccc");
    await userEvent.click(screen.getByTestId("codes-continue"));
    expect(onDone).toHaveBeenCalledTimes(1);
  });
});
