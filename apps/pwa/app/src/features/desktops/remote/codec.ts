import { type RemoteCodec, remoteCodecs } from "@app/client";
import type { RemoteDesktop } from "@app/protocol";

const key = (machine: string) => `remote-codec:${machine}`;

/** The codec picked for a machine on this device; HEVC, the better one, until one is. */
export function pickedCodec(machine: string): RemoteCodec {
  try {
    return localStorage.getItem(key(machine)) === "h264" ? "h264" : "hevc";
  } catch {
    return "hevc";
  }
}

export function keepCodec(machine: string, codec: RemoteCodec): void {
  try {
    localStorage.setItem(key(machine), codec);
  } catch {
    // No storage in this browser: the pick lasts as long as the page.
  }
}

/** The codecs to pick from: what both the machine encodes and this browser decodes. */
export const codecsOf = (r: RemoteDesktop | undefined): RemoteCodec[] =>
  remoteCodecs().filter((c) => r?.codecs.includes(c));
