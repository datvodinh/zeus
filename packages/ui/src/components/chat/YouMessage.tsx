export function YouMessage({ text }: { text: string }) {
  return (
    <div className="me" data-testid="you-message">
      {text}
    </div>
  );
}
