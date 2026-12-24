import { ButtonHTMLAttributes, forwardRef } from "react";
import clsx from "clsx";
import { Icon } from "@/components/common/icon/Icon";

interface IconButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  icon: string;
  /** Required: an icon-only button needs an accessible name. */
  label: string;
}

export const IconButton = forwardRef<HTMLButtonElement, IconButtonProps>(function IconButton(
  { icon, label, className, type = "button", ...rest },
  ref,
) {
  return (
    <button
      ref={ref}
      type={type}
      aria-label={label}
      className={clsx(
        "inline-flex items-center justify-center w-8 h-8 rounded-full",
        "text-light-on-surface-variant hover:bg-light-surface-container hover:text-light-on-surface",
        "focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-light-primary",
        "transition-colors duration-state-change ease-state-change",
        className,
      )}
      {...rest}
    >
      <Icon name={icon} className="text-[20px]" />
    </button>
  );
});
