import type { CredentialInfo } from "@app/protocol";
import { Row, Rows } from "@app/ui";
import { useState } from "react";
import { Gone } from "../../components/chrome/Gone.tsx";
import { Page } from "../../components/chrome/Page.tsx";
import { SavedWords } from "../../components/form/SavedField.tsx";
import { WordRows } from "../../components/form/WordRows.tsx";
import { MachinesSheet, machineWords } from "../../components/machines/MachinesSheet.tsx";
import { useWideWindow } from "../../hooks/page/useWide.ts";
import { useClient } from "../../hooks/useClient.ts";
import { connectionId, credentials, useConnections } from "../../hooks/useConnections.ts";
import { later } from "../../lib/later.ts";
import { navigate } from "../../lib/router.ts";
import { toast } from "../../lib/toast.ts";
import { AllowedIn } from "./AllowedIn.tsx";
import { ValueSheet } from "./ValueSheet.tsx";
import { firstLine, hostsOf, type Value } from "./words.ts";

const HOME = "/machines/connections";

type Patch = Partial<Pick<CredentialInfo, "description" | "hosts" | "machines">>;

export function ConnectionScreen({ name }: { name: string }) {
  const wide = useWideWindow();
  const { list, loaded } = useConnections();
  const c = list.find((x) => x.name === name);
  const back = wide ? undefined : HOME;
  if (!c) return loaded ? <Gone what="Connection" home={HOME} /> : <Page title={name} back={back} />;
  return (
    <Page title={c.name} sub={c.hosts[0] ?? firstLine(c.description)} back={back} testId="connection-detail">
      <Body key={c.name} c={c} />
    </Page>
  );
}

function Body({ c }: { c: CredentialInfo }) {
  const cl = useClient();
  const [key, setKey] = useState<string>();
  const [where, setWhere] = useState(false);
  const save = async (patch: Patch, values: Value[] = []) => {
    const next = { ...c, ...patch };
    const all = (credentials.now(cl) ?? []).map((x) => (x.kind === c.kind && x.name === c.name ? next : x));
    const { kind, name, provider, description, hosts, machines } = next;
    await credentials.change(cl, all, () =>
      cl.request("credentialSet", {
        kind,
        name,
        provider,
        value: "",
        expiresMs: 0n,
        description,
        hosts,
        machines,
        values,
      }),
    );
    if (values.length > 0) await credentials.read(cl);
  };
  const put = (patch: Patch) => void save(patch).catch((e: Error) => toast(e.message));
  const remove = () => {
    navigate(HOME, true, true);
    later(connectionId(c.name), "Deleted", async () => {
      await cl.request("credentialRevoke", { kind: c.kind, name: c.name, delete: true });
      await credentials.read(cl);
    });
  };
  return (
    <>
      <SavedWords
        label="What it is for"
        value={c.description}
        needed
        onSave={(description) => put({ description })}
        testId="conn-about"
      />
      <Rows head="Values" testId="conn-keys">
        {c.keys.map((k) => (
          <Row
            key={k.key}
            label={k.key}
            value={<span className="num">{`••••${k.hint}`}</span>}
            mono
            onClick={() => setKey(k.key)}
            testId="conn-key-row"
          />
        ))}
        <Row label="Add a Value" onClick={() => setKey("")} testId="conn-add-value" />
      </Rows>
      <Rows head="Goes to" testId="conn-where">
        <WordRows
          words={c.hosts}
          add="api.example.com"
          onAdd={(word) => {
            put({ hosts: [...new Set([...c.hosts, ...hostsOf(word)])] });
            return true;
          }}
          onRemove={(word) => put({ hosts: c.hosts.filter((h) => h !== word) })}
          testIds={{ word: "conn-host", add: "conn-hosts" }}
        />
      </Rows>
      <AllowedIn c={c} />
      <div className="rows">
        <Row
          label="Machines"
          value={machineWords(c.machines)}
          go
          onClick={() => setWhere(true)}
          testId="scope-machines"
        />
      </div>
      <div className="rows">
        <Row label="Delete" danger onClick={remove} testId="delete" />
      </div>
      {key !== undefined && (
        <ValueSheet
          keys={c.keys.map((k) => k.key)}
          name={key}
          onSave={(values) => save({}, values)}
          onClose={() => setKey(undefined)}
        />
      )}
      {where && (
        <MachinesSheet
          title="Machines"
          chosen={c.machines}
          onChange={(machines) => put({ machines })}
          onClose={() => setWhere(false)}
        />
      )}
    </>
  );
}
