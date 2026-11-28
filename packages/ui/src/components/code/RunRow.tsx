export function RunRow({ time, result, onClick }: { time: string; result: string; onClick?: () => void }) {
  return (
    <button
      type="button"
      className="mcell"
      onClick={onClick}
      style={{ width: "100%", textAlign: "left" }}
      data-testid="run-row"
    >
      {time}
      <span className="v">{result}</span>
    </button>
  );
}
