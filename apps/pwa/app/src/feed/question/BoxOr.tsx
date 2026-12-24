import { Icon } from "@app/ui";
import { type ReactNode, useState } from "react";
import { draftOf } from "../../lib/drafts.ts";
import { actions, useActions } from "../actions/actions.ts";

export function BoxOr({
  id,
  stream,
  line,
  renderAsk,
  children,
}: {
  id: string | undefined;
  stream: string;
  line: string;
  renderAsk: (onTuck: () => void) => ReactNode;
  children: (tucked: ReactNode) => ReactNode;
}) {
  const { replying, editing } = useActions();
  const busy = replying?.stream === stream || editing?.stream === stream;
  const [seen, setSeen] = useState(id);
  const [tucked, setTucked] = useState(() => !!draftOf(stream));
  if (id !== seen) {
    setSeen(id);
    setTucked(!!draftOf(stream));
  }
  if (!id) return children(null);
  if (tucked || busy)
    return children(
      <button
        type="button"
        className="tucked"
        aria-expanded={false}
        onClick={() => {
          if (busy) actions.cancel();
          setTucked(false);
        }}
        data-testid="question-fold"
      >
        <span className="one grow">{line}</span>
        <Icon name="chevU" size={13} weight={2.6} />
      </button>,
    );
  return <div className="glass dock asks">{renderAsk(() => setTucked(true))}</div>;
}
