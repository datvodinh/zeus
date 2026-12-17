import type { Client } from "@app/client";
import { type RefObject, useEffect, useRef } from "react";
import { useClient } from "../../hooks/useClient.ts";

/** A call a page's bridge sends (/lib/bridge.js): list, put or remove one of its rows. */
export interface BridgeCall {
  bridge: 1;
  id: number;
  op: string;
  key?: string;
  value?: string;
}

const isCall = (d: unknown): d is BridgeCall => {
  if (typeof d !== "object" || d === null) return false;
  const r = d as Record<string, unknown>;
  return r.bridge === 1 && typeof r.id === "number";
};

const rowOut = (r: { key: string; valueJson: string; by: string; updatedMs: bigint | number } | undefined) =>
  r ? { key: r.key, value: r.valueJson, by: r.by, updated: Number(r.updatedMs) } : null;

/** Answers one call of a page with the app's own session, for that page's rows alone; a preview only reads. */
export async function answerBridge(c: Client, project: string, name: string, d: BridgeCall, writes: boolean) {
  if (d.op === "list") {
    const l = await c.call("artifactRows", { project, name }, "artifactRows");
    return l.rows.map(rowOut);
  }
  if (!writes) throw new Error("A preview only reads: open the page to change it.");
  if (d.op === "put") {
    const r = await c.call(
      "artifactRowPut",
      { project, name, key: d.key ?? "", valueJson: d.value ?? "null" },
      "artifactRow",
    );
    return rowOut(r.row);
  }
  if (d.op === "remove") {
    await c.call("artifactRowDelete", { project, name, key: d.key ?? "" }, "artifactRow");
    return null;
  }
  throw new Error(`The bridge has no ${d.op}.`);
}

/** Answers the page in a frame, and tells it when its rows change (rowsMs), so a page shows what anyone wrote. */
export function useBridge(
  frame: RefObject<HTMLIFrameElement | null>,
  project: string,
  name: string,
  rowsMs: number,
  writes: boolean,
) {
  const c = useClient();
  const first = useRef(true);
  useEffect(() => {
    const on = (e: MessageEvent) => {
      const win = frame.current?.contentWindow;
      if (!win || e.source !== win || !isCall(e.data)) return;
      const d = e.data;
      answerBridge(c, project, name, d, writes).then(
        (result) => win.postMessage({ bridge: 1, id: d.id, result }, "*"),
        (err: Error) => win.postMessage({ bridge: 1, id: d.id, error: err.message }, "*"),
      );
    };
    window.addEventListener("message", on);
    return () => window.removeEventListener("message", on);
  }, [c, frame, project, name, writes]);
  useEffect(() => {
    if (first.current) {
      first.current = false;
      return;
    }
    if (rowsMs) frame.current?.contentWindow?.postMessage({ bridge: 1, changed: 1 }, "*");
  }, [frame, rowsMs]);
}
