import type { CredentialInfo } from "@app/protocol";
import { useState } from "react";
import { Back } from "../../components/chrome/Back.tsx";
import { Gb } from "../../components/chrome/Gb.tsx";
import { Mg } from "../../components/chrome/Mg.tsx";
import { SearchField } from "../../components/chrome/SearchField.tsx";
import { Tbar } from "../../components/chrome/Tbar.tsx";
import { AddCredentialSheet } from "../../components/credentials/AddCredentialSheet.tsx";
import { Mochi } from "../../components/mochi/Mochi.tsx";
import { useLoad } from "../../hooks/useClient.ts";
import { useNow } from "../../hooks/useNow.ts";
import { usePress } from "../../hooks/usePress.ts";
import { useWide } from "../../hooks/useWide.ts";
import { navigate } from "../../lib/router.ts";
import { CredentialDetail } from "./CredentialDetail.tsx";
import { keyOf, kindName } from "./credentials.ts";

// Credentials: grouped by environment, detail with lease bars and scope, and the Add a Credential sheet.
export function CredentialsScreen({ sel, adding = 0 }: { sel?: string; adding?: number }) {
  const creds = useLoad((c) => c.call("credentialList", {}, "credentials"), [sel]);
  const now = useNow(30000);
  const [q, setQ] = useState("");
  const [add, setAdd] = useState(false);
  // The Machines page's plus, outside this page.
  usePress(adding, () => setAdd(true));
  const wide = useWide();
  const list = (creds.data?.credentials ?? []).filter((c) => c.name.toLowerCase().includes(q.toLowerCase()));
  const groups: [string, CredentialInfo[]][] = [
    ["Accounts", list.filter((c) => !c.env)],
    ["Dev", list.filter((c) => c.env === "dev")],
    ["Staging", list.filter((c) => c.env === "staging")],
    ["Prod", list.filter((c) => c.env === "prod")],
  ];
  const cur = sel ? list.find((c) => keyOf(c) === sel) : wide ? list[0] : undefined;
  const toolbar = (
    <>
      <Mg
        items={[
          {
            icon: "plus",
            label: "Add a Credential",
            show: wide,
            onClick: () => setAdd(true),
            testId: "add-credential",
          },
        ]}
      />
      <SearchField value={q} onChange={setQ} />
    </>
  );
  return (
    <>
      <Tbar
        large={!wide && !cur}
        title={!wide && cur ? cur.name : "Credentials"}
        left={!wide && <Back to={cur ? "/machines/credentials" : "/settings"} />}
        right={
          wide
            ? toolbar
            : !cur && (
                <Gb
                  icon="plus"
                  label="Add a Credential"
                  onClick={() => setAdd(true)}
                  testId="add-credential"
                />
              )
        }
      />
      <div className="mcols">
        <div
          className={`mlist ${cur && !wide ? "hide-mob" : ""}`}
          style={{ width: 300 }}
          data-testid="credential-list"
        >
          {creds.data && list.length === 0 && !q && (
            <div className="empty-scene" data-testid="credentials-empty">
              <Mochi state="idle" size={160} />
              <b>No credentials yet</b>
            </div>
          )}
          {groups
            .filter(([, items]) => items.length)
            .map(([env, items]) => (
              <div key={env}>
                <div className="mh" style={wide ? { padding: "12px 10px 4px", fontSize: 11 } : undefined}>
                  {env}
                </div>
                <div className={wide ? undefined : "mrows"}>
                  {items.map((c) => {
                    const live = c.leases.filter((l) => Number(l.expiresMs) > now).length;
                    return (
                      <button
                        type="button"
                        key={keyOf(c)}
                        className={`mrow ${cur && keyOf(cur) === keyOf(c) ? "on" : ""}`}
                        style={{ alignItems: "center", width: "100%", textAlign: "left" }}
                        onClick={() => navigate(`/machines/credentials/${encodeURIComponent(keyOf(c))}`)}
                        data-testid="credential-row"
                      >
                        <span className="col" style={{ minWidth: 0 }}>
                          <b className="mono" style={{ fontSize: 12.5 }}>
                            {c.name}
                          </b>
                          <small>
                            {kindName[c.kind] ?? c.kind}
                            {c.kind === "connection" &&
                              ` · ${c.keys.length} ${c.keys.length === 1 ? "value" : "values"}`}
                            {" · "}
                            {live ? `Leased to ${live}` : "Not in use"}
                          </small>
                        </span>
                      </button>
                    );
                  })}
                </div>
              </div>
            ))}
        </div>
        {cur && (
          <div className={`mdet ${!sel && !wide ? "hide-mob" : ""}`}>
            <CredentialDetail c={cur} now={now} onChanged={creds.reload} />
          </div>
        )}
      </div>
      {add && (
        <AddCredentialSheet
          onClose={() => setAdd(false)}
          onSaved={(k) => {
            setAdd(false);
            creds.reload();
            navigate(`/machines/credentials/${encodeURIComponent(k)}`);
          }}
        />
      )}
    </>
  );
}
