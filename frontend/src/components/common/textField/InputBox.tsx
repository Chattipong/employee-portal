import { forwardRef, ReactNode, useId } from "react";
import clsx from "clsx";
import { FieldError } from "./FieldError";
import { InputProps, TextField } from "./TextField";

interface IInputBoxProps extends InputProps {
  label?: ReactNode;
  required?: boolean;
  /** Validation message shown under the field (also sets the error state). */
  error?: string;
  /** Content under the input (helper text, counter...). */
  additionSuffix?: ReactNode;
  /** A custom control in place of the default TextField. It must use `id`, and
   * `isError`/`errorId={`${id}-error`}` to match the error state. */
  children?: ReactNode;
  containerClassName?: string;
}

/**
 * Label + control (+ suffix) as one field, so forms only place fields and
 * never repeat the label/spacing markup. Pass `children` for custom controls.
 */
const InputBox = forwardRef<HTMLInputElement, IInputBoxProps>(function InputBox(
  { label, required, error, additionSuffix, children, containerClassName, id, ...rest },
  ref,
) {
  const auto = useId();
  const inputId = id ?? auto;
  const errorId = `${inputId}-error`;
  return (
    <div className={clsx("flex flex-col gap-gutter-xs", containerClassName)}>
      {label && (
        <label htmlFor={inputId} className="font-label text-label-md text-light-on-surface">
          {label}
          {required && !rest.readOnly && !rest.disabled && (
            <span className="text-light-error" aria-hidden="true">
              {" "}
              *
            </span>
          )}
        </label>
      )}
      {children ?? <TextField ref={ref} id={inputId} isError={Boolean(error)} errorId={errorId} {...rest} />}
      {error && <FieldError id={errorId}>{error}</FieldError>}
      {additionSuffix}
    </div>
  );
});

export { InputBox };
export type { IInputBoxProps };
