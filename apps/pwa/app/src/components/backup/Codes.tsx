export function Codes({ codes }: { codes: string[] }) {
  return (
    <ul className="card codes mono" data-testid="recovery-codes">
      {codes.map((c) => (
        <li key={c}>{c}</li>
      ))}
    </ul>
  );
}
