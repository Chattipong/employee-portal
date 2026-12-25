import { useId } from "react";
import { Dropdown } from "../dropdown/Dropdown";

interface Props {
  value: number;
  options: number[];
  onChange: (size: number) => void;
}

/** "Show [10] rows per page" */
export function PageSizeSelect({ value, options, onChange }: Props) {
  const id = useId();
  return (
    <div className="flex items-center gap-gutter-sm">
      <label htmlFor={id}>Show</label>
      <Dropdown
        id={id}
        className="w-24"
        menuPlacement="auto"
        aria-label="Rows per page"
        options={options.map((size) => ({ value: size, label: String(size) }))}
        value={{ value, label: String(value) }}
        onChange={(option) => option && onChange(option.value)}
      />
      <span>rows per page</span>
    </div>
  );
}
