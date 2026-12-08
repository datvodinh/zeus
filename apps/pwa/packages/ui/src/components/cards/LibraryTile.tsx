export function LibraryTile({
  name,
  kind,
  thread,
  preview,
  onClick,
}: {
  name: string;
  kind: string;
  thread: string;
  preview?: string;
  onClick?: () => void;
}) {
  const label = kind === "pr" ? "PR" : (name.split(".").pop() ?? kind).toUpperCase().slice(0, 4);
  return (
    <button
      type="button"
      className="mcard"
      onClick={onClick}
      style={{ textAlign: "left" }}
      data-testid="library-tile"
    >
      <div className="face">
        {preview ? (
          <img src={preview} alt="" style={{ width: "100%", height: "100%", objectFit: "cover" }} />
        ) : (
          <span className="t-t3 l3 mono">{label}</span>
        )}
      </div>
      <div className="t">
        <b>{name}</b>
      </div>
      <small>{thread}</small>
    </button>
  );
}
