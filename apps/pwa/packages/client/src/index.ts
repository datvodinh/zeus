// One TypeScript API over client-core: the wasm build in the browser (Tauri reuses the same web build).
export * from "./auth.ts";
export { phrase } from "./backup.ts";
export * from "./client.ts";
export { Core, loadCore } from "./core.ts";
export { type GithubAppStatus, githubApp } from "./githubApp.ts";
export * from "./kinds.ts";
export { type RemoteButton, RemoteControls, type RemoteEvent } from "./remote/controls.ts";
export { type RemoteCodec, type RemoteState, type RemoteView, remoteCodecs } from "./remote/view.ts";
export { needsPasskey, stepped } from "./stepped.ts";
export * from "./types.ts";
