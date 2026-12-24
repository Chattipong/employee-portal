import { ButtonHTMLAttributes, forwardRef } from "react";
import clsx from "clsx";
import { Spinner } from "@/components/common/spinner/Spinner";

interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  loading?: boolean;
  /** Text shown while loading (defaults to the normal children). */
  loadingText?: string;
  fullWidth?: boolean;
}

export const Button = forwardRef<HTMLButtonElement, ButtonProps>(function Button(
  { loading = false, loadingText, fullWidth, disabled, className, children, type = "button", ...rest },
  ref,
) {
  return (
    <button
      ref={ref}
      type={type}
      disabled={disabled || loading}
      aria-busy={loading || undefined}
      className={clsx(
        "inline-flex items-center justify-center gap-gutter-sm px-gutter-lg py-2.5 rounded",
        "bg-light-primary text-light-on-primary font-label text-label-lg",
        "hover:bg-light-primary-container",
        "focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-light-primary",
        "focus-visible:ring-offset-2 focus-visible:ring-offset-light-surface-container-lowest",
        "disabled:opacity-70 disabled:cursor-not-allowed",
        "transition-colors duration-state-change ease-state-change",
        fullWidth && "w-full",
        className,
      )}
      {...rest}
    >
      {loading && <Spinner className="w-4 h-4 text-light-on-primary" />}
      <span>{loading && loadingText ? loadingText : children}</span>
    </button>
  );
});
