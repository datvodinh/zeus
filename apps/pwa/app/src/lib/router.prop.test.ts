import * as fc from "fast-check";
import { afterEach, expect, test } from "vitest";
import { navigate, tabPaths } from "./router.ts";

afterEach(() => {
  Reflect.deleteProperty(document, "startViewTransition");
});

const part = fc.constantFrom("p", "t", "abc", "x1", "inbox", "machines", "schedules", "threads", "files");
const address = fc.array(part, { minLength: 1, maxLength: 3 }).map((parts) => `/${parts.join("/")}`);

// Bug: a page's own Back button played the opening move, because a thread's address (/t/<id>) is not under its
// chat's (/p/<project>) and the move was read from the two addresses. Fix: Back says it is going back.
test("a page's own Back reads as going back, whatever the two addresses are", () => {
  fc.assert(
    fc.property(address, address, (from, to) => {
      fc.pre(from !== to && !(tabPaths.has(from) && tabPaths.has(to)));
      history.replaceState(null, "", from);
      const moves: string[] = [];
      Object.defineProperty(document, "startViewTransition", {
        value: (update: () => void) => {
          moves.push(document.documentElement.dataset.nav ?? "");
          update();
          return { skipTransition: () => undefined };
        },
        configurable: true,
      });
      navigate(to, false, true);
      expect(moves).toEqual(["pop"]);
      expect(location.pathname).toBe(to);
    }),
  );
});
