import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, test, vi } from "vitest";
import { useToast } from "../../lib/toast.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { ConnectScreen } from "./ConnectScreen.tsx";

function Toasts() {
  return <output data-testid="toast">{useToast()?.text}</output>;
}

function show(opts: { kinds?: string[]; githubSignIn?: boolean; client?: FakeClient } = {}) {
  vi.stubGlobal(
    "fetch",
    vi.fn(() =>
      Promise.resolve({ json: () => Promise.resolve({ providers: { github: opts.githubSignIn ?? false } }) }),
    ),
  );
  const client = (opts.client ?? new FakeClient()).on("credentialList", () => ({
    case: "credentials",
    value: { credentials: (opts.kinds ?? []).map((kind) => ({ kind, name: kind })) },
  }));
  const onContinue = vi.fn();
  renderScreen(
    <>
      <ConnectScreen onContinue={onContinue} />
      <Toasts />
    </>,
    { client },
  );
  return { client, onContinue };
}

test("says agents sign in on the workers, and Continue moves on", async () => {
  const { onContinue } = show();
  expect(screen.getByTestId("connect-how").textContent).toContain("sign each agent in on that computer");
  await userEvent.click(screen.getByTestId("continue"));
  expect(onContinue).toHaveBeenCalledTimes(1);
});

test("GitHub already connected shows Connected and no way to connect again", async () => {
  show({ kinds: ["env_var", "github_token"] });
  expect((await screen.findByTestId("connected")).textContent).toContain("Connected");
  expect(screen.queryByTestId("connect-github")).toBeNull();
});

test("where the server has GitHub sign-in, Connect is a link that also grants repository access", async () => {
  show({ githubSignIn: true });
  const link = await screen.findByTestId("connect-github");
  expect(link.tagName).toBe("A");
  expect(link.getAttribute("href")).toBe("/v1/auth/github/start?connect=1");
});

test("without GitHub sign-in a token is pasted: trimmed, saved as the GitHub credential, then the page reloads", async () => {
  const reload = vi.fn();
  vi.stubGlobal("location", { reload });
  const { client } = show();
  await userEvent.click(await screen.findByTestId("connect-github"));
  const save = screen.getByTestId<HTMLButtonElement>("sheet-primary");
  expect(save.disabled).toBe(true);
  await userEvent.type(screen.getByTestId("token"), "   ");
  expect(save.disabled).toBe(true);
  await userEvent.type(screen.getByTestId("token"), "ghp_abc ");
  await userEvent.click(save);
  await waitFor(() => expect(reload).toHaveBeenCalledTimes(1));
  expect(client.sentOf("credentialSet")).toEqual([
    {
      kind: "github_token",
      name: "",
      env: "",
      provider: "",
      value: "ghp_abc",
      expiresMs: 0n,
      machines: [],
      agents: [],
      leaseS: 0,
      askEachTime: false,
    },
  ]);
  expect(screen.getByTestId("toast").textContent).toBe("GitHub connected");
});

test("a refused token shows why in the sheet and nothing reloads", async () => {
  const reload = vi.fn();
  vi.stubGlobal("location", { reload });
  show({ client: new FakeClient().fail("credentialSet", "invalid", "GitHub does not know this token") });
  await userEvent.click(await screen.findByTestId("connect-github"));
  await userEvent.type(screen.getByTestId("token"), "nope");
  await userEvent.click(screen.getByTestId("sheet-primary"));
  expect(await screen.findByText("GitHub does not know this token")).toBeTruthy();
  expect(reload).not.toHaveBeenCalled();
  expect(screen.getByTestId<HTMLButtonElement>("sheet-primary").disabled).toBe(false);
});

test("Cancel and Escape close the token sheet without saving", async () => {
  const { client } = show();
  await userEvent.click(await screen.findByTestId("connect-github"));
  await userEvent.click(screen.getByRole("button", { name: "Cancel" }));
  expect(screen.queryByRole("dialog")).toBeNull();
  await userEvent.click(screen.getByTestId("connect-github"));
  await userEvent.keyboard("{Escape}");
  expect(screen.queryByRole("dialog")).toBeNull();
  expect(client.sentOf("credentialSet")).toEqual([]);
});
