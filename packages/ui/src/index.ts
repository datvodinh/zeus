// Presentational components from design/components.json. Never imports @app/client.
export * from "./components.tsx";
export type { ComponentName } from "./contract.gen.ts";
export { type IconName, iconPaths } from "./icons.ts";
export {
  projectColorKeys,
  projectColors,
  projectIconKeys,
  projectIcons,
  projectLook,
} from "./project-icons.gen.ts";
