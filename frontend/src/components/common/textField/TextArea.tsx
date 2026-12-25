import { forwardRef, TextareaHTMLAttributes } from "react";
import clsx from "clsx";

type TextAreaProps = TextareaHTMLAttributes<HTMLTextAreaElement> & { isError?: boolean; errorId?: string };

/** Multi-line sibling of TextField. */
export const TextArea = forwardRef<HTMLTextAreaElement, TextAreaProps>(function TextArea(
  { isError, errorId, className, ...props },
  ref,
) {
  return (
    <textarea
      ref={ref}
      aria-invalid={isError || undefined}
      aria-describedby={isError ? errorId : undefined}
      className={clsx(
        "w-full px-3.5 py-2.5 rounded border bg-light-surface-container-lowest text-light-on-surface",
        "font-body text-body-md focus:ring-2 focus:outline-none",
        isError
          ? "border-light-error focus:border-light-error focus:ring-light-error/20"
          : "border-light-outline-variant focus:border-light-primary focus:ring-light-primary/20",
        className,
      )}
      {...props}
    />
  );
});
