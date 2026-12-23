import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import { GithubAppAction } from "./GithubAppAction.tsx";

const json = (status: number, body: unknown) =>
  new Response(typeof body === "string" ? body : JSON.stringify(body), { status });

const routes = (r: Record<string, () => Response>) =>
  vi.stubGlobal("fetch", (path: string) => Promise.resolve((r[path] ?? (() => json(404, "no")))()));

const assign = vi.fn();
beforeEach(() => vi.stubGlobal("location", { assign }));
afterEach(() => {
  vi.unstubAllGlobals();
  assign.mockReset();
});

describe("GithubAppAction", () => {
  test("with no App the owner presses Create and the browser goes to the one-use link", async () => {
    routes({
      "/v1/github/app": () => json(200, { configured: false, install_url: "", installations: 0 }),
      "/v1/github/app/begin": () => json(200, { url: "/v1/github/app/new?state=s" }),
    });
    render(<GithubAppAction app={false} />);
    await userEvent.click(await screen.findByTestId("create-github-app"));
    await waitFor(() => expect(assign).toHaveBeenCalledWith("/v1/github/app/new?state=s"));
  });

  test("a refusal stays on the page, in the broker's words, and the button works again", async () => {
    routes({
      "/v1/github/app": () => json(200, { configured: false, install_url: "", installations: 0 }),
      "/v1/github/app/begin": () => json(409, "another link is waiting"),
    });
    render(<GithubAppAction app={false} />);
    await userEvent.click(await screen.findByTestId("create-github-app"));
    expect((await screen.findByTestId("github-app-error")).textContent).toBe("another link is waiting");
    expect(assign).not.toHaveBeenCalled();
    expect(screen.getByRole("button", { name: "Create the GitHub App" }).hasAttribute("disabled")).toBe(
      false,
    );
  });

  test("with an App and nothing installed the owner gets GitHub's install page", async () => {
    routes({
      "/v1/github/app": () =>
        json(200, {
          configured: true,
          install_url: "https://github.com/apps/x/installations/new",
          installations: 0,
        }),
    });
    render(<GithubAppAction app />);
    const link = await screen.findByTestId("install-github-app");
    expect(link.getAttribute("href")).toBe("https://github.com/apps/x/installations/new");
    expect(screen.queryByTestId("create-github-app")).toBeNull();
  });

  test("anyone but the owner gets the words, and no button", async () => {
    routes({ "/v1/github/app": () => json(403, "only the broker's owner") });
    render(<GithubAppAction app={false} others={<p data-testid="words">The owner adds it.</p>} />);
    expect((await screen.findByTestId("words")).textContent).toBe("The owner adds it.");
    expect(screen.queryByTestId("create-github-app")).toBeNull();
  });
});
