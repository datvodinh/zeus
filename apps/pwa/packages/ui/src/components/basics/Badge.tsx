export function Badge({ count, testId }: { count: number; testId?: string }) {
  if (count <= 0) return null;
  return (
    <span className="badge" data-testid={testId}>
      {count}
    </span>
  );
}
