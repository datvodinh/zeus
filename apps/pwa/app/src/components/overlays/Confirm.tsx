import { Button, Sheet, useDesk } from "@app/ui";

export function Confirm({
  ask,
  words,
  act,
  onAct,
  onClose,
  testId = "confirm",
  actId = "confirm-yes",
}: {
  ask: string;
  words?: string;
  act: string;
  onAct: () => void;
  onClose: () => void;
  testId?: string;
  actId?: string;
}) {
  const desk = useDesk();
  const yes = (
    <Button main onClick={onAct} testId={actId}>
      {act}
    </Button>
  );
  if (desk)
    return (
      <Sheet title={ask} onClose={onClose} foot={yes} width={360} testId={testId}>
        {words && <p className="t-sub t2">{words}</p>}
      </Sheet>
    );
  return (
    <Sheet title={ask} bare onClose={onClose} testId={testId}>
      <p className="q">{ask}</p>
      {words && <p className="t-sub t2 center-text">{words}</p>}
      <div className="pair">
        <Button onClick={onClose}>Cancel</Button>
        {yes}
      </div>
    </Sheet>
  );
}
