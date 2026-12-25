import { Controller, useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { toast } from "react-toastify";
import axios from "axios";
import { z } from "zod";
import { Button, Dropdown, InputBox, Modal, SecondaryButton, TextArea } from "@/components/common";
import { CATALOG_TABS, CatalogKind, MAX_CATALOG_DESCRIPTION, MAX_CATALOG_NAME } from "@/constants/catalog";
import { useSaveCatalogItem } from "@/hooks/admin/useManageCatalog";
import { ICatalogItem } from "@/interface/IProfile";
import { getApiErrorMessage } from "@/utils/axios";

interface Props {
  kind: CatalogKind;
  /** Absent = add a new one. */
  item?: ICatalogItem & { departmentId?: string };
  /** For positions: where a position can belong. */
  departments: ICatalogItem[];
  onClose: () => void;
  onCreated?: () => void;
}

const capital = (s: string) => s[0].toUpperCase() + s.slice(1);

/** Add or edit a skill, department or position. */
export function CatalogDialog({ kind, item, departments, onClose, onCreated }: Props) {
  const { singular } = CATALOG_TABS[kind];
  const isPosition = kind === "positions";
  const save = useSaveCatalogItem(kind);
  const schema = z.object({
    name: z
      .string()
      .trim()
      .min(1, `${capital(singular)} name is required`)
      .max(MAX_CATALOG_NAME, `${capital(singular)} name must be at most ${MAX_CATALOG_NAME} characters`),
    description: z.string().trim().max(MAX_CATALOG_DESCRIPTION, `Description must be at most ${MAX_CATALOG_DESCRIPTION} characters`),
    departmentId: isPosition ? z.string().min(1, "Department is required") : z.string(),
  });
  type Values = z.infer<typeof schema>;
  const {
    register,
    control,
    handleSubmit,
    setError,
    formState: { errors },
  } = useForm<Values>({
    resolver: zodResolver(schema),
    defaultValues: { name: item?.name ?? "", description: item?.description ?? "", departmentId: item?.departmentId ?? "" },
  });
  const title = `${item ? "Edit" : "Add"} ${singular}`;

  const onSubmit = (v: Values) =>
    save.mutate(
      // a position never moves to another department
      { id: item?.id, name: v.name, description: v.description, departmentId: isPosition && !item ? v.departmentId : undefined },
      {
        onSuccess: () => {
          toast.success(`${item ? "Updated" : "Added"} ${singular} success`);
          if (!item) onCreated?.();
          onClose();
        },
        onError: (err) => {
          if (axios.isAxiosError(err) && err.response?.status === 409)
            setError("name", { message: `${capital(singular)} name already exists` });
          else toast.error(getApiErrorMessage(err) ?? `Could not save the ${singular}, please try again`);
        },
      },
    );

  return (
    <Modal title={title} onClose={onClose}>
      <form noValidate onSubmit={handleSubmit(onSubmit)} className="flex flex-col gap-gutter-md">
        {isPosition && (
          <InputBox id="catalog-department" label="Department" required error={errors.departmentId?.message}>
            <Controller
              name="departmentId"
              control={control}
              render={({ field }) => {
                const options = departments.filter((d) => d.isActive || d.id === item?.departmentId);
                return (
                  <Dropdown
                    id="catalog-department"
                    menuPlacement="auto"
                    isDisabled={Boolean(item)}
                    isError={Boolean(errors.departmentId)}
                    errorId="catalog-department-error"
                    options={options}
                    value={options.find((d) => d.id === field.value) ?? null}
                    getOptionLabel={(d) => d.name}
                    getOptionValue={(d) => d.id}
                    placeholder="Select a department"
                    noOptionsMessage={() => "No departments yet"}
                    onChange={(d) => field.onChange(d?.id ?? "")}
                    onBlur={field.onBlur}
                  />
                );
              }}
            />
          </InputBox>
        )}
        <InputBox
          label={`${capital(singular)} name`}
          required
          maxLength={MAX_CATALOG_NAME}
          error={errors.name?.message}
          {...register("name")}
        />
        <InputBox id="catalog-description" label="Description" error={errors.description?.message}>
          <TextArea
            id="catalog-description"
            rows={2}
            placeholder="Optional short description"
            isError={Boolean(errors.description)}
            errorId="catalog-description-error"
            {...register("description")}
          />
        </InputBox>
        <footer className="flex items-center justify-end gap-gutter-sm pt-gutter-sm">
          <SecondaryButton onClick={onClose}>Cancel</SecondaryButton>
          <Button type="submit" loading={save.isPending} loadingText="Saving...">
            {item ? "Save" : title}
          </Button>
        </footer>
      </form>
    </Modal>
  );
}
