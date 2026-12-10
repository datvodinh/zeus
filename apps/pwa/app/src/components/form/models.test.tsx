import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, test, vi } from "vitest";
import { useToast } from "../../lib/toast.ts";
import { FakeClient } from "../../test/fakeClient.ts";
import { renderScreen } from "../../test/render.tsx";
import { ModelCapsule } from "./ModelCapsule.tsx";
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

function lists(by: Record<string, Listed[]>): FakeClient {
  return new FakeClient().on("modelsList", (q: { harness: string }) => ({
    case: "models",
    value: { models: by[q.harness] ?? [] },
  }));
}
const options = () =>
  screen
    .getAllByTestId("model-option")
    .map((o) => [o.dataset.model, o.querySelector("b")?.textContent, o.querySelector("small")?.textContent]);

const option = (id: string) =>
  screen.getAllByTestId("model-option").find((o) => o.dataset.model === id) as HTMLElement;

const pressed = () => screen.getAllByTestId("model-option").map((o) => o.getAttribute("aria-pressed"));

function Toasts() {
  return <output data-testid="toast">{useToast()?.text}</output>;
}

describe("ModelList", () => {
  test("says it is getting the models until the list arrives", async () => {
    renderScreen(<ModelList harness="claude-code" selected="" onPick={vi.fn()} />, {
      client: lists({ "claude-code": claude }),
    });
    expect(screen.getByTestId("models-loading").textContent).toBe("Getting models from Claude Code");
    expect(await screen.findByTestId("model-list")).toBeTruthy();
  });

  test("Default comes first and names the CLI's own pick; hidden models are left out", async () => {
    renderScreen(<ModelList harness="claude-code" selected="" onPick={vi.fn()} />, {
      client: lists({ "claude-code": claude }),
    });
    await screen.findByTestId("model-list");
    expect(options()).toEqual([
      ["default", "Default", "Opus. Claude Code chooses."],
      ["opus", "Opus", "Most capable"],
      ["sonnet", "Sonnet", undefined],
    ]);
  });

  test("a CLI that lists its own default entry does not get a second Default row", async () => {
    const client = lists({
      codex: [
        { id: "default", name: "Auto" },
        { id: "gpt", name: "GPT" },
      ],
    });
    renderScreen(<ModelList harness="codex" selected="" onPick={vi.fn()} />, { client });
    await screen.findByTestId("model-list");
    expect(options()).toEqual([
      ["default", "Default", "Codex chooses."],
      ["gpt", "GPT", undefined],
    ]);
  });

  test("OpenCode's models carry their provider", async () => {
    const client = lists({
      opencode: [
        { id: "a/x", name: "X", provider: "Anthropic" },
        { id: "y", name: "Y" },
      ],
    });
    renderScreen(<ModelList harness="opencode" selected="" onPick={vi.fn()} />, { client });
    await screen.findByTestId("model-list");
    expect(options().map((o) => o[1])).toEqual(["Default", "Anthropic · X", "Y"]);
  });

  test("the choice is pressed and no other row is", async () => {
    const client = lists({ "claude-code": claude });
    renderScreen(<ModelList harness="claude-code" selected="sonnet" onPick={vi.fn()} />, { client });
    await screen.findByTestId("model-list");
    expect(pressed()).toEqual(["false", "false", "true"]);
  });

  test("no selection at all presses nothing, not even Default", async () => {
    renderScreen(<ModelList harness="claude-code" selected={undefined} onPick={vi.fn()} />, {
      client: lists({ "claude-code": claude }),
    });
    await screen.findByTestId("model-list");
    expect(
      screen.getAllByTestId("model-option").every((o) => o.getAttribute("aria-pressed") === "false"),
    ).toBe(true);
  });

  test("picking reports the model id, and Default reports none", async () => {
    const onPick = vi.fn();
    renderScreen(<ModelList harness="claude-code" selected="" onPick={onPick} />, {
      client: lists({ "claude-code": claude }),
    });
    await screen.findByTestId("model-list");
    await userEvent.click(option("sonnet"));
    await userEvent.click(option("default"));
    expect(onPick.mock.calls).toEqual([["sonnet"], [""]]);
  });

  test("with no computer online it says so, and Retry asks again with a fresh probe", async () => {
    const client = new FakeClient().fail("modelsList", "offline", "offline");
    renderScreen(<ModelList harness="codex" selected="" onPick={vi.fn()} />, { client });
    expect((await screen.findByTestId("models-error")).textContent).toContain(
      "No computer is online to ask Codex",
    );
    client.on("modelsList", () => ({ case: "models", value: { models: [{ id: "gpt", name: "GPT" }] } }));
    await userEvent.click(screen.getByTestId("models-retry"));
    expect(await screen.findByTestId("model-list")).toBeTruthy();
    expect(client.sentOf("modelsList").at(-1)).toMatchObject({ harness: "codex", refresh: true });
  });

  test("another failure is said in the broker's words", async () => {
    const client = new FakeClient().fail("modelsList", "internal", "The CLI crashed");
    renderScreen(<ModelList harness="codex" selected="" onPick={vi.fn()} />, { client });
    expect((await screen.findByTestId("models-error")).textContent).toContain("The CLI crashed");
  });

  test("an agent with no list of its own shows only Default", () => {
    renderScreen(<ModelList harness="computer-use" selected="" onPick={vi.fn()} />);
    expect(options()).toEqual([["default", "Default", "Computer Use chooses."]]);
  });
});

