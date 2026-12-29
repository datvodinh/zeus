import type { Client } from "@app/client";
import type { ModelInfo, Models } from "@app/protocol";
import { useCallback, useEffect, useState } from "react";
import { listedHarnesses } from "../lib/names.ts";
import { useClient } from "./useClient.ts";

// Model names come from the lists each harness's CLI gave (models.list); nothing here names a model.
const modelNames = new Map<string, string>();

/** The last list of each harness, so a page opened again has it at once. */
const lists = new WeakMap<Client, Map<string, Models>>();

const lastOf = (c: Client, harness = "") => lists.get(c)?.get(harness);

function named(c: Client, harness: string, m: Models): Models {
  const models = m.models.map((x) => ({ ...x, name: x.name.replace(" (recommended)", "") }));
  for (const x of models) modelNames.set(x.id, x.name);
  const now = { ...m, models };
  lists.set(c, (lists.get(c) ?? new Map<string, Models>()).set(harness, now));
  return now;
}

export const knownModel = (m: string): string | undefined => modelNames.get(m);

/** The name a CLI gave the model, once its list was loaded; else the id itself ("Default" for none). */
export function modelName(m: string): string {
  if (!m) return "Default";
  return knownModel(m) ?? m;
}

export type ModelList = {
  models: ModelInfo[];
  /** Nothing to show yet: draw the skeleton. */
  loading: boolean;
  /** A probe is running; the list shown updates in place. */
  refreshing: boolean;
  error: string;
  retry: () => void;
};

/** Loads the model names of these harnesses' lists, so rows can show them (modelName). */
export function useModelNames(harnesses: string[]): void {
  const c = useClient();
  const [, bump] = useState(0);
  const key = [...new Set(harnesses.filter((h) => listedHarnesses.has(h)))].toSorted().join(",");
  useEffect(() => {
    let live = true;
    const loaded = (harness: string) => (m: Models) => {
      named(c, harness, m);
      if (live) bump((n) => n + 1);
    };
    for (const harness of key.split(",").filter(Boolean))
      c.call("modelsList", { harness, refresh: false }, "models")
        .then(loaded(harness))
        .catch(() => {});
    return () => {
      live = false;
    };
  }, [c, key]);
}

/** A harness's model list as its CLI listed it, updated in place when the broker says it changed. */
export function useModels(harness: string | undefined): ModelList {
  const c = useClient();
  const [list, setList] = useState(() => lastOf(c, harness));
  const [error, setError] = useState("");
  const load = useCallback(
    (refresh: boolean) => {
      if (!harness || !listedHarnesses.has(harness)) return;
      c.call("modelsList", { harness, refresh }, "models")
        .then((m) => {
          setList(named(c, harness, m));
          setError(m.error);
        })
        .catch((e: Error) => setError(e.message));
    },
    [c, harness],
  );
  useEffect(() => c.watch(["fleet"]), [c]);
  useEffect(() => {
    setList(lastOf(c, harness));
    setError("");
    load(false);
    return c.onModels((h) => h === harness && load(false));
  }, [c, harness, load]);
  // With no computer online there was nothing to ask: ask again when the fleet changes (one comes online).
  const offline = error === "offline";
  useEffect(() => {
    if (!offline) return;
    return c.onChange((s) => s === "fleet" && load(false));
  }, [c, offline, load]);
  const models = list?.models ?? [];
  return {
    models,
    loading: !!harness && listedHarnesses.has(harness) && !models.length && !error,
    refreshing: !!list?.refreshing,
    error,
    retry: useCallback(() => load(true), [load]),
  };
}
