import clsx from "clsx";
import { MainNav } from "./MainNav";

export const MOBILE_NAV_ID = "mobile-nav";

/**
 * Slides open below the header on small screens. It stays mounted so the height can
 * animate (grid row 0fr -> 1fr); while closed it is invisible, so it cannot be tabbed
 * into or read by screen readers.
 */
export function MobileNav({ open, onNavigate }: { open: boolean; onNavigate: () => void }) {
  return (
    <div
      id={MOBILE_NAV_ID}
      aria-hidden={!open}
      className={clsx(
        "md:hidden grid transition-[grid-template-rows,opacity,visibility] motion-reduce:transition-none",
        open
          ? "grid-rows-[1fr] opacity-100 visible duration-surface-enter ease-surface-enter"
          : "grid-rows-[0fr] opacity-0 invisible duration-surface-exit ease-surface-exit",
      )}
    >
      <div className="min-h-0 overflow-hidden">
        <div className="border-t border-light-outline-variant/60 bg-light-surface-container-lowest">
          <MainNav
            label="Mobile navigation"
            onNavigate={onNavigate}
            className="max-w-5xl mx-auto px-gutter-lg py-gutter-sm flex flex-col gap-gutter-xs"
          />
        </div>
      </div>
    </div>
  );
}
