import type { MachineVm } from "@app/client";
import type { Machine } from "@app/protocol";
import { useDesk } from "@app/ui";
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
  const wide = useDesk();
  const pictures = picturesOf(info);
  const runs = m.role !== "capability" && m.role !== "coordinator";
  return {
    editor:
      wide && runs && info?.editor && m.online
        ? [
            {
              label: "Open VS Code",
              onClick: () => navigate(`${machinePath(m.id)}/editor`),
              testId: "hold-edit-machine",
            },
          ]
        : [],
    pictures: pictures
      ? [
          {
            label: pictures === "on" ? "Hide Its Screen" : "Show Its Screen",
            onClick: () => void keepPictures(c, m.id, pictures === "off"),
            testId: "machine-pictures",
          },
        ]
      : [],
  };
}
