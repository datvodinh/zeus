import { type AuthState, addPasskey, signOut, stepUp } from "@app/client";
import { screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import { AuthContext } from "../../hooks/useAuth.ts";
import { clearLater } from "../../lib/later.ts";
import { hideToast, useToast } from "../../lib/toast.ts";
import { credential } from "../../test/controlKit.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { Accounts } from "./Accounts.tsx";

vi.mock("@app/client", async (orig) => ({
  ...(await orig<typeof import("@app/client")>()),
  signOut: vi.fn(() => Promise.resolve()),
  addPasskey: vi.fn(),
  stepUp: vi.fn(),
}));

beforeEach(() => {
  vi.mocked(addPasskey).mockReset().mockResolvedValue({});
  vi.mocked(signOut).mockClear();
  vi.mocked(stepUp).mockReset().mockResolvedValue();
});
afterEach(() => {
  clearLater();
  hideToast();
  localStorage.clear();
  vi.unstubAllGlobals();
});

function Said() {
  return <output data-testid="said">{useToast()?.text}</output>;
}

const everyone = { email: true, github: true, apple: true };

const noTokens = () =>
  new FakeClient().on("credentialList", () => ({ case: "credentials", value: { credentials: [] } }));

function show(over: Partial<AuthState> = {}, client = noTokens()) {
  const refresh = vi.fn(() => Promise.resolve());
  const auth: AuthState = {
    setup: true,
    signedIn: true,
    name: "Sam",
    providers: { email: true, github: false, apple: false },
    ...over,
  };
  const session = { auth, refresh };
  const page = (
    <AuthContext value={session}>
      <Accounts />
      <Said />
    </AuthContext>
  );
  renderScreen(page, { client });
  return refresh;
}

describe("the providers", () => {
  test.each(["github", "apple"])("%s is connected once the owner confirmed", async (name) => {
    const assign = vi.fn();
    vi.stubGlobal("location", { host: window.location.host, assign });
    vi.mocked(stepUp).mockRejectedValueOnce(new Error("No passkey was used"));
    show({ providers: everyone });
    await userEvent.click(screen.getByTestId(`connect-${name}`));
    expect(screen.getByTestId("said").textContent).toBe("No passkey was used");
    expect(assign).not.toHaveBeenCalled();
    await userEvent.click(screen.getByTestId(`connect-${name}`));
    expect(assign).toHaveBeenCalledWith(`/v1/auth/${name}/start`);
  });

  test("a connected one is named, with nothing to press", () => {
    show({ github: "samhub", apple: true, providers: everyone });
    expect(screen.getByText("samhub")).toBeTruthy();
    expect(screen.getByText("Connected")).toBeTruthy();
    expect(screen.queryByTestId("connect-github")).toBeNull();
    expect(screen.queryByTestId("connect-apple")).toBeNull();
  });
});

describe("repository access", () => {
  test("is asked about before it is removed, and can be taken back", async () => {
    localStorage.setItem("e2eUndoSeconds", "0.01");
    let tokens = [credential({ kind: "github_token", name: "github" })];
    const client = new FakeClient()
      .on("credentialList", () => ({ case: "credentials", value: { credentials: tokens } }))
      .on("credentialRevoke", () => {
        tokens = [];
        return undefined;
      });
    show({}, client);
    await userEvent.click(await screen.findByTestId("github-remove-access"));
    expect(client.sentOf("credentialRevoke")).toEqual([]);
    await userEvent.click(within(screen.getByTestId("confirm-github")).getByTestId("confirm-github-yes"));
    expect(screen.queryByTestId("github-access")).toBeNull();
    await waitFor(() =>
      expect(client.sentOf("credentialRevoke")).toMatchObject([
        { kind: "github_token", name: "github", delete: true },
      ]),
    );
  });
});

describe("passkeys", () => {
  test("a new one is named after this device, shows the codes once and reads the session again", async () => {
    vi.stubGlobal("navigator", { platform: "MacIntel" });
    vi.mocked(addPasskey).mockResolvedValue({ recoveryCodes: ["aaaa-bbbb", "cccc-dddd"] });
    const refresh = show();
    await userEvent.click(screen.getByTestId("add-passkey"));
    const sheet = await screen.findByTestId("codes-sheet");
    expect(addPasskey).toHaveBeenCalledWith(undefined, "MacIntel");
    expect(sheet.textContent).toContain("aaaa-bbbb");
    expect(sheet.textContent).toContain("cccc-dddd");
    expect(refresh).toHaveBeenCalledTimes(1);
    await userEvent.click(screen.getByTestId("codes-saved"));
    expect(screen.queryByTestId("codes-sheet")).toBeNull();
  });

  test("the next one brings no codes", async () => {
    const refresh = show({ passkeys: 1 });
    expect(screen.getByTestId("passkeys").textContent).toBe("Passkeys1");
    await userEvent.click(screen.getByTestId("add-passkey"));
    await waitFor(() => expect(refresh).toHaveBeenCalled());
    expect(screen.queryByTestId("codes-sheet")).toBeNull();
  });

  test("one that was not made says why, and nothing is read again", async () => {
    vi.mocked(addPasskey).mockRejectedValue(new Error("No passkey was made"));
    const refresh = show();
    await userEvent.click(screen.getByTestId("add-passkey"));
    await waitFor(() => expect(screen.getByTestId("said").textContent).toBe("No passkey was made"));
    expect(refresh).not.toHaveBeenCalled();
  });
});
