import { cleanup, screen } from "@testing-library/react";
import * as fc from "fast-check";
import { afterEach, expect, test, vi } from "vitest";
import { resetPages } from "../../components/artifacts/load.ts";
import { renderScreen } from "../../test/render.tsx";
import { artifactVm } from "../../test/vm.ts";
import { PageView } from "./Body.tsx";

afterEach(() => {
  vi.unstubAllGlobals();
});

// Bug: a page's Copy button was refused in the web app: the browser hands the clipboard to a frame of another
// origin only when the frame asks for it, and the frame asked for nothing (trip planner, real run 2026-12-18).
test("a page's frame may write the clipboard and is given nothing else", async () => {
  // Property: whatever the page and its version, the frame asks for clipboard writes alone, in the same sandbox.
  await fc.assert(
    fc.asyncProperty(
      fc.stringMatching(/^[a-z][a-z0-9-]{0,20}$/),
      fc.string({ minLength: 1, maxLength: 40 }),
      fc.integer({ min: 1, max: 500 }),
      async (name, title, version) => {
        resetPages();
        const url = `https://content.example/c/${name}-${version}/`;
        vi.stubGlobal(
          "fetch",
          vi.fn(() => Promise.resolve(Response.json({ url, expires_ms: Date.now() + 3_600_000 }))),
        );
        try {
          renderScreen(
            <PageView
              a={artifactVm({ name, title, version, kind: "html", entry: "index.html" })}
              rowsMs={0}
            />,
          );
          const frame = await screen.findByTestId("artifact-frame");
          expect(frame.getAttribute("src")).toBe(url);
          expect(frame.getAttribute("allow")).toBe("clipboard-write");
          expect(frame.getAttribute("sandbox")).toBe("allow-scripts allow-forms");
        } finally {
          cleanup();
        }
      },
    ),
    { numRuns: 25 },
  );
});
