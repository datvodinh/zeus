import { mapStore, put, useStore } from "../../lib/store.ts";

const front = mapStore<string>();

export const setFront = (project: string, question: string | undefined) => put(front, project, question);

export const useFront = (project: string): string | undefined => useStore(front).get(project);
