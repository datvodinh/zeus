import { type AuthState, emailFinish, emailStart, passkeySignIn, useRecoveryCode } from "@app/client";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, test, vi } from "vitest";
import { PasskeyStep } from "./PasskeyStep.tsx";
import { SignInScreen } from "./SignInScreen.tsx";

vi.mock("@app/client", async (orig) => ({
  ...(await orig<typeof import("@app/client")>()),
  emailStart: vi.fn(),
  emailFinish: vi.fn(),
  passkeySignIn: vi.fn(),
  useRecoveryCode: vi.fn(),
}));

beforeEach(() => {
  vi.mocked(emailStart).mockReset().mockResolvedValue({ ok: true });
  vi.mocked(emailFinish).mockReset().mockResolvedValue({ ok: true, needPasskey: false });
  vi.mocked(passkeySignIn).mockReset().mockResolvedValue();
  vi.mocked(useRecoveryCode).mockReset().mockResolvedValue({});
});

const authOf = (providers: Partial<AuthState["providers"]> = {}): AuthState => ({
  setup: true,
  signedIn: false,
  name: "",
  providers: { email: true, github: false, apple: false, ...providers },
});

function signIn(over: Partial<Parameters<typeof SignInScreen>[0]> = {}) {
  const onSignedIn = vi.fn();
  render(<SignInScreen auth={authOf()} initialError="" onSignedIn={onSignedIn} {...over} />);
  return { onSignedIn };
}
const start = () => screen.getByTestId<HTMLButtonElement>("email-start");
const finish = () => screen.getByTestId<HTMLButtonElement>("email-finish");

describe("SignInScreen", () => {
  test("a broker with an owner offers Sign In with Passkey, which signs in with no email", async () => {
    vi.stubGlobal("PublicKeyCredential", () => {});
    const { onSignedIn } = signIn({ auth: { ...authOf(), setup: false } });
    await userEvent.click(screen.getByTestId("passkey-signin"));
    expect(passkeySignIn).toHaveBeenCalledTimes(1);
    expect(onSignedIn).toHaveBeenCalledTimes(1);
    vi.unstubAllGlobals();
  });

  test("a broker with no mail has no email field: the passkey and the providers only", () => {
    vi.stubGlobal("PublicKeyCredential", () => {});
    signIn({
      auth: {
        ...authOf({ github: true }),
        setup: false,
        providers: { email: false, github: true, apple: false },
      },
    });
    expect(screen.getByTestId("passkey-signin")).toBeTruthy();
    expect(screen.getByTestId("github")).toBeTruthy();
    expect(screen.queryByTestId("email")).toBeNull();
    expect(screen.queryByTestId("email-start")).toBeNull();
    vi.unstubAllGlobals();
  });

  test("a broker with no owner has no passkey sign-in: there is no passkey to use yet", () => {
    vi.stubGlobal("PublicKeyCredential", () => {});
    signIn();
    expect(screen.queryByTestId("passkey-signin")).toBeNull();
    vi.unstubAllGlobals();
  });

  test("offers only the providers the server has, with the setup token in their links", () => {
    signIn({ auth: authOf({ github: true, apple: true }), setup: "tok" });
    expect(screen.getByTestId("apple").getAttribute("href")).toBe("/v1/auth/apple/start?setup=tok");
    expect(screen.getByTestId("github").getAttribute("href")).toBe("/v1/auth/github/start?setup=tok");
  });

  test("a server with email only shows no provider buttons", () => {
    signIn();
    expect(screen.queryByTestId("apple")).toBeNull();
    expect(screen.queryByTestId("github")).toBeNull();
  });

  test("Continue with Email waits for something that looks like an address", async () => {
    signIn();
    expect(start().disabled).toBe(true);
    await userEvent.type(screen.getByTestId("email"), "sam");
    expect(start().disabled).toBe(true);
    await userEvent.type(screen.getByTestId("email"), "@example.com");
    expect(start().disabled).toBe(false);
  });

  test("the email step sends the trimmed address with the setup token, then asks for the code", async () => {
    signIn({ setup: "tok" });
    await userEvent.type(screen.getByTestId("email"), "  sam@example.com ");
    await userEvent.click(start());
    expect(emailStart).toHaveBeenCalledWith("sam@example.com", "tok");
    expect(await screen.findByTestId("code")).toBeTruthy();
    expect(screen.queryByTestId("email")).toBeNull();
    expect(screen.getByText("sam@example.com")).toBeTruthy();
  });

  test("the code takes digits only, six of them, and then signs in", async () => {
    const { onSignedIn } = signIn();
    await userEvent.type(screen.getByTestId("email"), "sam@example.com");
    await userEvent.click(start());
    const code = await screen.findByTestId<HTMLInputElement>("code");
    await userEvent.type(code, "12a3-4");
    expect(code.value).toBe("1234");
    expect(finish().disabled).toBe(true);
    await userEvent.type(code, "567");
    expect(code.value).toBe("123456");
    await userEvent.click(finish());
    expect(emailFinish).toHaveBeenCalledWith("sam@example.com", "123456");
    await waitFor(() => expect(onSignedIn).toHaveBeenCalledTimes(1));
  });

  test("Enter submits the step that is showing", async () => {
    const { onSignedIn } = signIn();
    await userEvent.type(screen.getByTestId("email"), "sam{Enter}");
    expect(emailStart).not.toHaveBeenCalled();
    await userEvent.type(screen.getByTestId("email"), "@example.com{Enter}");
    await userEvent.type(await screen.findByTestId("code"), "123456{Enter}");
    await waitFor(() => expect(onSignedIn).toHaveBeenCalled());
  });

  test("a refused address shows the server's words and stays on the email step", async () => {
    vi.mocked(emailStart).mockRejectedValue(new Error("This address is not the owner's"));
    signIn();
    await userEvent.type(screen.getByTestId("email"), "eve@example.com");
    await userEvent.click(start());
    expect((await screen.findByTestId("error")).textContent).toBe("This address is not the owner's");
    expect(screen.getByTestId("email")).toBeTruthy();
    expect(start().disabled).toBe(false);
  });

  test("a wrong code shows the error, does not sign in, and a retry clears it", async () => {
    vi.mocked(emailFinish).mockRejectedValueOnce(new Error("That code is wrong"));
    const { onSignedIn } = signIn();
    await userEvent.type(screen.getByTestId("email"), "sam@example.com");
    await userEvent.click(start());
    await userEvent.type(await screen.findByTestId("code"), "000000");
    await userEvent.click(finish());
    expect((await screen.findByTestId("error")).textContent).toBe("That code is wrong");
    expect(onSignedIn).not.toHaveBeenCalled();
    await userEvent.click(finish());
    await waitFor(() => expect(onSignedIn).toHaveBeenCalled());
    expect(screen.queryByTestId("error")).toBeNull();
  });

  test("Back from the code step returns to the address with the code forgotten", async () => {
    signIn({ auth: authOf({ github: true }) });
    await userEvent.type(screen.getByTestId("email"), "sam@example.com");
    await userEvent.click(start());
    await userEvent.type(await screen.findByTestId("code"), "123");
    expect(screen.queryByTestId("github")).toBeNull();
    await userEvent.click(screen.getByRole("button", { name: "Back" }));
    expect(screen.getByTestId<HTMLInputElement>("email").value).toBe("sam@example.com");
    await userEvent.click(start());
    expect((await screen.findByTestId<HTMLInputElement>("code")).value).toBe("");
  });

  test("an error carried in from a provider redirect is shown at once; Back is there only when given", async () => {
    const onBack = vi.fn();
    signIn({ initialError: "GitHub said no", onBack });
    expect(screen.getByTestId("error").textContent).toBe("GitHub said no");
    await userEvent.click(screen.getByRole("button", { name: "Back" }));
    expect(onBack).toHaveBeenCalled();
  });

  test("without onBack the first step has no Back button", () => {
    signIn();
    expect(screen.queryByRole("button", { name: "Back" })).toBeNull();
  });
});

