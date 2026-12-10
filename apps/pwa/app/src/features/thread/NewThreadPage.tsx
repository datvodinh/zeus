import { Composer } from "@app/ui";
import { useEffect, useState } from "react";
import { Back } from "../../components/chrome/Back.tsx";
import { ModelCapsule } from "../../components/form/ModelCapsule.tsx";
import { ThreadsButton } from "../../components/thread/ThreadsButton.tsx";
import { useClient } from "../../hooks/useClient.ts";
import { usePlace } from "../../hooks/usePlace.ts";
import { pickHarnesses } from "../../lib/names.ts";
import { navigate } from "../../lib/router.ts";
import { toast } from "../../lib/toast.ts";
import { ScreenStrip } from "./ThreadBar.tsx";

/** New thread from the Overview's plus (the Apple apps' NewThreadPage): an empty thread page, the box focused. The
 * first message starts the thread in the project and its page takes this one's place; back leaves nothing behind. */
export function NewThreadPage({ project }: { project: string }) {
  const c = useClient();
  const place = usePlace();
  const [harness, setHarness] = useState("");
  const [model, setModel] = useState("");
  const [focus, setFocus] = useState(0);
  useEffect(() => setFocus(1), []);
  const send = async (text: string) => {
    try {
      const d = await c.call("threadSpawn", { project, goal: text, harness, model }, "threadDetail");
      navigate(`/t/${d.thread?.id ?? ""}`, true);
    } catch (e) {
      toast((e as Error).message);
      throw e;
    }
  };
  return (
    <>
      {place === "pane" && (
        <div className="tbar ptbar">
          <span className="tl" />
          <span className="tt" />
          <span className="tr">
            <ThreadsButton project={project} />
          </span>
        </div>
      )}
      <div className="thbar">
        <Back to={`/p/${project}/threads`} />
        <span className="tcap glass" data-testid="thread-capsule">
          <b data-testid="title">New thread</b>
        </span>
      </div>
      <div className="mcols" data-testid="new-thread-page">
        <div className="mdet mchat">
          <ScreenStrip queued onOpen={() => {}} />
          <div className="feed" />
          <Composer
            placeholder="Message thread"
            onSend={send}
            focusKey={focus}
            accessory={
              <ModelCapsule
                harness={harness}
                model={model}
                agents={pickHarnesses}
                onPick={(h, m) => {
                  setHarness(h);
                  setModel(m);
                  return Promise.resolve();
                }}
              />
            }
          />
        </div>
      </div>
    </>
  );
}
