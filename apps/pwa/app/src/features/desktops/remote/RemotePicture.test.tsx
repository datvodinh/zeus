import type { RemoteControls } from "@app/client";
import { fireEvent, render, screen } from "@testing-library/react";
import { expect, test, vi } from "vitest";
import { over, RemotePicture } from "./RemotePicture.tsx";

/** A 1000 by 500 box around a 100 by 100 picture: bars of 250 on each side. */
function lay(video: HTMLVideoElement) {
  Object.defineProperty(video, "videoWidth", { value: 100, configurable: true });
  Object.defineProperty(video, "videoHeight", { value: 100, configurable: true });
  video.getBoundingClientRect = () => ({ left: 0, top: 0, width: 1000, height: 500 }) as DOMRect;
}

test("a pointer is placed on the picture, not on the bars beside it", () => {
  const video = document.createElement("video");
  lay(video);
  expect(over(video, 250, 0)).toEqual({ x: 0, y: 0, inside: true });
  expect(over(video, 500, 250)).toEqual({ x: 0.5, y: 0.5, inside: true });
  expect(over(video, 100, 250).inside).toBe(false);
});

const at = (buttons: number, clientX = 500) => ({ buttons, clientX, clientY: 250 });

function driven() {
  const did: string[] = [];
  const say = (what: string) => (button: string) => did.push(`${what} ${button}`);
  const controls = {
    move: () => {},
    press: say("press"),
    lift: say("lift"),
    release: () => did.push("release"),
  } as unknown as RemoteControls;
  render(<RemotePicture stream={null} muted controls={controls} onMuted={vi.fn()} />);
  lay(screen.getByTestId<HTMLVideoElement>("remote-video"));
  const box = screen.getByTestId("remote-picture");
  box.setPointerCapture = vi.fn();
  return { did, box };
}

test("each mouse button goes down and up on its own, whichever was pressed first", () => {
  const { did, box } = driven();
  fireEvent.pointerDown(box, at(1));
  fireEvent.pointerMove(box, at(3));
  fireEvent.pointerMove(box, at(2));
  fireEvent.pointerUp(box, at(0));
  expect(did).toEqual(["press left", "press right", "lift left", "lift right"]);
});

test("a press on the bars is not sent, and losing the keyboard lets go", () => {
  const { did, box } = driven();
  fireEvent.pointerDown(box, at(1, 100));
  fireEvent.pointerUp(box, at(0));
  expect(did).toEqual([]);
  fireEvent.pointerDown(box, at(1));
  fireEvent.blur(box);
  fireEvent.pointerUp(box, at(0));
  expect(did).toEqual(["press left", "release"]);
});
