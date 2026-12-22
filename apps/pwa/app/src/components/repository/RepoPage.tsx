import { Icon } from "@app/ui";
import { type ReactNode, useEffect, useRef } from "react";
import { createPortal } from "react-dom";
import type { RepoSearch } from "./useRepoSearch.ts";

/** The Repository page a phone chooses on, over the sheet it was opened from. */
export function RepoPage({
  search,
  onClose,
  children,
}: {
  search: RepoSearch;
  onClose: () => void;
  children: ReactNode;
}) {
  const page = useRef<HTMLDivElement>(null);
  useEffect(() => page.current?.focus(), []);
  // Escape closes this page alone, before the sheet under it hears the key.
  useEffect(() => {
    const k = (e: KeyboardEvent) => {
      if (e.key !== "Escape") return;
      e.stopImmediatePropagation();
      onClose();
    };
    window.addEventListener("keydown", k, true);
    return () => window.removeEventListener("keydown", k, true);
  }, [onClose]);
  return createPortal(
    <div
      className="rppage"
      ref={page}
      role="dialog"
      aria-modal="true"
      aria-label="Repository"
      tabIndex={-1}
      data-testid="repo-page"
    >
      <div className="rptop">
        <button
          type="button"
          className="gbtn glass"
          aria-label="Back"
          onClick={onClose}
          data-testid="repo-back"
        >
          <Icon name="chevL" size="s" />
        </button>
        <b>Repository</b>
        <span />
      </div>
      <div className="rpfield edit">
        <Icon name="search" size="s" />
        <input
          type="text"
          aria-label="Search repositories"
          autoComplete="off"
          autoCapitalize="none"
          spellCheck={false}
          enterKeyHint="done"
          placeholder="Search, or paste a GitHub link"
          value={search.query}
          onChange={(e) => search.setQuery(e.target.value)}
          onKeyDown={(e) => e.key === "Enter" && e.currentTarget.blur()}
          data-testid="repo-search"
        />
        {search.query && (
          <button type="button" aria-label="Clear" onClick={() => search.setQuery("")}>
            <Icon name="x" size="s" />
          </button>
        )}
      </div>
      {children}
    </div>,
    document.body,
  );
}
