import { Button } from "@app/ui";
import { Intro } from "../Intro.tsx";

export function FirstMachine({
  joined,
  onAdd,
  onNext,
  onSkip,
}: {
  joined: boolean;
  onAdd: () => void;
  onNext: () => void;
  onSkip: () => void;
}) {
  return (
    <Intro
      testId="pair"
      item="laptop"
      title="Add your first machine"
      words="Any Mac, Linux box or Windows PC."
      foot={
        <>
          <Button main wide onClick={onAdd} testId="add-first-machine">
            Add a Machine
          </Button>
          {joined ? (
            <Button clear wide onClick={onNext} testId="continue">
              Continue
            </Button>
          ) : (
            <Button clear wide onClick={onSkip} testId="skip">
              Not Now
            </Button>
          )}
        </>
      }
    />
  );
}
