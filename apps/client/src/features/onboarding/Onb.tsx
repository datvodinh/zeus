export function Onb({
  title,
  children,
  foot,
  testId,
}: {
  title?: string;
  children: React.ReactNode;
  foot: React.ReactNode;
  testId: string;
}) {
  return (
    <div className="center-page dk">
      <div className="onb" data-testid={testId}>
        {title && <h1>{title}</h1>}
        {children}
        <div className="foot">{foot}</div>
      </div>
    </div>
  );
}
