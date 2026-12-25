import { forwardRef, SelectHTMLAttributes } from "react";
import clsx from "clsx";

type SelectFieldProps = SelectHTMLAttributes<HTMLSelectElement> & { isError?: boolean; errorId?: string };

/** Dropdown sibling of TextField. */
export const SelectField = forwardRef<HTMLSelectElement, SelectFieldProps>(function SelectField(
  { isError, errorId, className, ...props },
  ref,
) {
  return (
    <select
      ref={ref}
      aria-invalid={isError || undefined}
      aria-describedby={isError ? errorId : undefined}
      className={clsx(
        "w-full px-3.5 py-2.5 rounded border bg-light-surface-container-lowest text-light-on-surface",
        "font-body text-body-md focus:ring-2 focus:outline-none",
        "disabled:bg-light-surface-container-low disabled:text-light-on-surface-variant disabled:cursor-not-allowed",
        isError
          ? "border-light-error focus:border-light-error focus:ring-light-error/20"
          : "border-light-outline-variant focus:border-light-primary focus:ring-light-primary/20",
        className,
      )}
      {...props}
    />
  );
});
