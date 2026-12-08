export function QuietLine({ text }: { text: string }) {
  return (
    <p className="t-fn l2" style={{ textAlign: "center", padding: "4px 0" }} data-testid="quiet-line">
      {text}
    </p>
  );
}
