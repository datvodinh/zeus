import { Icon } from "../basics/Icon.tsx";

export function ApprovalPointer({
  action,
  thread,
  status,
  onClick,
}: {
  action: string;
  thread: string;
  status?: string;
  onClick?: () => void;
}) {
  const done = status && status !== "pending";
  return (
    <button
      type="button"
      className="tool"
      onClick={onClick}
      data-testid="approval-pointer"
      style={{ width: "100%", textAlign: "left" }}
    >
      <span className="sp">
        {done
          ? status === "allowed"
            ? "Approved"
            : status === "denied"
              ? "Denied"
              : "Expired"
          : "Waiting for approval"}{" "}
        · {action}
        {thread && <span className="l2"> · {thread}</span>}
      </span>
      <Icon name="chevR" size="s" />
    </button>
  );
}
