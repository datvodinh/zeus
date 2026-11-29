import { Segmented } from "@app/ui";
import { useEffect, useState } from "react";
import { useClient, useLoad } from "../../hooks/useClient.ts";
import { useNow } from "../../hooks/useNow.ts";
import { toast } from "../../lib/toast.ts";

export function PairCommand() {
  const c = useClient();
  const [os, setOs] = useState(() =>
    /Win/.test(navigator.platform) ? 2 : /Mac/.test(navigator.platform) ? 0 : 1,
  );
  const [n, setN] = useState(0);
  const sc = useLoad(
    (c) => c.call("setupCodeCreate", { name: "", role: "computer", env: "dev" }, "setupCode"),
    [n],
  );
  const now = useNow(15000);
  useEffect(() => {
    if (sc.data && Number(sc.data.expiresMs) < now) setN((x) => x + 1);
  }, [sc.data, now]);
  void c;
  const cmd = sc.data ? (os === 2 ? sc.data.windowsCommand : sc.data.command) : "";
  const code = sc.data?.code ?? "";
  const i = cmd.indexOf(code);
  return (
    <div className="col" style={{ gap: 14 }} data-testid="pair-command">
      <div style={{ width: 300, maxWidth: "100%" }}>
        <Segmented
          options={["Mac", "Linux", "Windows"]}
          selected={os}
          onSelect={setOs}
          label="Operating system"
        />
      </div>
      <div className="cmdbox" data-testid="command">
        <span style={{ flex: 1 }}>
          {i >= 0 ? (
            <>
              {cmd.slice(0, i)}
              <b style={{ color: "#fff" }}>{code.split("#")[0]}</b>
              {cmd.slice(i + (code.split("#")[0]?.length ?? 0))}
            </>
          ) : (
            cmd
          )}
        </span>
        <button
          type="button"
          className="mbtn"
          onClick={() => {
            void navigator.clipboard?.writeText(cmd).then(() => toast("Copied"));
          }}
        >
          Copy
        </button>
      </div>
      <div className="row" style={{ gap: 10, fontSize: 13 }}>
        <span className="spin" />
        <span>Waiting…</span>
      </div>
      {sc.error && <p className="err">{sc.error}</p>}
    </div>
  );
}
