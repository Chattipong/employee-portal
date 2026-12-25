import { Link, useNavigate } from "react-router-dom";
import { Icon } from "@/components/common";
import { EditProfileForm } from "@/components/features/profile/edit/EditProfileForm";
import { ProfileError } from "@/components/features/profile/ProfileError";
import { EditProfileSkeleton } from "@/components/features/profile/edit/EditProfileSkeleton";
import { PATH } from "@/config/path";
import { useInitProfileForm } from "@/hooks/profile/useInitProfileForm";
import { useSaveProfile } from "@/hooks/profile/useSaveProfile";
import { getApiErrorMessage } from "@/utils/axios";

export default function EditProfilePage() {
  const navigate = useNavigate();
  const { profile, formValues, isPending, error, refetch } = useInitProfileForm();
  const { save, isSaving, isUploadingPhoto } = useSaveProfile(profile);

  if (isPending) return <EditProfileSkeleton />;
  if (!profile || !formValues) return <ProfileError message={getApiErrorMessage(error)} onRetry={() => void refetch()} />;

  return (
    <div className="w-full max-w-4xl mx-auto flex flex-col gap-gutter-lg">
      <div className="flex items-center gap-gutter-sm">
        <Link
          to={PATH.PROFILE}
          aria-label="Back to My Profile"
          className="inline-flex items-center justify-center w-9 h-9 rounded-full text-light-on-surface-variant hover:bg-light-surface-container focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-light-primary"
        >
          <Icon name="arrow_back" className="text-[20px]" />
        </Link>
        <div>
          <h1 className="font-headline text-headline-lg text-light-on-surface">Edit profile</h1>
          <p className="font-body text-body-sm text-light-on-surface-variant">
            Update your profile details in one form. Changing your email requires password confirmation.
          </p>
        </div>
      </div>
      <EditProfileForm
        profile={profile}
        defaultValues={formValues}
        isLoading={isSaving}
        isUploadingPhoto={isUploadingPhoto}
        onSubmit={(data, photo) => void save(data, photo)}
        onCancel={() => navigate(PATH.PROFILE)}
      />
    </div>
  );
}
