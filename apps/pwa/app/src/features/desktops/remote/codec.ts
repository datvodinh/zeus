import { type RemoteCodec, remoteCodecs } from "@app/client";
import type { RemoteDesktop } from "@app/protocol";

const key = (machine: string) => `remote-codec:${machine}`;

/** The codec picked for a machine on this device; H.264 until one is, since a machine may offer HEVC it cannot encode. */
export function pickedCodec(machine: string): RemoteCodec {
  try {
    return localStorage.getItem(key(machine)) === "hevc" ? "hevc" : "h264";
  } catch {
    return "h264";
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
