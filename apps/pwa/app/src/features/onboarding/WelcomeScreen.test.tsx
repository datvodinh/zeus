import { type AuthState, addPasskey } from "@app/client";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import { WelcomeScreen } from "./WelcomeScreen.tsx";

vi.mock("@app/client", async (orig) => ({
  ...(await orig<typeof import("@app/client")>()),
  addPasskey: vi.fn(),
}));

const authOf = (providers: Partial<AuthState["providers"]> = {}): AuthState => ({
  setup: true,
  signedIn: false,
  name: "",
  providers: { email: true, github: false, apple: false, ...providers },
});

function welcome(auth = authOf()) {
  const onEmail = vi.fn();
  const onClaimed = vi.fn();
  render(<WelcomeScreen auth={auth} setup="tok-1" onEmail={onEmail} onClaimed={onClaimed} />);
  return { onEmail, onClaimed };
}

beforeEach(() => {
  vi.mocked(addPasskey)
    .mockReset()
    .mockResolvedValue({ recoveryCodes: ["a", "b"] });
  vi.stubGlobal("PublicKeyCredential", () => {});
});
afterEach(() => vi.unstubAllGlobals());

describe("WelcomeScreen", () => {
  test("Create a Passkey comes first and claims with the setup token, handing back the recovery codes", async () => {
    const { onClaimed } = welcome(authOf({ github: true, apple: true }));
    expect(screen.getAllByRole("button")[0]?.textContent).toBe("Create a Passkey");
    expect(screen.getByTestId("github").getAttribute("href")).toBe("/v1/auth/github/start?setup=tok-1");
    expect(screen.getByTestId("apple").getAttribute("href")).toBe("/v1/auth/apple/start?setup=tok-1");
    await userEvent.click(screen.getByRole("button", { name: "Create a Passkey" }));
    expect(addPasskey).toHaveBeenCalledWith("tok-1");
    expect(onClaimed).toHaveBeenCalledWith(["a", "b"]);
  });

  test("a refused claim shows the broker's words and claims nothing", async () => {
    vi.mocked(addPasskey).mockRejectedValue(new Error("the setup token is wrong"));
    const { onClaimed } = welcome();
    await userEvent.click(screen.getByRole("button", { name: "Create a Passkey" }));
    expect((await screen.findByTestId("error")).textContent).toBe("the setup token is wrong");
    expect(onClaimed).not.toHaveBeenCalled();
  });

  test("a broker with no mail offers no email, and a browser without passkeys is told where to go", () => {
    vi.stubGlobal("PublicKeyCredential", undefined);
    welcome({ ...authOf(), providers: { email: false, github: false, apple: false } });
    expect(screen.queryByRole("button", { name: "Continue with Email" })).toBeNull();
    expect(screen.getByTestId("welcome").textContent).toContain("QR code");
  });

  test("a browser that cannot make a passkey leads with email and says why", () => {
    vi.stubGlobal("PublicKeyCredential", undefined);
    welcome();
    expect(screen.queryByRole("button", { name: "Create a Passkey" })).toBeNull();
    expect(screen.getByRole("button", { name: "Continue with Email" }).className).toContain("pri");
    expect(screen.getByTestId("welcome").textContent).toContain("cannot make a passkey");
  });
});
