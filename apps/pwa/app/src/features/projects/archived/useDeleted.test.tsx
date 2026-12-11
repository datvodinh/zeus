import { act, renderHook } from "@testing-library/react";
import { expect, test, vi } from "vitest";
import * as toasts from "../../../lib/toast.ts";
import { FakeClient } from "../../../test/fakeClient.ts";
import { project, wrapper } from "../../../test/render.tsx";
import { threadView } from "../../../test/vm.ts";
import { showsRemoved, useDeletedProjects } from "./useDeleted.ts";

const known = (t: string) => t === "t_other";

test("a page belongs to a deleted project when it is its chat or Overview, or a thread the core let go of", () => {
  expect(showsRemoved("/p/p1", "p1", known)).toBe(true);
  expect(showsRemoved("/p/p1/threads", "p1", known)).toBe(true);
  expect(showsRemoved("/p/p10", "p1", known)).toBe(false);
  expect(showsRemoved("/t/t_gone", "p1", known)).toBe(true);
  expect(showsRemoved("/t/t_other", "p1", known)).toBe(false);
  expect(showsRemoved("/inbox", "p1", known)).toBe(false);
});

test("a deleted project says so with its name, and its open page closes to Projects", () => {
  const toast = vi.spyOn(toasts, "toast");
  const fake = new FakeClient();
  fake.threads.set("t_other", threadView({ thread: { id: "t_other" } as never }));
  const { Wrap } = wrapper({
    client: fake,
    projects: [],
    archived: [project({ id: "p1", name: "Storefront" })],
  });
  window.history.pushState(null, "", "/p/p1");
  renderHook(() => useDeletedProjects(), { wrapper: Wrap });
  act(() => fake.emitRemoved("p1"));
  expect(toast).toHaveBeenCalledWith("Storefront was deleted");
  expect(window.location.pathname).toBe("/");
});
