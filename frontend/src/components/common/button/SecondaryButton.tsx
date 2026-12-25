import { ButtonHTMLAttributes } from "react";
import clsx from "clsx";

/** Outlined button for secondary actions (Cancel, Change email...). */
export function SecondaryButton({ className, type = "button", ...rest }: ButtonHTMLAttributes<HTMLButtonElement>) {
  return (
    <button
      type={type}
      className={clsx(
        "inline-flex items-center justify-center gap-gutter-xs px-gutter-md py-2.5 rounded border border-light-outline-variant",
        "bg-light-surface-container-lowest text-light-on-surface font-label text-label-lg hover:bg-light-surface-container",
        "focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-light-primary",
        className,
      )}
      {...rest}
    />
  );
}