const values = () =>
  [...screen.getByLabelText<HTMLSelectElement>("Model").options].map((o) => [o.value, o.textContent]);

describe("ModelPopup", () => {
  test("loads, then offers Default and the listed models, hidden ones left out", async () => {
    renderScreen(<ModelPopup harness="claude-code" value="" onChange={vi.fn()} />, {
      client: lists({ "claude-code": claude }),
    });
    expect(screen.getByTestId("models-loading").textContent).toBe("Loading models…");
    await screen.findByLabelText("Model");
    expect(values()).toEqual([
      ["", "Default"],
      ["opus", "Opus"],
      ["sonnet", "Sonnet"],
    ]);
  });

  test("a hidden model stays listed while it is the value", async () => {
    renderScreen(<ModelPopup harness="claude-code" value="old" onChange={vi.fn()} />, {
      client: lists({ "claude-code": claude }),
    });
    const select = await screen.findByLabelText<HTMLSelectElement>("Model");
    expect(values().map((v) => v[0])).toEqual(["", "opus", "sonnet", "old"]);
    expect(select.value).toBe("old");
  });

  test("a value the CLI no longer lists is kept as an option under its id", async () => {
    renderScreen(<ModelPopup harness="claude-code" value="gone-1" onChange={vi.fn()} />, {
      client: lists({ "claude-code": claude }),
    });
    const select = await screen.findByLabelText<HTMLSelectElement>("Model");
    expect(values().at(-1)).toEqual(["gone-1", "gone-1"]);
    expect(select.value).toBe("gone-1");
  });

  test("a CLI with its own default entry gets no second Default, and no value shows that entry", async () => {
    const client = lists({
      codex: [
        { id: "default", name: "Auto" },
        { id: "gpt", name: "GPT" },
      ],
    });
    renderScreen(<ModelPopup harness="codex" value="" onChange={vi.fn()} />, { client });
    const select = await screen.findByLabelText<HTMLSelectElement>("Model");
    expect(values()).toEqual([
      ["default", "Auto"],
      ["gpt", "GPT"],
    ]);
    expect(select.value).toBe("default");
  });

  test("without Default, a thread with a model is offered only listed ones; one with none still gets Default", async () => {
    const client = lists({ "claude-code": claude });
    renderScreen(
      <ModelPopup harness="claude-code" value="opus" onChange={vi.fn()} withDefault={false} testId="a" />,
      { client },
    );
    await screen.findByTestId("a");
    expect([...screen.getByTestId<HTMLSelectElement>("a").options].map((o) => o.value)).toEqual([
      "opus",
      "sonnet",
    ]);
    renderScreen(
      <ModelPopup harness="claude-code" value="" onChange={vi.fn()} withDefault={false} testId="b" />,
      { client },
    );
    await screen.findByTestId("b");
    expect([...screen.getByTestId<HTMLSelectElement>("b").options].map((o) => o.value)).toEqual([
      "",
      "opus",
      "sonnet",
    ]);
  });

  test("choosing reports the model id under the label given", async () => {
    const onChange = vi.fn();
    renderScreen(
      <ModelPopup harness="claude-code" value="" onChange={onChange} label="Coordinator model" />,
      {
        client: lists({ "claude-code": claude }),
      },
    );
    await userEvent.selectOptions(await screen.findByLabelText("Coordinator model"), "sonnet");
    expect(onChange).toHaveBeenCalledWith("sonnet");
  });

  test("with no computer online it says so and offers Retry", async () => {
    const client = new FakeClient().fail("modelsList", "offline", "offline");
    renderScreen(<ModelPopup harness="codex" value="" onChange={vi.fn()} />, { client });
    expect((await screen.findByTestId("models-error")).textContent).toContain(
      "No computer online to list models",
    );
    client.on("modelsList", () => ({ case: "models", value: { models: [{ id: "gpt", name: "GPT" }] } }));
    await userEvent.click(screen.getByTestId("models-retry"));
    expect(await screen.findByLabelText("Model")).toBeTruthy();
  });
});

