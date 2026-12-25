import clsx from "clsx";
import Select, { GroupBase, Props as ReactSelectProps } from "react-select";

type DropdownProps<
  Option,
  IsMulti extends boolean,
  Group extends GroupBase<Option>,
> = ReactSelectProps<Option, IsMulti, Group> & {
  isError?: boolean;
  /** id of the element describing the error (aria-errormessage). */
  errorId?: string;
};

/**
 * react-select with the project's look (same box as TextField). Same props as react-select
 * (value, onChange, options, getOptionLabel, getOptionValue, isDisabled, isLoading...).
 * Pass `id` to link a <label htmlFor>; it is set on the focusable input.
 */
export function Dropdown<
  Option,
  IsMulti extends boolean = false,
  Group extends GroupBase<Option> = GroupBase<Option>,
>({
  id,
  isError,
  errorId,
  className,
  ...props
}: DropdownProps<Option, IsMulti, Group>) {
  return (
    <Select
      isSearchable={false}
      {...props}
      inputId={id}
      aria-invalid={isError || undefined}
      aria-errormessage={isError ? errorId : undefined}
      className={className}
      unstyled
      components={{ IndicatorSeparator: null, ...props.components }}
      classNames={{
        control: (s) =>
          clsx(
            "w-full min-h-[44px] px-3.5 rounded border font-body text-body-md",
            s.isFocused && "ring-2",
            isError
              ? clsx("border-light-error", s.isFocused && "ring-light-error/20")
              : clsx(
                  "border-light-outline-variant",
                  s.isFocused && "border-light-primary ring-light-primary/20",
                ),
            s.isDisabled &&
              "bg-light-surface-container-low text-light-on-surface-variant !cursor-not-allowed",
          ),
        valueContainer: () => "gap-gutter-xs",
        singleValue: (s) =>
          s.isDisabled
            ? "text-light-on-surface-variant"
            : "text-light-on-surface",
        placeholder: () => "text-light-on-surface-variant/60",
        dropdownIndicator: (s) => clsx("text-light-on-surface-variant pl-2", s.isDisabled && "opacity-40"),
        menu: () =>
          "mt-1 rounded border border-light-outline-variant bg-light-surface-container-lowest shadow-md overflow-hidden z-30",
        menuList: () => "p-gutter-xs",
        option: (s) =>
          clsx(
            "px-3 py-1.5 rounded-sm font-body text-body-sm cursor-pointer",
            s.isSelected
              ? "bg-light-primary text-light-on-primary"
              : s.isFocused
                ? "bg-light-secondary-container text-light-on-secondary-container"
                : "text-light-on-surface",
            s.isDisabled && "opacity-50 !cursor-not-allowed",
          ),
        noOptionsMessage: () =>
          "px-3 py-2 text-light-on-surface-variant font-body text-body-sm",
      }}
    />
  );
}
