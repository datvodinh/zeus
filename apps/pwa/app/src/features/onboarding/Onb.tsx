import { Icon } from "@app/ui";
import { createContext, useContext } from "react";

const STEPS = 5;
/** Which of onboarding's five steps the page is (sign in is 1); none outside onboarding. */
export const OnbStep = createContext(0);

export function Onb({
  title,
  children,
  foot,
  testId,
  onBack,
  onSkip,
}: {
  title?: string;
  children: React.ReactNode;
  foot: React.ReactNode;
  testId: string;
  onBack?: () => void;
  onSkip?: () => void;
}) {
  const step = useContext(OnbStep);
  return (
    <div className="center-page dk">
      <div className="onb" data-testid={testId}>
        {(onBack ?? onSkip) && (
          <div className="onbhead">
            {onBack && (
              <button
                type="button"
                className="roundbtn"
                aria-label="Back"
                onClick={onBack}
                data-testid="back"
              >
                <Icon name="chevL" />
              </button>
            )}
            <span className="sp" />
            {onSkip && (
              <button type="button" className="plainbtn" onClick={onSkip} data-testid="skip">
                Skip
              </button>
            )}
          </div>
        )}
        {step > 0 && (
          <div className="col" style={{ gap: 6, marginBottom: 12 }}>
            <span className="t-fn l3" data-testid="onb-step">
              Step {step} of {STEPS}
            </span>
            <div className="steps">
              {Array.from({ length: STEPS }, (_, i) => (
                <i key={i} className={i + 1 < step ? "d" : i + 1 === step ? "n" : ""} />
              ))}
            </div>
          </div>
        )}
        {title && <h1>{title}</h1>}
        {children}
        <div className="foot">{foot}</div>
      </div>
    </div>
  );
}
