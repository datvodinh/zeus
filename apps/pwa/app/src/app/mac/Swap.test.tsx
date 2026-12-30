import { act, fireEvent, render, screen } from "@testing-library/react";
import { type ReactElement, useEffect } from "react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { mapStore, put, useStore } from "../../lib/store.ts";
import { Swap } from "./Swap.tsx";

const left = vi.fn();

function Chat({ name }: { name: string }) {
  useEffect(() => () => left(name), [name]);
  return <p data-testid="chat">{name}</p>;
}

const Inbox = () => <p data-testid="inbox">Inbox</p>;

beforeEach(() => {
  vi.useFakeTimers();
  left.mockClear();
  Element.prototype.animate = vi.fn();
});
afterEach(() => {
  vi.useRealTimers();
  Reflect.deleteProperty(Element.prototype, "animate");
});

test("the page before stands while the next one comes, out of reach, and is gone once it has faded", () => {
  const { container, rerender } = render(
    <Swap>
      <Chat key="a" name="Site" />
    </Swap>,
  );
  const site = screen.getByTestId("chat");
  rerender(
    <Swap>
      <Chat key="b" name="Billing" />
    </Swap>,
  );
  expect(screen.getByTestId("chat").textContent).toBe("Billing");
  expect(container.contains(site)).toBe(true);
  expect(site.closest<HTMLElement>(".place")?.inert).toBe(true);
  expect(left).not.toHaveBeenCalled();
  fireEvent.animationEnd(site);
  expect(container.contains(site)).toBe(true);
  fireEvent.animationEnd(site.closest(".place") as Element);
  expect(container.textContent).toBe("Billing");
  expect(left).toHaveBeenCalledExactlyOnceWith("Site");
});

test("the same page with something new stays the one it is", () => {
  const { container, rerender } = render(
    <Swap>
      <Chat key="a" name="Site" />
    </Swap>,
  );
  const site = screen.getByTestId("chat");
  rerender(
    <Swap>
      <Chat key="a" name="Shop" />
    </Swap>,
  );
  expect(screen.getByTestId("chat")).toBe(site);
  expect(container.textContent).toBe("Shop");
});

test("of pages in a row the last one stands at once, the ones before fade on over it, and all are gone where no fade ends", () => {
  const { container, rerender } = render(
    <Swap>
      <Chat key="a" name="Site" />
    </Swap>,
  );
  rerender(
    <Swap>
      <Inbox />
    </Swap>,
  );
  rerender(
    <Swap>
      <Chat key="b" name="Billing" />
    </Swap>,
  );
  expect(container.textContent).toBe("BillingInboxSite");
  act(() => {
    vi.advanceTimersByTime(700);
  });
  expect(container.textContent).toBe("Billing");
});

const Long = ({ about }: { about: string }) => (
  <section className="page">
    <div className="scroll" data-testid="long">
      {about}
    </div>
  </section>
);

const shows = (page: ReactElement) => <Swap back>{page}</Swap>;

test("a page you come back to is as far down as you left it, and one about something else at its top", () => {
  const { rerender } = render(shows(<Long about="Site" />));
  screen.getByTestId("long").scrollTop = 120;
  rerender(shows(<Inbox />));
  rerender(shows(<Long about="Site" />));
  expect(screen.getByTestId("long").scrollTop).toBe(120);
  rerender(shows(<Inbox />));
  rerender(shows(<Long about="Billing" />));
  expect(screen.getByTestId("long").scrollTop).toBe(0);
});

test("when the columns change, the page before keeps the place and the width it had", () => {
  const { rerender } = render(<Swap stands={{ width: 700 }}>{<Inbox />}</Swap>);
  const was = screen.getByTestId("inbox").closest<HTMLElement>(".place");
  rerender(
    <Swap stands={{ width: 960 }} holds>
      <Chat name="Site" />
    </Swap>,
  );
  expect([was?.style.width, was?.classList.contains("parked")]).toEqual(["700px", true]);
  expect(screen.getByTestId("chat").closest<HTMLElement>(".place")?.style.width).toBe("");
});

test("a page you delete and leave in one step fades as it was, and does not say that it is gone", () => {
  const names = mapStore<string>();
  put(names, "a", "Nightly backup");
  const Schedule = () => <p>{useStore(names).get("a") ?? "This schedule is gone"}</p>;
  const { container, rerender } = render(<Swap>{<Schedule />}</Swap>);
  act(() => {
    put(names, "a", undefined);
    rerender(<Swap>{<Inbox />}</Swap>);
  });
  expect(container.textContent).toBe("InboxNightly backup");
  act(() => put(names, "a", "Weekly backup"));
  expect(container.textContent).toBe("InboxNightly backup");
});