function showCapsule(
  over: { harness?: string; model?: string; onPick?: (h: string, m: string) => Promise<unknown> } = {},
) {
  const onPick = vi.fn(over.onPick ?? (() => Promise.resolve()));
  const client = lists({ "claude-code": claude, codex: [{ id: "gpt", name: "GPT", isDefault: true }] });
  renderScreen(
    <>
      <ModelCapsule
        harness={over.harness ?? "claude-code"}
        model={over.model ?? ""}
        agents={["claude-code", "codex"]}
        onPick={onPick}
      />
      <button type="button">outside</button>
      <Toasts />
    </>,
    { client },
  );
  return { onPick, client };
}
const capsule = () => screen.getByTestId("model-capsule");

describe("ModelCapsule", () => {
  test("names the agent until its list arrives, then the CLI's default model", async () => {
    showCapsule();
    expect(capsule().textContent).toBe("Claude Code");
    await waitFor(() => expect(capsule().textContent).toBe("Opus"));
    expect(capsule().getAttribute("aria-label")).toBe("Model: Opus");
  });

  test("a chosen model is named by the list, or by its id when the list does not have it", async () => {
    showCapsule({ model: "sonnet" });
    expect(capsule().textContent).toBe("sonnet");
    await waitFor(() => expect(capsule().textContent).toBe("Sonnet"));
  });

  test("an agent the app has no name for reads Model", () => {
    showCapsule({ harness: "mystery" });
    expect(capsule().textContent).toBe("Model");
  });

  test("with no agent chosen it reads Automatic, asks for no list, and opens on the first agent", async () => {
    const { client } = showCapsule({ harness: "" });
    expect(capsule().textContent).toBe("Automatic");
    expect(client.sentOf("modelsList")).toEqual([]);
    await userEvent.click(capsule());
    expect(screen.getByTestId<HTMLSelectElement>("model-agent").value).toBe("claude-code");
  });

  test("opens on the agent in use with its choice checked; picking saves agent and model together and closes", async () => {
    const { onPick } = showCapsule({ model: "sonnet" });
    await userEvent.click(capsule());
    expect(capsule().getAttribute("aria-expanded")).toBe("true");
    expect(screen.getByTestId<HTMLSelectElement>("model-agent").value).toBe("claude-code");
    await screen.findByTestId("model-list");
    expect(screen.getByRole("button", { name: /Sonnet/, pressed: true })).toBeTruthy();
    await userEvent.click(option("opus"));
    expect(onPick).toHaveBeenCalledWith("claude-code", "opus");
    expect(screen.queryByTestId("model-popover")).toBeNull();
  });

  test("another agent's models are listed with nothing checked, and nothing is saved until one is picked", async () => {
    const { onPick } = showCapsule({ model: "sonnet" });
    await userEvent.click(capsule());
    await userEvent.selectOptions(screen.getByTestId("model-agent"), "codex");
    await waitFor(() => expect(option("gpt")).toBeTruthy());
    expect(screen.queryByRole("button", { pressed: true })).toBeNull();
    expect(onPick).not.toHaveBeenCalled();
    await userEvent.click(option("default"));
    expect(onPick).toHaveBeenCalledWith("codex", "");
  });

  test("Escape and a press outside close it without saving; reopening starts from the agent in use", async () => {
    const { onPick } = showCapsule();
    await userEvent.click(capsule());
    await userEvent.selectOptions(screen.getByTestId("model-agent"), "codex");
    await userEvent.keyboard("{Escape}");
    expect(screen.queryByTestId("model-popover")).toBeNull();
    await userEvent.click(capsule());
    expect(screen.getByTestId<HTMLSelectElement>("model-agent").value).toBe("claude-code");
    await userEvent.click(screen.getByRole("button", { name: "outside" }));
    expect(screen.queryByTestId("model-popover")).toBeNull();
    expect(onPick).not.toHaveBeenCalled();
  });

  test("a press inside the popover keeps it open", async () => {
    showCapsule();
    await userEvent.click(capsule());
    await userEvent.click(screen.getByText("Agent"));
    expect(screen.getByTestId("model-popover")).toBeTruthy();
  });

  test("a pick the broker refuses is said in a toast", async () => {
    showCapsule({ onPick: () => Promise.reject(new Error("That model is not allowed")) });
    await userEvent.click(capsule());
    await userEvent.click(await screen.findByRole("button", { name: /Sonnet/ }));
    await waitFor(() => expect(screen.getByTestId("toast").textContent).toBe("That model is not allowed"));
  });
});
