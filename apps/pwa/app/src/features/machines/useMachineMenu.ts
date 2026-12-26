import type { MachineVm } from "@app/client";
import type { Machine } from "@app/protocol";
import type { MoreItem } from "../../components/chrome/MoreMenu.tsx";
import { keepPictures, picturesOf } from "../../components/machines/snapshots.ts";
import { useClient } from "../../hooks/useClient.ts";
import { navigate } from "../../lib/router.ts";
import { machinePath } from "../../lib/window/desktop.ts";

export function useMachineMenu(
  m: MachineVm,
  info: Machine | undefined,
): { editor: MoreItem[]; pictures: MoreItem[] } {
  const c = useClient();
  const pictures = picturesOf(info);
  const runs = m.role !== "capability" && m.role !== "coordinator";
  return {
    editor:
      runs && info?.editor && m.online
        ? [
            {
              label: "Open in Editor",
              onClick: () => navigate(`${machinePath(m.id)}/editor`),
              testId: "hold-edit-machine",
            },
          ]
        : [],
    pictures: pictures
      ? [
          {
            label: pictures === "on" ? "Turn Off Screen Picture" : "Turn On Screen Picture",
            onClick: () => void keepPictures(c, m.id, pictures === "off"),
            testId: "machine-pictures",
          },
        ]
      : [],
  };
}
