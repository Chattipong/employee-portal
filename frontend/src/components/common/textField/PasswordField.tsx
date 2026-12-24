import { forwardRef, useId, useState } from "react";
import { IconButton } from "@/components/common/button/IconButton";
import { InputBox, IInputBoxProps } from "./InputBox";
import { TextField } from "./TextField";

type PasswordFieldProps = Omit<IInputBoxProps, "type" | "children" | "endAdornment">;

/** Password input with a show/hide toggle. */
export const PasswordField = forwardRef<HTMLInputElement, PasswordFieldProps>(function PasswordField(
  { label, required, error, additionSuffix, containerClassName, id, ...rest },
  ref,
) {
  const auto = useId();
  const inputId = id ?? auto;
  const [visible, setVisible] = useState(false);
  return (
    <InputBox
      id={inputId}
      label={label}
      required={required}
      error={error}
      additionSuffix={additionSuffix}
      containerClassName={containerClassName}
    >
      <TextField
        ref={ref}
        id={inputId}
        type={visible ? "text" : "password"}
        isError={Boolean(error)}
        errorId={`${inputId}-error`}
        endAdornment={
          <IconButton
            icon={visible ? "visibility_off" : "visibility"}
            label={visible ? "Hide password" : "Show password"}
            aria-pressed={visible}
            onClick={() => setVisible((v) => !v)}
          />
        }
        {...rest}
      />
    </InputBox>
  );
});
