import { ReactNode } from "react";
import clsx from "clsx";
import { Icon } from "@/components/common/icon/Icon";

interface ChipProps {
  children: ReactNode;
  icon?: string;
  /** "neutral" = grey pill, "accent" = tinted pill (skills, position). */
  tone?: "neutral" | "accent";
  className?: string;
}

export function Chip({ children, icon, tone = "neutral", className }: ChipProps) {
  return (
    <span
      className={clsx(
        "inline-flex items-center gap-gutter-xs px-3 py-1 rounded-full font-label text-label-md",
        tone === "accent"
          ? "bg-light-secondary-container text-light-on-secondary-container"
          : "bg-light-surface-container text-light-on-surface-variant",
        className,
      )}
    >
      {icon && <Icon name={icon} className="text-[16px]" />}
      {children}
    </span>
  );
}
