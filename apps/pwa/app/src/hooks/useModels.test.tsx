import { act, renderHook, waitFor } from "@testing-library/react";
import { expect, test } from "vitest";
import { FakeClient } from "../test/fakeClient.ts";
import { wrapper } from "../test/render.tsx";
import { modelName, useModelNames, useModels } from "./useModels.ts";

const models = (list: { id: string; name: string }[], extra: object = {}) => ({
  case: "models" as const,
  value: { models: list, ...extra },
});

test("modelName is Default for none and the id itself until a list names it", () => {
  expect(modelName("")).toBe("Default");
  expect(modelName("never-listed-model")).toBe("never-listed-model");
});

test("loads the harness's list without a probe, shows it, and learns the names", async () => {
  const client = new FakeClient().on("modelsList", () => models([{ id: "um-opus", name: "Opus" }]));
  const { Wrap } = wrapper({ client });
  const { result } = renderHook(() => useModels("claude-code"), { wrapper: Wrap });
  expect(result.current.loading).toBe(true);
  await waitFor(() => expect(result.current.models).toHaveLength(1));
  expect(result.current.loading).toBe(false);
  expect(client.sentOf("modelsList")).toEqual([{ harness: "claude-code", refresh: false }]);
  expect(modelName("um-opus")).toBe("Opus");
});

test.each([[undefined], ["script"], ["computer-use"]])(
  "a harness that lists no models (%s) asks nothing and is not loading",
  (harness) => {
    const { client, Wrap } = wrapper();
    const { result } = renderHook(() => useModels(harness), { wrapper: Wrap });
    expect(result.current.loading).toBe(false);
    expect(result.current.models).toEqual([]);
    expect(client.sentOf("modelsList")).toEqual([]);
  },
);

test("retry asks the CLI again with a probe", async () => {
  const client = new FakeClient().on("modelsList", () => models([{ id: "a", name: "A" }]));
  const { Wrap } = wrapper({ client });
  const { result } = renderHook(() => useModels("codex"), { wrapper: Wrap });
  await waitFor(() => expect(result.current.models).toHaveLength(1));
  act(() => result.current.retry());
  await waitFor(() => expect(client.sentOf("modelsList")).toHaveLength(2));
  expect(client.sentOf("modelsList")[1]).toEqual({ harness: "codex", refresh: true });
});

test("the list's own error and its refreshing flag are passed on", async () => {
  const client = new FakeClient().on("modelsList", () =>
    models([{ id: "a", name: "A" }], { error: "The CLI is too old", refreshing: true }),
  );
  const { Wrap } = wrapper({ client });
  const { result } = renderHook(() => useModels("codex"), { wrapper: Wrap });
  await waitFor(() => expect(result.current.error).toBe("The CLI is too old"));
  expect(result.current.refreshing).toBe(true);
  expect(result.current.models).toHaveLength(1);
});

test("a refused request shows its message and stops the skeleton", async () => {
  const client = new FakeClient().fail("modelsList", "unavailable", "The broker didn't answer");
  const { Wrap } = wrapper({ client });
  const { result } = renderHook(() => useModels("codex"), { wrapper: Wrap });
  await waitFor(() => expect(result.current.error).toBe("The broker didn't answer"));
  expect(result.current.loading).toBe(false);
});

test("reloads when the broker says this harness's models changed, and not for another harness", async () => {
  const client = new FakeClient().on("modelsList", () => models([]));
  const { Wrap } = wrapper({ client });
  renderHook(() => useModels("codex"), { wrapper: Wrap });
  await waitFor(() => expect(client.sentOf("modelsList")).toHaveLength(1));
  act(() => client.emitModels("opencode"));
  act(() => client.emitModels("codex"));
  await waitFor(() => expect(client.sentOf("modelsList")).toHaveLength(2));
});

test("with no computer online it asks again when the fleet changes, and only then", async () => {
  let online = false;
  const client = new FakeClient().on("modelsList", () =>
    online ? models([{ id: "a", name: "A" }]) : models([], { error: "offline" }),
  );
  const { Wrap } = wrapper({ client });
  const { result } = renderHook(() => useModels("codex"), { wrapper: Wrap });
  await waitFor(() => expect(result.current.error).toBe("offline"));
  expect(client.watched.has("fleet")).toBe(true);
  act(() => client.emit("inbox"));
  expect(client.sentOf("modelsList")).toHaveLength(1);
  online = true;
  act(() => client.emit("fleet"));
  await waitFor(() => expect(result.current.models).toHaveLength(1));
  expect(result.current.error).toBe("");
  act(() => client.emit("fleet"));
  expect(client.sentOf("modelsList")).toHaveLength(2);
});

test("switching harness drops the old list and loads the new one", async () => {
  const client = new FakeClient().on("modelsList", ({ harness }: { harness: string }) =>
    models([{ id: `${harness}-m`, name: harness }]),
  );
  const { Wrap } = wrapper({ client });
  const { result, rerender } = renderHook(({ h }) => useModels(h), {
    wrapper: Wrap,
    initialProps: { h: "codex" },
  });
  await waitFor(() => expect(result.current.models[0]?.id).toBe("codex-m"));
  rerender({ h: "opencode" });
  expect(result.current.models).toEqual([]);
  await waitFor(() => expect(result.current.models[0]?.id).toBe("opencode-m"));
});

test("useModelNames asks once per listed harness, skipping duplicates and unlisted ones, and tolerates refusals", async () => {
  const client = new FakeClient().on("modelsList", ({ harness }: { harness: string }) => {
    if (harness === "codex") throw new Error("offline");
    return models([{ id: "umn-sonnet", name: "Sonnet" }]);
  });
  const { Wrap } = wrapper({ client });
  renderHook(() => useModelNames(["claude-code", "script", "codex", "claude-code"]), { wrapper: Wrap });
  await waitFor(() => expect(modelName("umn-sonnet")).toBe("Sonnet"));
  expect(client.sentOf("modelsList")).toEqual([
    { harness: "claude-code", refresh: false },
    { harness: "codex", refresh: false },
  ]);
});
