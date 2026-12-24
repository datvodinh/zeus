export function Marked({ text, q }: { text: string; q: string }) {
  const k = q.trim().toLowerCase();
  const at = k ? text.toLowerCase().indexOf(k) : -1;
  if (at < 0) return text;
  return (
    <>
      {text.slice(0, at)}
      <b className="hit">{text.slice(at, at + k.length)}</b>
      {text.slice(at + k.length)}
    </>
  );
}
