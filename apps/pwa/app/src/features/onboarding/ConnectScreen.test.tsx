import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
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

test("says agents sign in on the workers, and Continue moves on", async () => {
  const { onContinue } = show({ app: true });
  expect(screen.getByTestId("connect-how").textContent).toContain("sign each agent in on that computer");
  await userEvent.click(screen.getByTestId("continue"));
  expect(onContinue).toHaveBeenCalledTimes(1);
});

test("with the broker's GitHub App, the row says it is connected and how many repositories it reaches", async () => {
  show({ app: true, repositories: ["acme/web", "acme/api"] });
  const row = await screen.findByTestId("github-row");
  expect(row.textContent).toContain("GitHub App");
  expect(screen.getByTestId("connected").textContent).toContain("Connected · 2 repositories");
  expect(screen.queryByTestId("github-app-command")).toBeNull();
});

test("one repository is said in the singular", async () => {
  show({ app: true, repositories: ["acme/web"] });
  expect((await screen.findByTestId("connected")).textContent).toContain("Connected · 1 repository");
});

test("without an App, the row says so and gives the command whoever runs the broker runs", async () => {
  show({ app: false });
  expect((await screen.findByTestId("github-row")).textContent).toContain("This broker has no GitHub App.");
  expect(screen.getByTestId("github-app-command").textContent).toContain("mise run configure --github-app");
  expect(screen.queryByTestId("connected")).toBeNull();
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
