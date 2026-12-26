import { Icon } from "@app/ui";
import { useRef, useState } from "react";

export function WordRows({
  words,
  add,
  onAdd,
  onRemove,
  testIds,
}: {
  words: string[];
  add: string;
  onAdd: (word: string) => boolean | Promise<boolean>;
  onRemove: (word: string) => void;
  testIds: { word: string; add: string };
}) {
  const [text, setText] = useState("");
  const tried = useRef("");
  const enter = async () => {
    const word = text.trim();
    tried.current = word;
    if (word && (await onAdd(word))) setText("");
  };
  return (
    <>
      {words.map((w) => (
        <div key={w} className="k-word" data-testid={testIds.word}>
          <span className="grow one mono">{w}</span>
          <button type="button" className="ib press" aria-label={`Remove ${w}`} onClick={() => onRemove(w)}>
            <Icon name="x" size={14} />
          </button>
        </div>
      ))}
      <label className="k-add">
        <input
          className="grow mono"
          aria-label={add}
          placeholder={add}
          value={text}
          autoCapitalize="off"
          spellCheck={false}
          onChange={(e) => setText(e.target.value)}
          onBlur={() => text.trim() !== tried.current && void enter()}
          onKeyDown={(e) => {
            if (e.key === "Enter") void enter();
          }}
          data-testid={testIds.add}
        />
      </label>
    </>
  );
}
