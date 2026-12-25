const TAIL = 8;

export function Cut({ words }: { words: string }) {
  const at = words.length > TAIL * 2 ? words.length - TAIL : words.length;
  return (
    <span className="cut">
      <span className="one">{words.slice(0, at)}</span>
      {at < words.length && <span>{words.slice(at)}</span>}
    </span>
  );
}
