import { act, render, screen } from "@testing-library/react";
import { useEffect } from "react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";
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
  act(() => {
    vi.advanceTimersByTime(300);
  });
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

test("two pages in a row leave only the last one before", () => {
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
  expect(container.textContent).toBe("BillingInbox");
  act(() => {
    vi.advanceTimersByTime(300);
  });
  expect(container.textContent).toBe("Billing");
});
