import { Icon } from "@app/ui";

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
        {title && <h1>{title}</h1>}
        {children}
        <div className="foot">{foot}</div>
      </div>
    </div>
  );
}
