import { ReactNode } from "react";
import clsx from "clsx";
import { Icon } from "@/components/common/icon/Icon";

type Variant = "error" | "warning";

const STYLE: Record<Variant, { box: string; icon: string; glyph: string; role: "alert" | "status" }> = {
  error: {
    box: "bg-light-error-container text-light-on-error-container border-light-error/20",
    icon: "text-light-error",
    glyph: "error",
    role: "alert",
  },
  warning: {
    box: "bg-warning-container text-on-warning-container border-warning/20",
    icon: "text-warning",
    glyph: "schedule",
    role: "status",
  },
};

export function Alert({ variant, children }: { variant: Variant; children: ReactNode }) {
  const s = STYLE[variant];
  return (
    <div
      role={s.role}
      aria-live={s.role === "alert" ? "assertive" : "polite"}
      className={clsx("flex items-start gap-gutter-sm p-3 rounded border", s.box)}
    >
      <Icon name={s.glyph} className={clsx("text-[20px] shrink-0 mt-0.5", s.icon)} />
      <p className="font-body text-body-sm">{children}</p>
    </div>
  );
}
