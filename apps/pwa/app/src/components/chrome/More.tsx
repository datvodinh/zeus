export function More({ count, onClick, testId }: { count: number; onClick: () => void; testId: string }) {
  return (
    <button type="button" className="more rowpress t-sub t2 num" onClick={onClick} data-testid={testId}>
      {`${count} more`}
    </button>
  );
}