describe("PasskeyStep", () => {
  test("Continue uses the passkey and reports done", async () => {
    const onDone = vi.fn();
    render(<PasskeyStep onDone={onDone} />);
    await userEvent.click(screen.getByTestId("passkey-go"));
    await waitFor(() => expect(onDone).toHaveBeenCalledTimes(1));
    expect(passkeySignIn).toHaveBeenCalledTimes(1);
    expect(useRecoveryCode).not.toHaveBeenCalled();
  });

  test("a passkey that was not used shows why and does not finish", async () => {
    vi.mocked(passkeySignIn).mockRejectedValue(new Error("No passkey was used"));
    const onDone = vi.fn();
    render(<PasskeyStep onDone={onDone} />);
    await userEvent.click(screen.getByTestId("passkey-go"));
    expect(await screen.findByText("No passkey was used")).toBeTruthy();
    expect(onDone).not.toHaveBeenCalled();
  });

  test("a recovery code is sent trimmed instead of the passkey; the choice can be taken back", async () => {
    const onDone = vi.fn();
    render(<PasskeyStep onDone={onDone} />);
    expect(screen.queryByLabelText("Recovery code")).toBeNull();
    await userEvent.click(screen.getByRole("button", { name: "Use Recovery Code" }));
    await userEvent.type(screen.getByLabelText("Recovery code"), " abcd-efgh ");
    await userEvent.click(screen.getByTestId("passkey-go"));
    await waitFor(() => expect(onDone).toHaveBeenCalled());
    expect(useRecoveryCode).toHaveBeenCalledWith("abcd-efgh");
    expect(passkeySignIn).not.toHaveBeenCalled();
    await userEvent.click(screen.getByRole("button", { name: "Use Passkey" }));
    expect(screen.queryByLabelText("Recovery code")).toBeNull();
  });

  test("a refused recovery code shows the server's words", async () => {
    vi.mocked(useRecoveryCode).mockRejectedValue(new Error("That code was used already"));
    render(<PasskeyStep onDone={vi.fn()} />);
    await userEvent.click(screen.getByRole("button", { name: "Use Recovery Code" }));
    await userEvent.click(screen.getByTestId("passkey-go"));
    expect(await screen.findByText("That code was used already")).toBeTruthy();
  });
});
