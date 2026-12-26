import { cx, Icon, IconButton, useLeave } from "@app/ui";
import { type CSSProperties, useEffect, useRef } from "react";
import { TabPage } from "../../components/chrome/Turning.tsx";
import { useHeight } from "../../hooks/page/useHeight.ts";
import { useWay } from "../../hooks/page/useWay.ts";
import { navigate } from "../../lib/router.ts";
import { keepTab, type Tab, tabs } from "./pages.ts";
import { SettingsBody } from "./SettingsPage.tsx";

const covered = () => document.querySelector(":is(.sheet, .menu, .pop):not(.leaving)") !== null;

export function Window({ tab, onClose }: { tab: Tab; onClose: () => void }) {
  const way = useWay(tabs.findIndex((t) => t.key === tab));
  const dim = useRef<HTMLDivElement>(null);
  const box = useRef<HTMLDivElement>(null);
  const { ref: body, height } = useHeight(tab);
  useLeave(dim);
  useLeave(box);
  useEffect(() => keepTab(tab), [tab]);
  useEffect(() => {
    const key = (e: KeyboardEvent) => {
      if (e.key !== "Escape" || e.defaultPrevented || covered()) return;
      e.preventDefault();
      onClose();
    };
    window.addEventListener("keydown", key);
    return () => window.removeEventListener("keydown", key);
  }, [onClose]);
  return (
    <>
      <div ref={dim} className="dim under-sheets" onClick={onClose} aria-hidden="true" />
      <div
        ref={box}
        className="swin"
        role="dialog"
        aria-modal="true"
        aria-label="Settings"
        style={{ "--turn": way } as CSSProperties}
        data-testid="settings"
      >
        <b className="shead t-strong">{tabs.find((t) => t.key === tab)?.label}</b>
        <IconButton
          icon="x"
          label="Close"
          hint="Close (Esc)"
          size={15}
          onClick={onClose}
          className="shut"
          testId="settings-close"
        />
        <div className="stabs" role="tablist" aria-label="Settings">
          {tabs.map((t) => (
            <button
              key={t.key}
              type="button"
              role="tab"
              aria-selected={t.key === tab}
              className={cx("stab", t.key === tab && "on")}
              onClick={() => navigate(`/settings/${t.key}`, true)}
              data-testid={`go-${t.key}`}
            >
              <Icon name={t.icon} size={21} weight={1.8} />
              <span>{t.label}</span>
            </button>
          ))}
        </div>
        <div className="sethold" style={height ? { height } : undefined}>
          <TabPage
            key={tab}
            ref={body}
            way={way}
            className={cx("setpage form", `s-${tab}`)}
            role="tabpanel"
            aria-label={tabs.find((t) => t.key === tab)?.label}
            data-testid={`settings-${tab}`}
          >
            <SettingsBody tab={tab} />
          </TabPage>
        </div>
      </div>
    </>
  );
}
