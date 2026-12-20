import { screen } from "@testing-library/react";
import { expect, test, vi } from "vitest";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { ConnectScreen } from "./ConnectScreen.tsx";

function show(reach: { app: boolean; repositories?: string[] }) {
  const client = new FakeClient().on("repositoryList", () => ({
    case: "repositories",
    value: { app: reach.app, repositories: (reach.repositories ?? []).map((name) => ({ name })) },
  }));
  const onContinue = vi.fn();
  renderScreen(<ConnectScreen onContinue={onContinue} />, { client });
  return { client, onContinue };
}

test("one repository is said in the singular", async () => {
  show({ app: true, repositories: ["acme/web"] });
  expect((await screen.findByTestId("connected")).textContent).toContain("Connected · 1 repository");
});

test.each([true, false])(
  "with app %s nothing to connect: no link, no token sheet, nothing stored",
  async (app) => {
    const { client } = show({ app });
    await screen.findByTestId("github-row");
    expect(screen.queryByTestId("connect-github")).toBeNull();
    expect(screen.queryByTestId("token")).toBeNull();
    expect(client.sentOf("credentialSet")).toEqual([]);
    expect(client.sentOf("credentialList")).toEqual([]);
  },
);

test("an App that reaches no repository is not called connected, and the owner is sent to install it", async () => {
  vi.stubGlobal("fetch", () =>
    Promise.resolve(
      new Response(
        JSON.stringify({
          configured: true,
          install_url: "https://github.com/apps/x/installations/new",
          installations: 0,
        }),
      ),
    ),
  );
  show({ app: true });
  expect((await screen.findByTestId("github-row")).textContent).toContain("reaches no repository");
  expect(screen.queryByTestId("connected")).toBeNull();
  expect((await screen.findByTestId("install-github-app")).getAttribute("href")).toContain(
    "/installations/new",
  );
  vi.unstubAllGlobals();
});

test("a broker with no App gives its owner Create GitHub App", async () => {
  vi.stubGlobal("fetch", () =>
    Promise.resolve(new Response(JSON.stringify({ configured: false, install_url: "", installations: 0 }))),
  );
  show({ app: false });
  expect(await screen.findByTestId("create-github-app")).toBeTruthy();
  vi.unstubAllGlobals();
});
