import {
  type AuthState,
  addPasskey,
  emailFinish,
  emailStart,
  passkeySignIn,
  useRecoveryCode,
} from "@app/client";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import { SignInScreen } from "./SignInScreen.tsx";
import { WelcomeScreen } from "./WelcomeScreen.tsx";

vi.mock("@app/client", async (orig) => ({
  ...(await orig<typeof import("@app/client")>()),
  addPasskey: vi.fn(),
  emailStart: vi.fn(),
  emailFinish: vi.fn(),
  passkeySignIn: vi.fn(),
  useRecoveryCode: vi.fn(),
}));

beforeEach(() => {
  vi.mocked(addPasskey)
    .mockReset()
    .mockResolvedValue({ recoveryCodes: ["a", "b"] });
  vi.mocked(emailStart).mockReset().mockResolvedValue({ ok: true });
  vi.mocked(emailFinish).mockReset().mockResolvedValue({ ok: true, needPasskey: false });
  vi.mocked(passkeySignIn).mockReset().mockResolvedValue();
  vi.mocked(useRecoveryCode).mockReset().mockResolvedValue({});
  vi.stubGlobal("PublicKeyCredential", () => {});
});

afterEach(() => vi.unstubAllGlobals());

const authOf = (providers: Partial<AuthState["providers"]> = {}): AuthState => ({
  setup: true,
  signedIn: false,
  name: "",
  providers: { email: true, github: false, apple: false, ...providers },
});

function signIn(over: Partial<Parameters<typeof SignInScreen>[0]> = {}) {
  const onSignedIn = vi.fn();
  render(<SignInScreen auth={authOf()} onSignedIn={onSignedIn} {...over} />);
  return onSignedIn;
}

function welcome(auth = authOf()) {
  const onClaimed = vi.fn();
  const onSignedIn = vi.fn();
  render(<WelcomeScreen auth={auth} setup="tok-1" onClaimed={onClaimed} onSignedIn={onSignedIn} />);
  return { onClaimed, onSignedIn };
}

const press = (testId: string) => userEvent.click(screen.getByTestId(testId));
const ways = () =>
  [...document.querySelectorAll(".gate-hub, .gate-set:not([inert]) .btn")].map(
    (b) => b.getAttribute("aria-label") ?? b.textContent,
  );
const phase = () => document.querySelector<HTMLElement>(".gate")?.dataset.phase;

test("a passkey signs in without an email; only the providers the broker has are offered", async () => {
  const onSignedIn = signIn({ auth: authOf({ github: true }) });
  expect(ways()).toEqual(["Continue with GitHub", "Continue with a Passkey", "Use Email Instead"]);
  await press("passkey-signin");
  await waitFor(() => expect(onSignedIn).toHaveBeenCalledOnce());
});

test("the email sheet sends a code, then signs in with it; Return does the step that shows", async () => {
  vi.mocked(emailFinish).mockRejectedValueOnce(new Error("That code is wrong"));
  const onSignedIn = signIn();
  await press("use-email");
  await userEvent.type(screen.getByTestId("email"), "sam{Enter}");
  expect(emailStart).not.toHaveBeenCalled();
  await userEvent.type(screen.getByTestId("email"), "@example.com {Enter}");
  expect(emailStart).toHaveBeenCalledWith("sam@example.com", undefined);
  await userEvent.type(await screen.findByTestId("code"), "00 00-00{Enter}");
  expect((await screen.findByTestId("email-error")).textContent).toBe("That code is wrong");
  expect(emailFinish).toHaveBeenLastCalledWith("sam@example.com", "000000");
  expect(onSignedIn).not.toHaveBeenCalled();
  await press("email-finish");
  await waitFor(() => expect(onSignedIn).toHaveBeenCalledOnce());
});

test("Back from the code goes to the address, and the code is forgotten", async () => {
  signIn();
  await press("use-email");
  await userEvent.type(screen.getByTestId("email"), "sam@example.com{Enter}");
  await userEvent.type(await screen.findByTestId("code"), "123");
  await press("sheet-back");
  expect(screen.getByTestId<HTMLInputElement>("email").value).toBe("sam@example.com");
  await press("email-start");
  expect((await screen.findByTestId<HTMLInputElement>("code")).value).toBe("");
});

test("an error a provider sent back is shown at once", () => {
  signIn({ initialError: "GitHub said no" });
  expect(screen.getByTestId("error").textContent).toBe("GitHub said no");
});

test("the first owner claims the broker with its setup token, by passkey or by a provider", async () => {
  const { onClaimed } = welcome(authOf({ github: true, apple: true }));
  expect(screen.getByTestId("github").getAttribute("href")).toBe("/v1/auth/github/start?setup=tok-1");
  expect(screen.getByTestId("apple").getAttribute("href")).toBe("/v1/auth/apple/start?setup=tok-1");
  await press("claim-passkey");
  expect(addPasskey).toHaveBeenCalledWith("tok-1");
  await waitFor(() => expect(onClaimed).toHaveBeenCalledWith(["a", "b"]));
});

