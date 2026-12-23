import * as fc from "fast-check";
import { expect, test } from "vitest";
import { HEAD_LOW } from "./places.gen.ts";
import { seatIn } from "./seat.ts";

const room = fc.integer({ min: 16, max: 320 });
const zoom = fc.constantFrom(1, 1.1, 1.25);
const density = fc.constantFrom(1, 2, 3);
const flag = fc.boolean();

test("the head stands in the middle of its box on whole pixels, with its foot inside", () => {
  fc.assert(
    fc.property(room, zoom, density, flag, (r, z, d, large) => {
      const s = seatIn(r, z, d, large, false);
      const [left, top, width] = [s.left, s.top, s.width].map((v) => (Number.parseFloat(v) / 100) * r);
      expect((s.pixels - Math.round(r * d * z)) % 2).toBe(0);
      expect(2 * (left as number) + (width as number)).toBeCloseTo(r);
      const foot = (top as number) + HEAD_LOW * (width as number);
      expect(foot).toBeLessThan(r);
      expect(foot).toBeGreaterThan(r * 0.9);
    }),
  );
});
