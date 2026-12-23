import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, test, vi } from "vitest";
import { useToast } from "../../lib/toast.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { ModelCapsule } from "./ModelChoice.tsx";
import { ModelList } from "./ModelList.tsx";
import { ModelPopup } from "./ModelPopup.tsx";

type Listed = {
  id: string;
  name: string;
  isDefault?: boolean;
  hidden?: boolean;
  provider?: string;
  description?: string;
};

const claude: Listed[] = [
  { id: "opus", name: "Opus", isDefault: true, description: "Most capable" },
  { id: "sonnet", name: "Sonnet" },
  { id: "old", name: "Old", hidden: true },
];

const lists = (by: Record<string, Listed[]>) =>
  new FakeClient().on("modelsList", (q: { harness: string }) => ({
    case: "models",
    value: { models: by[q.harness] ?? [] },
  }));

const answers = (client: FakeClient) =>
  client.on("modelsList", () => ({ case: "models", value: { models: [{ id: "gpt", name: "GPT" }] } }));

const options = () => screen.getAllByTestId("model-option").map((o) => o.textContent);
const option = (id: string) =>
  screen.getAllByTestId("model-option").find((o) => o.dataset.model === id) as HTMLElement;

function Said() {
  return <output data-testid="said">{useToast()?.text}</output>;
}

describe("the list of models", () => {
  test("starts with Default and what it stands for, and leaves hidden ones out", async () => {
    const onPick = vi.fn();
    renderScreen(<ModelList harness="claude-code" selected="sonnet" onPick={onPick} />, {
      client: lists({ "claude-code": claude }),
    });
    await screen.findByTestId("model-list");
    expect(options()).toEqual(["DefaultOpus", "OpusMost capable", "Sonnet"]);
    expect(option("sonnet").getAttribute("aria-checked")).toBe("true");
    await userEvent.click(option("opus"));
    await userEvent.click(option("default"));
    expect(onPick.mock.calls).toEqual([["opus"], [""]]);
  });

  test("OpenCode's models carry their provider", async () => {
    const opencode = [
      { id: "a/x", name: "X", provider: "Anthropic" },
      { id: "y", name: "Y" },
    ];
    renderScreen(<ModelList harness="opencode" selected="" onPick={vi.fn()} />, {
      client: lists({ opencode }),
    });
    await screen.findByTestId("model-list");
    expect(options()).toEqual(["Default", "Anthropic · X", "Y"]);
  });

  test("with no machine online it says so, and Retry asks the agent itself", async () => {
    const client = new FakeClient().fail("modelsList", "offline", "offline");
    renderScreen(<ModelList harness="codex" selected="" onPick={vi.fn()} />, { client });
    expect((await screen.findByTestId("models-error")).textContent).toContain(
      "No machine is online to ask Codex",
    );
    answers(client);
    await userEvent.click(screen.getByTestId("models-retry"));
    expect(await screen.findByTestId("model-list")).toBeTruthy();
    expect(client.sentOf("modelsList").at(-1)).toMatchObject({ harness: "codex", refresh: true });
  });

  test("another failure is said in the broker's words", async () => {
    const client = new FakeClient().fail("modelsList", "internal", "The CLI crashed");
    renderScreen(<ModelList harness="codex" selected="" onPick={vi.fn()} />, { client });
    expect((await screen.findByTestId("models-error")).textContent).toContain("The CLI crashed");
  });
});

const values = (id: string) => [...screen.getByTestId<HTMLSelectElement>(id).options].map((o) => o.value);

describe("the popup of models", () => {
  test("without Default only what was picked is offered, unless nothing was", async () => {
    const client = lists({ "claude-code": claude });
    renderScreen(
      <>
        <ModelPopup harness="claude-code" value="opus" onChange={vi.fn()} withDefault={false} testId="a" />
        <ModelPopup harness="claude-code" value="" onChange={vi.fn()} withDefault={false} testId="b" />
      </>,
      { client },
    );
    await screen.findByTestId("b");
    expect(values("a")).toEqual(["opus", "sonnet"]);
    expect(values("b")).toEqual(["", "opus", "sonnet"]);
  });

  test("a model that is no longer listed, or hidden, stays when it is the one in use", async () => {
    const client = lists({ "claude-code": claude });
    renderScreen(
      <>
        <ModelPopup harness="claude-code" value="gone-1" onChange={vi.fn()} testId="a" />
        <ModelPopup harness="claude-code" value="old" onChange={vi.fn()} testId="b" />
      </>,
      { client },
    );
    await screen.findByTestId("b");
    expect(values("a")).toEqual(["", "opus", "sonnet", "gone-1"]);
    expect(values("b")).toEqual(["", "opus", "sonnet", "old"]);
  });

  test("with no machine online it says so and offers Retry", async () => {
    const client = new FakeClient().fail("modelsList", "offline", "offline");
    renderScreen(<ModelPopup harness="codex" value="" onChange={vi.fn()} />, { client });
    expect((await screen.findByTestId("models-error")).textContent).toContain(
      "No machine online to list models",
    );
    answers(client);
    await userEvent.click(screen.getByTestId("models-retry"));
    expect(await screen.findByLabelText("Model")).toBeTruthy();
  });
});

function capsuleOf(
  over: { harness?: string; model?: string; onPick?: () => Promise<unknown>; wide?: boolean } = {},
) {
  const onPick = vi.fn<(h: string, m: string) => Promise<unknown>>(over.onPick ?? (() => Promise.resolve()));
  const client = lists({ "claude-code": claude, codex: [{ id: "gpt", name: "GPT", isDefault: true }] });
  renderScreen(
    <>
      <ModelCapsule
        harness={over.harness ?? "claude-code"}
        model={over.model ?? ""}
        agents={["claude-code", "codex"]}
        onPick={onPick}
      />
      <Said />
    </>,
    { client, wide: over.wide },
  );
  return onPick;
}
const capsule = () => screen.getByTestId("model-capsule");

describe("the model in the message box", () => {
  test.each([
    ["claude-code", "sonnet", "Sonnet"],
    ["claude-code", "", "Opus"],
    ["claude-code", "unlisted", "unlisted"],
    ["", "", "Automatic"],
  ])("with %s and model %j it reads %s", async (harness, model, want) => {
    capsuleOf({ harness, model });
    await waitFor(() => expect(capsule().textContent).toBe(want));
  });

  test("another agent's models are listed with nothing checked, and nothing is sent before a pick", async () => {
    const onPick = capsuleOf({ model: "sonnet", wide: true });
    await userEvent.click(capsule());
    await userEvent.selectOptions(screen.getByTestId("model-agent"), "codex");
    await waitFor(() => expect(option("gpt")).toBeTruthy());
    expect(screen.queryByRole("radio", { checked: true })).toBeNull();
    expect(onPick).not.toHaveBeenCalled();
    await userEvent.click(option("default"));
    expect(onPick).toHaveBeenCalledWith("codex", "");
  });

  test("a pick the broker refuses is said", async () => {
    capsuleOf({ onPick: () => Promise.reject(new Error("That model is not allowed")) });
    await userEvent.click(capsule());
    await userEvent.click(await screen.findByRole("radio", { name: /Sonnet/ }));
    await waitFor(() => expect(screen.getByTestId("said").textContent).toBe("That model is not allowed"));
  });
});
