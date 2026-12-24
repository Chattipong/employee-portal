import { forwardRef, InputHTMLAttributes, ReactNode } from "react";
import clsx from "clsx";

export type InputProps = InputHTMLAttributes<HTMLInputElement> & {
  startAdornment?: ReactNode;
  endAdornment?: ReactNode;
  isError?: boolean;
  /** id of the element describing the error (aria-describedby). */
  errorId?: string;
};

/** The bare input box: border, focus ring, error state, optional adornments. */
const TextField = forwardRef<HTMLInputElement, InputProps>(function TextField(
  { startAdornment, endAdornment, isError, errorId, className, ...props },
  ref,
) {
  return (
    <div className="relative flex items-center w-full">
      {startAdornment && (
        <span className="absolute left-3 inset-y-0 flex items-center text-light-on-surface-variant">
          {startAdornment}
        </span>
      )}
      <input
        ref={ref}
        aria-invalid={isError || undefined}
        aria-describedby={isError ? errorId : undefined}
        className={clsx(
          "w-full py-2.5 rounded border bg-light-surface-container-lowest text-light-on-surface",
          "font-body text-body-md placeholder:text-light-on-surface-variant/60",
          "focus:ring-2 focus:outline-none transition-colors duration-state-change ease-state-change",
          "read-only:bg-light-surface-container-low read-only:text-light-on-surface-variant",
          "disabled:bg-light-surface-container-low disabled:text-light-on-surface-variant disabled:cursor-not-allowed",
          startAdornment ? "pl-10" : "pl-3.5",
          endAdornment ? "pr-11" : "pr-3.5",
          isError
            ? "border-light-error focus:border-light-error focus:ring-light-error/20"
            : "border-light-outline-variant focus:border-light-primary focus:ring-light-primary/20",
          className,
        )}
        {...props}
      />
      {endAdornment && (
        <span className="absolute right-1.5 inset-y-0 flex items-center text-light-on-surface-variant">
          {endAdornment}
        </span>
      )}
    </div>
  );
});

export { TextField };
