import { useState } from "react";
import { toast } from "react-toastify";
import {
  ProfileFormValues,
  sameSkills,
} from "@/components/features/profile/edit/formSchema";
import { IProfile } from "@/interface/IProfile";
import { getApiErrorMessage } from "@/utils/axios";
import {
  useUpdateContact,
  useUpdateSkills,
  useUploadPhoto,
} from "./useProfileMutations";

/** Sends only what differs from the saved profile. */
export function useSaveProfile(profile?: IProfile) {
  const [isSaving, setSaving] = useState(false);
  const updateContact = useUpdateContact();
  const updateSkills = useUpdateSkills();
  const uploadPhoto = useUploadPhoto();

  const save = async (values: ProfileFormValues, photo: File | null) => {
    if (!profile) return;
    const orgChanged =
      values.departmentId !== profile.departmentId ||
      values.positionId !== profile.positionId;
    const contact = {
      // sent as a pair: the server checks they belong together
      ...(orgChanged && {
        departmentId: values.departmentId,
        positionId: values.positionId,
      }),
      ...(values.mobilePhone !== profile.mobilePhone && {
        mobilePhone: values.mobilePhone,
      }),
      ...(values.address !== profile.address && { address: values.address }),
    };

    setSaving(true);
    try {
      // one after another: if one fails, what was already saved stays saved
      if (Object.keys(contact).length > 0)
        await updateContact.mutateAsync(contact);
      if (!sameSkills(values.skillIds, profile.skillIds))
        await updateSkills.mutateAsync(values.skillIds);
      if (photo) await uploadPhoto.mutateAsync(photo);
      toast.success("Edit profile success");
    } catch (err) {
      toast.error(
        getApiErrorMessage(err) ??
          "Could not save your profile, please try again",
      );
    } finally {
      setSaving(false);
    }
  };

  return { save, isSaving, isUploadingPhoto: uploadPhoto.isPending };
}
