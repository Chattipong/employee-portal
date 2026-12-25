import { UseFormReturn } from "react-hook-form";
import { Dropdown, InputBox } from "@/components/common";
import { ICatalogItem, IPosition } from "@/interface/IProfile";
import { FormSection } from "./FormSection";
import { ProfileFormValues } from "./formSchema";

interface Props {
  form: UseFormReturn<ProfileFormValues>;
  departments?: ICatalogItem[];
  positions?: IPosition[];
  failed: boolean;
}

/** Department and position come from the catalog; a position belongs to one department. */
export function OrgSection({ form, departments, positions, failed }: Props) {
  const { errors } = form.formState;
  const departmentId = form.watch("departmentId");
  const positionId = form.watch("positionId");
  const inDepartment = (positions ?? []).filter(
    (p) => p.departmentId === departmentId,
  );
  const ready = Boolean(departments && positions);

  // options arrive after mount, so both selects are controlled
  const set = (name: "departmentId" | "positionId", value: string) =>
    form.setValue(name, value, { shouldDirty: true, shouldValidate: true });

  return (
    <FormSection title="Department & position">
      {failed && (
        <p role="alert" className="font-body text-body-sm text-light-error">
          Departments are temporarily unavailable. You can still save your other
          changes.
        </p>
      )}
      <div className="grid grid-cols-1 md:grid-cols-2 gap-gutter-md">
        <InputBox id="department" label="Department">
          <Dropdown
            id="department"
            isDisabled={!ready}
            isLoading={!ready && !failed}
            options={departments ?? []}
            value={departments?.find((d) => d.id === departmentId) ?? null}
            getOptionLabel={(d) => d.name}
            getOptionValue={(d) => d.id}
            placeholder="Select a department"
            onChange={(d) => {
              set("departmentId", d?.id ?? "");
              set("positionId", ""); // the old position belongs to the old department
            }}
          />
        </InputBox>
        <InputBox
          id="position"
          label="Position"
          error={errors.positionId?.message}
        >
          <Dropdown
            id="position"
            isDisabled={!ready || !departmentId}
            isError={Boolean(errors.positionId)}
            errorId="position-error"
            options={inDepartment}
            value={inDepartment.find((p) => p.id === positionId) ?? null}
            getOptionLabel={(p) => p.name}
            getOptionValue={(p) => p.id}
            placeholder="Select a position"
            noOptionsMessage={() => "No positions in this department"}
            onChange={(p) => set("positionId", p?.id ?? "")}
          />
        </InputBox>
      </div>
    </FormSection>
  );
}
