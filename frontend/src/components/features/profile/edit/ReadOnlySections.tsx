import { Icon, InputBox } from "@/components/common";
import { FormSection } from "./FormSection";

const lock = <Icon name="lock" className="text-[18px]" />;

function Locked({ label, value }: { label: string; value: string }) {
  return <InputBox label={label} value={value} disabled startAdornment={lock} />;
}

/** The legal name and employee code belong to HR: shown, never editable. */
export function ReadOnlySections(props: { employeeCode: string; firstName: string; lastName: string }) {
  return (
    <>
      <FormSection title="Legal name" description="Name and employee code can only be changed by HR">
        <div className="grid grid-cols-1 md:grid-cols-2 gap-gutter-md">
          <Locked label="Employee code" value={props.employeeCode} />
          <span className="hidden md:block" aria-hidden="true" />
          <Locked label="First name" value={props.firstName} />
          <Locked label="Last name" value={props.lastName} />
        </div>
      </FormSection>
    </>
  );
}
