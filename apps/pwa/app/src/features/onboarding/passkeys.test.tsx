import {
  addPasskey,
  newRecoveryCodes,
  passkeySignIn,
  recoverPasskey,
  signOut,
  useRecoveryCode,
} from "@app/client";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, expect, test, vi } from "vitest";
import { AddPasskeyStep } from "./AddPasskeyStep.tsx";
import { PasskeyStep } from "./PasskeyStep.tsx";
import { RecoverScreen } from "./RecoverScreen.tsx";

vi.mock("@app/client", async (orig) => ({
  ...(await orig<typeof import("@app/client")>()),
  addPasskey: vi.fn(),
  newRecoveryCodes: vi.fn(),
  passkeySignIn: vi.fn(),
  recoverPasskey: vi.fn(),
  signOut: vi.fn(),
  useRecoveryCode: vi.fn(),
}));

const codes = { recoveryCodes: ["aaaa-bbbb-cccc", "dddd-eeee-ffff"] };

beforeEach(() => {
  vi.mocked(addPasskey).mockReset().mockResolvedValue(codes);
  vi.mocked(newRecoveryCodes).mockReset().mockResolvedValue(codes);
  vi.mocked(recoverPasskey).mockReset().mockResolvedValue(codes);
  vi.mocked(passkeySignIn).mockReset().mockResolvedValue();
  vi.mocked(signOut).mockReset().mockResolvedValue({});
  vi.mocked(useRecoveryCode).mockReset().mockResolvedValue({});
});

const press = (testId: string) => userEvent.click(screen.getByTestId(testId));

test.each([
  ["add-passkey", addPasskey],
  ["no-passkey", newRecoveryCodes],
])("%s shows the recovery codes once, then goes on", async (button, call) => {
  const onDone = vi.fn();
  render(<AddPasskeyStep onDone={onDone} />);
  await press(button);
  expect(call).toHaveBeenCalledOnce();
  expect((await screen.findByTestId("recovery-codes")).textContent).toContain("aaaa-bbbb-cccc");
  expect(onDone).not.toHaveBeenCalled();
  await press("codes-saved");
  expect(onDone).toHaveBeenCalledOnce();
});

test("a passkey that comes with no new codes goes straight on", async () => {
  vi.mocked(addPasskey).mockResolvedValue({ recoveryCodes: [] });
  const onDone = vi.fn();
  render(<AddPasskeyStep onDone={onDone} />);
  await press("add-passkey");
  await waitFor(() => expect(onDone).toHaveBeenCalledOnce());
});

test("a passkey that was not made says why and stays", async () => {
  vi.mocked(addPasskey).mockRejectedValue(new Error("No passkey was made"));
  const onDone = vi.fn();
  render(<AddPasskeyStep onDone={onDone} />);
  await press("add-passkey");
  expect((await screen.findByTestId("error")).textContent).toBe("No passkey was made");
  expect(onDone).not.toHaveBeenCalled();
});

test("the recovery link adds a passkey with its token, and shows new codes before it goes on", async () => {
  const onDone = vi.fn();
  render(<RecoverScreen token="link-1" onDone={onDone} />);
  await press("recover-add");
  expect(recoverPasskey).toHaveBeenCalledWith("link-1");
  expect(await screen.findByTestId("recovery-codes")).toBeTruthy();
  await press("codes-saved");
  expect(onDone).toHaveBeenCalledOnce();
});

test("a sign-in that needs the passkey uses it, or says why it could not", async () => {
  vi.mocked(passkeySignIn).mockRejectedValueOnce(new Error("No passkey was used"));
  const onDone = vi.fn();
  render(<PasskeyStep onDone={onDone} />);
  await press("passkey-go");
  expect((await screen.findByTestId("error")).textContent).toBe("No passkey was used");
  expect(onDone).not.toHaveBeenCalled();
  await press("passkey-go");
  await waitFor(() => expect(onDone).toHaveBeenCalledOnce());
  expect(screen.queryByTestId("error")).toBeNull();
});

test("a recovery code stands in for the passkey, and a refused one says why", async () => {
  vi.mocked(useRecoveryCode).mockRejectedValueOnce(new Error("That code was used already"));
  const onDone = vi.fn();
  render(<PasskeyStep onDone={onDone} />);
  await press("use-recovery-code");
  expect(screen.getByTestId<HTMLButtonElement>("recovery-go").disabled).toBe(true);
  await userEvent.type(screen.getByTestId("recovery-code"), " abcd-efgh ");
  await press("recovery-go");
  expect((await screen.findByRole("alert")).textContent).toBe("That code was used already");
  await userEvent.type(screen.getByTestId("recovery-code"), "{Enter}");
  await waitFor(() => expect(onDone).toHaveBeenCalledOnce());
  expect(useRecoveryCode).toHaveBeenLastCalledWith("abcd-efgh");
  expect(passkeySignIn).not.toHaveBeenCalled();
});

test("Back from the passkey signs out, so another way in can be picked", async () => {
  const onDone = vi.fn();
  render(<PasskeyStep onDone={onDone} />);
  await press("back");
  await waitFor(() => expect(onDone).toHaveBeenCalledOnce());
  expect(signOut).toHaveBeenCalledOnce();
  expect(passkeySignIn).not.toHaveBeenCalled();
});
