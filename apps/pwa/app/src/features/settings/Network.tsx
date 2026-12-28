import { NetworkSettingsSchema } from "@app/protocol";
import { Row, Rows, Toggle } from "@app/ui";
import { create } from "@bufbuild/protobuf";
import { useState } from "react";
import { WordRows } from "../../components/form/WordRows.tsx";
import { useSettings } from "../../hooks/useSettings.ts";
import { toast } from "../../lib/toast.ts";

export function Network() {
  const { s, put } = useSettings();
  const [wrong, setWrong] = useState("");
  if (!s) return null;
  const blocked = s.network?.blocked ?? [];
  const onlyListedHosts = s.network?.onlyListedHosts ?? false;
  const send = (patch: { blocked?: string[]; onlyListedHosts?: boolean }) =>
    put({ network: create(NetworkSettingsSchema, { blocked, onlyListedHosts, ...patch }) });
  const quietly = (patch: Parameters<typeof send>[0]) =>
    void send(patch).catch((e: Error) => toast(e.message));
  const add = async (host: string) => {
    setWrong("");
    if (blocked.includes(host)) return true;
    try {
      await send({ blocked: [...blocked, host] });
      return true;
    } catch (e) {
      setWrong((e as Error).message);
      return false;
    }
  };
  return (
    <>
      <Rows
        head="Blocked websites"
        note={
          wrong && (
            <span className="red" role="alert" data-testid="add-host-error">
              {wrong}
            </span>
          )
        }
        testId="blocked-hosts"
      >
        <WordRows
          words={blocked}
          add="Add a website"
          onAdd={add}
          onRemove={(host) => quietly({ blocked: blocked.filter((x) => x !== host) })}
          testIds={{ word: "blocked-host", add: "add-host" }}
        />
      </Rows>
      <Rows>
        <Row
          label="Block every website"
          sub="Except models, code and packages"
          right={
            <Toggle
              on={onlyListedHosts}
              label="Block every website"
              onChange={(v) => quietly({ onlyListedHosts: v })}
              testId="only-listed-hosts"
            />
          }
        />
      </Rows>
    </>
  );
}
