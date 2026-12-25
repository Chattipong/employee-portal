import { useEffect, useState } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { Button, Card, SecondaryButton } from "@/components/common";
import {
  useDepartments,
  usePositions,
  useSkills,
} from "@/hooks/catalog/useCatalog";
import { IProfile } from "@/interface/IProfile";
import { fullName, initialsOf } from "@/utils/format";
import { ChangeEmailDialog } from "./ChangeEmailDialog";
import { ContactSection } from "./ContactSection";
import { ProfileFormValues, profileSchema, sameSkills } from "./formSchema";
import { OrgSection } from "./OrgSection";
import { PhotoField } from "./PhotoField";
import { ReadOnlySections } from "./ReadOnlySections";
import { SkillsSelector } from "./SkillsSelector";
import { UnsavedChangesGuard } from "./UnsavedChangesGuard";

interface IEditProfileFormProps {
  /** Read-only details: name, email and photo. */
  profile: IProfile;
  defaultValues: ProfileFormValues;
  isLoading?: boolean;
  isUploadingPhoto?: boolean;
  onSubmit: (data: ProfileFormValues, photo: File | null) => void;
  onCancel: () => void;
}

/** One form, one Save button. Loading and saving belong to the page. */
export function EditProfileForm({
  profile,
  defaultValues,
  isLoading,
  isUploadingPhoto = false,
  onSubmit,
  onCancel,
}: IEditProfileFormProps) {
  const form = useForm<ProfileFormValues>({
    resolver: zodResolver(profileSchema),
    defaultValues,
    mode: "onChange",
  });
  const {
    handleSubmit,
    reset,
    watch,
    setValue,
    formState: { errors },
  } = form;

  const [photo, setPhoto] = useState<File | null>(null);
  const [emailOpen, setEmailOpen] = useState(false);

  const skills = useSkills();
  const departments = useDepartments();
  const positions = usePositions();

  // take over newly saved data, but keep edits that are not saved yet
  useEffect(() => {
    reset(defaultValues, { keepDirtyValues: true });
  }, [defaultValues, reset]);

  // a new photo URL means the chosen file has been uploaded
  useEffect(() => {
    setPhoto(null);
  }, [profile.photoUrl]);

  // not formState.isDirty: the order of skills and surrounding spaces do not count
  const values = watch();
  const dirty =
    values.departmentId !== defaultValues.departmentId ||
    values.positionId !== defaultValues.positionId ||
    values.mobilePhone.trim() !== defaultValues.mobilePhone ||
    values.address.trim() !== defaultValues.address ||
    !sameSkills(values.skillIds, defaultValues.skillIds) ||
    photo !== null;
  const invalid = Object.keys(errors).length > 0;

  return (
    <>
      <form noValidate onSubmit={handleSubmit((data) => onSubmit(data, photo))}>
        <Card className="p-gutter-lg flex flex-col gap-gutter-lg">
          <header className="flex flex-col gap-gutter-xs">
            <h2 className="font-title text-title-lg text-light-on-surface">
              Personal information
            </h2>
            <p className="font-body text-body-sm text-light-on-surface-variant">
              Click your photo to upload a new one, or update your role, contact
              details, and skills below.
            </p>
          </header>

          <PhotoField
            currentUrl={profile.photoUrl || undefined}
            initials={initialsOf(profile)}
            name={fullName(profile)}
            file={photo}
            uploading={isUploadingPhoto}
            onSelect={setPhoto}
          />
          <ReadOnlySections
            employeeCode={profile.employeeCode}
            firstName={profile.firstName}
            lastName={profile.lastName}
          />
          <OrgSection
            form={form}
            departments={departments.data}
            positions={positions.data}
            failed={departments.isError || positions.isError}
          />
          <ContactSection
            form={form}
            email={profile.email}
            onChangeEmail={() => setEmailOpen(true)}
          />
          <SkillsSelector
            catalog={skills.data}
            loading={skills.isPending}
            failed={skills.isError}
            selected={values.skillIds}
            onChange={(ids) =>
              setValue("skillIds", ids, {
                shouldDirty: true,
                shouldValidate: true,
              })
            }
          />

          <footer className="pt-gutter-md border-t border-light-outline-variant/40 flex flex-wrap items-center justify-end gap-gutter-md">
            <div className="flex gap-gutter-sm">
              <SecondaryButton onClick={onCancel} disabled={isLoading}>
                Cancel
              </SecondaryButton>
              <Button
                type="submit"
                disabled={!dirty || invalid}
                loading={isLoading}
                loadingText="Saving..."
              >
                Save
              </Button>
            </div>
          </footer>
        </Card>
      </form>

      {/* outside the profile form: a form must not be nested in another */}
      {emailOpen && (
        <ChangeEmailDialog
          currentEmail={profile.email}
          onClose={() => setEmailOpen(false)}
        />
      )}
      <UnsavedChangesGuard when={dirty} />
    </>
  );
}
