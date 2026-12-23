// Renders a feed as the chat and a thread do, with what a toast says and the menus and sheets it opens.
import { lookOf } from "@app/ui";
import { render } from "@testing-library/react";
import type { ComponentProps } from "react";
import { ForwardHost } from "../feed/actions/ForwardSheet.tsx";
import { Feed } from "../feed/Feed.tsx";
import { useToast } from "../lib/toast.ts";
import { FakeClient } from "./fakeClient.ts";
import { wrapper } from "./render.tsx";

type Props = ComponentProps<typeof Feed>;

const quiet = {
  look: lookOf("p1", "crown.sky"),
  now: { mood: "ready", item: "", words: "", live: false },
  live: { inTurn: false, blocked: false },
} as const;

function Said() {
  return <output data-testid="said">{useToast()?.text}</output>;
}

export interface FeedOver extends Partial<Props> {
  client?: FakeClient;
  wide?: boolean;
}

export function showFeed(items: Props["items"], over: FeedOver = {}): FakeClient {
  const { client = new FakeClient(), wide, ...rest } = over;
  const { Wrap } = wrapper({ client, wide });
  render(
    <>
      <Feed {...quiet} items={items} stream="chat:p1" project="p1" {...rest} />
      <ForwardHost />
      <Said />
    </>,
    { wrapper: Wrap },
  );
  return client;
}

export const inThread = (over: FeedOver = {}): FeedOver => ({ stream: "thread:t1", ...over });
