// Builders for the wire messages the settings, schedules, machines and onboarding screens load.
import {
  type CredentialInfo,
  CredentialInfoSchema,
  type Machine,
  MachineSchema,
  type Schedule,
  type ScheduleRun,
  ScheduleRunSchema,
  ScheduleSchema,
} from "@app/protocol";
import { create, type MessageInitShape } from "@bufbuild/protobuf";

export function schedule(over: MessageInitShape<typeof ScheduleSchema> = {}): Schedule {
  return create(ScheduleSchema, {
    id: "s1",
    project: "p1",
    name: "Nightly build",
    kind: "script",
    run: "make build",
    cron: "0 8 * * *",
    timeoutS: 600,
    env: "dev",
    notify: "on_failure",
    state: "active",
    label: "Every day at 08:00",
    ...over,
  });
}

export function scheduleRun(over: MessageInitShape<typeof ScheduleRunSchema> = {}): ScheduleRun {
  return create(ScheduleRunSchema, { id: "r1", schedule: "s1", state: "succeeded", ...over });
}

export function machine(over: MessageInitShape<typeof MachineSchema> = {}): Machine {
  return create(MachineSchema, {
    id: "m1",
    name: "Studio",
    status: "approved",
    online: true,
    env: "dev",
    os: "darwin",
    ...over,
  });
}

export function credential(over: MessageInitShape<typeof CredentialInfoSchema> = {}): CredentialInfo {
  return create(CredentialInfoSchema, {
    kind: "env_var",
    name: "NPM_TOKEN",
    env: "dev",
    leaseS: 3600,
    ...over,
  });
}

/** A local wall-clock time as epoch milliseconds, so words like "Today, 9:30 AM" do not depend on the zone. */
export function at(year: number, month: number, day: number, hour = 0, minute = 0): number {
  return new Date(year, month - 1, day, hour, minute).getTime();
}
