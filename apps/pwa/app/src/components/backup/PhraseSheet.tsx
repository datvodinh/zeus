import { SecretSheet } from "./SecretSheet.tsx";

const testIds = { sheet: "phrase-sheet", copy: "phrase-copy", saved: "phrase-saved" };

export function PhraseSheet({ words, onSaved }: { words: string; onSaved: () => void }) {
  return (
    <SecretSheet
      title="Recovery Phrase"
      words="Keep these 12 words. You see them only once."
      secret={words}
      onSaved={onSaved}
      testIds={testIds}
    >
      <ol className="card phrase" data-testid="phrase-words">
        {words.split(" ").map((word, i) => (
          <li key={i}>
            <i className="num">{i + 1}</i>
            {word}
          </li>
        ))}
      </ol>
    </SecretSheet>
  );
}
