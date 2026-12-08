export function Toast({ text, action, onAction }: { text: string; action?: string; onAction?: () => void }) {
  return (
    <div className="hud glass toast" role="status" data-testid="toast">
      {text}
      {action && (
        <button type="button" className="mbtn" onClick={onAction}>
          {action}
        </button>
      )}
    </div>
  );
}