test("a refused claim shows the broker's words and claims nothing", async () => {
  vi.mocked(addPasskey).mockRejectedValue(new Error("the setup token is wrong"));
  const { onClaimed } = welcome();
  await press("claim-passkey");
  expect((await screen.findByTestId("error")).textContent).toBe("The setup token is wrong");
  expect(onClaimed).not.toHaveBeenCalled();
});

test("claiming by email carries the setup token", async () => {
  welcome();
  await press("use-email");
  await userEvent.type(screen.getByTestId("email"), "sam@example.com{Enter}");
  expect(emailStart).toHaveBeenCalledWith("sam@example.com", "tok-1");
});

test("a browser without passkeys leads with email, or is told where to go when the broker has none", () => {
  vi.stubGlobal("PublicKeyCredential", undefined);
  welcome();
  expect(ways()).toEqual(["Continue with Email"]);
  expect(screen.queryByTestId("error")).toBeNull();
  document.body.replaceChildren();
  signIn({ auth: authOf({ email: false }) });
  expect(ways()).toEqual(["Use a Recovery Code"]);
  expect(screen.getByTestId("error").textContent).toContain("QR code");
});

test("a broker with GitHub leads with it, and keeps the passkey and the recovery code beside it", () => {
  signIn({ auth: authOf({ email: false, github: true }) });
  expect(ways()).toEqual(["Continue with GitHub", "Continue with a Passkey", "Use a Recovery Code"]);
  expect(document.querySelectorAll(".btn.main")).toHaveLength(1);
  document.body.replaceChildren();
  vi.stubGlobal("PublicKeyCredential", undefined);
  signIn({ auth: authOf({ email: false, github: true }) });
  expect(ways()).toEqual(["Continue with GitHub", "Use a Recovery Code"]);
  expect(screen.queryByTestId("error")).toBeNull();
});

test("where a passkey is the only way in, a recovery code signs in too", async () => {
  const onSignedIn = signIn({ auth: authOf({ email: false }) });
  expect(ways()).toEqual(["Continue with a Passkey", "Use a Recovery Code"]);
  await press("use-recovery-code");
  await userEvent.type(screen.getByTestId("recovery-code"), "abcd-efgh");
  await press("recovery-go");
  await waitFor(() => expect(onSignedIn).toHaveBeenCalledOnce());
  expect(useRecoveryCode).toHaveBeenCalledWith("abcd-efgh");
});

const leaves = () => {
  // jsdom follows no link: the click is kept from it, as a browser would by leaving the page.
  const stop = vi.spyOn(window, "stop").mockImplementation(() => {});
  document.addEventListener("click", (e) => e.preventDefault(), { once: true });
  return stop;
};

describe("the sign-in window", () => {
  const byGitHub = authOf({ email: false, github: true });

  test("waits for GitHub with only Cancel, which stops it and says nothing went wrong", async () => {
    signIn({ auth: byGitHub, initialError: "GitHub said no" });
    expect(phase()).toBe("fails");
    const stop = leaves();
    await press("github");
    expect(phase()).toBe("waits");
    expect(ways()).toEqual(["Waiting for GitHub", "Cancel"]);
    await press("cancel-sign-in");
    expect(stop).toHaveBeenCalledOnce();
    expect(phase()).toBe("rests");
    expect(ways()[0]).toBe("Continue with GitHub");
  });

  test("a click that opens GitHub in another tab leaves this one as it is", () => {
    signIn({ auth: byGitHub });
    leaves();
    fireEvent.click(screen.getByTestId("github"), { metaKey: true });
    expect(phase()).toBe("rests");
  });

  test("Back from GitHub to a page the browser kept waits no more", async () => {
    signIn({ auth: byGitHub });
    leaves();
    await press("github");
    fireEvent(window, Object.assign(new Event("pageshow"), { persisted: true }));
    expect(phase()).toBe("rests");
  });

  test("an account that is not linked is said, and the button offers another one", () => {
    signIn({ auth: byGitHub, initialError: "the GitHub account sam isn't linked to the workspace owner" });
    expect(screen.getByTestId("error").textContent).toBe(
      "The GitHub account sam isn't linked to the workspace owner",
    );
    expect(ways()[0]).toBe("Use Another GitHub Account");
  });

  test("a passkey that was not used is said, and can be tried again", async () => {
    vi.mocked(passkeySignIn).mockRejectedValueOnce(new Error("No passkey was used"));
    const onSignedIn = signIn({ auth: byGitHub });
    await press("passkey-signin");
    await waitFor(() => expect(phase()).toBe("fails"));
    await press("passkey-signin");
    await waitFor(() => expect(onSignedIn).toHaveBeenCalledOnce());
  });
});
