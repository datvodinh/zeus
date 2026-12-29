import { isValidElement, type ReactNode } from "react";
import { scrollBack } from "../../hooks/page/useStickToBottom.ts";

/** How near its end a chat follows what is said (`useStickToBottom`). */
const NEAR = 80;

const tops = new Map<unknown, { page: ReactNode; top: number }>();

const boxOf = (place: HTMLElement) => place.querySelector<HTMLElement>(".scroll, .plist");

/** The same page about the same thing: of one kind, with the same properties. */
function sameOne(a: ReactNode, b: ReactNode): boolean {
  if (!isValidElement<Record<string, unknown>>(a) || !isValidElement<Record<string, unknown>>(b))
    return false;
  const keys = Object.keys({ ...a.props, ...b.props });
  return a.type === b.type && a.key === b.key && keys.every((k) => Object.is(a.props[k], b.props[k]));
}

/** Remembers how far a page that leaves was scrolled, the last one of each kind. A chat at its end is there anyway. */
export function keepTop(page: ReactNode, place: HTMLElement) {
  if (!isValidElement(page)) return;
  const box = boxOf(place);
  const ends =
    !!box?.closest("[data-kind=feed]") && box.scrollHeight - box.clientHeight - box.scrollTop < NEAR;
  if (box && !ends) tops.set(page.type, { page, top: box.scrollTop });
  else tops.delete(page.type);
}

/** Puts a page you come back to where it was. A list is the same one whatever is open of it. */
export function goBack(page: ReactNode, place: HTMLElement) {
  const was = isValidElement(page) ? tops.get(page.type) : undefined;
  const box = boxOf(place);
  if (box && was?.top && (box.matches(".plist") || sameOne(was.page, page))) scrollBack(box, was.top);
}
