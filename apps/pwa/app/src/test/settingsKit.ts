// The settings the Settings and Agents screens load, and a client that keeps them as settingsSet changes them.
import { type Settings, SettingsSchema } from "@app/protocol";
import { create, type MessageInitShape } from "@bufbuild/protobuf";
import { FakeClient } from "./fakeClient.ts";

type Init = MessageInitShape<typeof SettingsSchema>;

export function settings(over: Init = {}): Settings {
  return create(SettingsSchema, {
    coordinatorHosts: [{ harness: "claude-code", model: "" }],
    maxParallelPerSubscription: 2,
    dailySpendCapUsd: 10,
    timeZone: "Europe/Paris",
    approveProdWith: "hold_passkey",
    approvalsOnPhone: true,
    quietHours: "",
    envDefaults: { dev: "auto" },
    ...over,
  });
}

/** A client whose broker keeps the settings: settingsGet answers the last settingsSet. */
export function settingsClient(over: Init = {}): FakeClient {
  let now = settings(over);
  return new FakeClient()
    .on("settingsGet", () => ({ case: "settings", value: now }))
    .on("settingsSet", (next: Settings) => {
      now = next;
      return undefined;
    })
    .on("modelsList", () => ({
      case: "models",
      value: {
        models: [
          { id: "opus", name: "Opus", isDefault: true },
          { id: "sonnet", name: "Sonnet" },
        ],
      },
    }));
}
