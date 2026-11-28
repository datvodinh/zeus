export function Empty({ title }: { title: string }) {
  return (
    <div
      className="col"
      style={{
        alignItems: "center",
        justifyContent: "center",
        flex: 1,
        padding: 40,
        color: "var(--l3)",
        fontSize: 15,
      }}
      data-testid="empty"
    >
      {title}
    </div>
  );
}
