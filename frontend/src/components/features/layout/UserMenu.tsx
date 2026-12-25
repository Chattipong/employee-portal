import { useEffect, useRef, useState } from "react";
import { Avatar, Icon } from "@/components/common";

interface UserMenuProps {
  name: string;
  employeeCode: string;
  initials: string;
  photoUrl?: string;
  onSignOut: () => void;
}

export function UserMenu({ name, employeeCode, initials, photoUrl, onSignOut }: UserMenuProps) {
  const [open, setOpen] = useState(false);
  const root = useRef<HTMLDivElement>(null);

  // close on outside click and on Escape
  useEffect(() => {
    if (!open) return;
    const onDown = (e: MouseEvent) => {
      if (!root.current?.contains(e.target as Node)) setOpen(false);
    };
    const onKey = (e: KeyboardEvent) => e.key === "Escape" && setOpen(false);
    document.addEventListener("mousedown", onDown);
    document.addEventListener("keydown", onKey);
    return () => {
      document.removeEventListener("mousedown", onDown);
      document.removeEventListener("keydown", onKey);
    };
  }, [open]);

  return (
    <div ref={root} className="relative">
      <button
        type="button"
        aria-haspopup="menu"
        aria-expanded={open}
        onClick={() => setOpen((o) => !o)}
        className="flex items-center gap-gutter-sm px-2.5 py-1.5 rounded-full hover:bg-light-surface-container focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-light-primary transition-colors duration-state-change ease-state-change"
      >
        <Avatar src={photoUrl} initials={initials} name={name} className="w-8 h-8 text-label-md" />
        <span className="hidden sm:inline font-label text-label-lg text-light-on-surface">{name}</span>
        <Icon name="expand_more" className="text-[18px] text-light-on-surface-variant" />
      </button>

      {open && (
        <div
          role="menu"
          className="absolute right-0 mt-gutter-xs w-48 rounded-md bg-light-surface-container-lowest border border-light-outline-variant/60 shadow-lg py-1.5 z-40"
        >
          <div className="px-3.5 py-2 border-b border-light-outline-variant/40">
            <p className="font-label text-label-md text-light-on-surface">{name}</p>
            <p className="font-mono text-mono-sm text-light-on-surface-variant tabular-nums">{employeeCode}</p>
          </div>
          <button
            type="button"
            role="menuitem"
            onClick={onSignOut}
            className="w-full flex items-center gap-gutter-sm px-3.5 py-2 text-left font-body text-body-md text-light-on-surface hover:bg-light-surface-container focus-visible:outline-none focus-visible:bg-light-surface-container"
          >
            <Icon name="logout" className="text-[18px] text-light-on-surface-variant" />
            Sign out
          </button>
        </div>
      )}
    </div>
  );
}
