import { useMutation, useQueryClient } from "@tanstack/react-query";
import { userApi } from "@/utils/axios";
import { IProfile } from "@/interface/IProfile";
import { IChangeEmailRequest, IContactUpdate, IMe } from "@/interface/IProfileForm";
import { PROFILE_KEY } from "@/constants/queryKeys";
import { CHANGE_EMAIL_PATH } from "@/constants/api";

/** Each profile endpoint returns the fresh profile: put it straight in the cache. */
const useProfileWrite = <T,>(send: (input: T) => Promise<{ data: IProfile }>) => {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async (input: T) => (await send(input)).data,
    onSuccess: (profile) => qc.setQueryData(PROFILE_KEY, profile),
  });
};

export const useUpdateContact = () =>
  useProfileWrite((body: IContactUpdate) => userApi.patch<IProfile>("/api/v1/profile/me", body));

export const useUpdateSkills = () =>
  useProfileWrite((skillIds: string[]) => userApi.put<IProfile>("/api/v1/profile/me/skills", { skillIds }));

export const useUploadPhoto = () =>
  useProfileWrite((file: File) => {
    const form = new FormData();
    form.append("photo", file);
    return userApi.put<IProfile>("/api/v1/profile/me/photo", form);
  });

export const useChangeEmail = () => {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async (body: IChangeEmailRequest) => (await userApi.patch<IMe>(CHANGE_EMAIL_PATH, body)).data,
    onSuccess: (me) => qc.setQueryData<IProfile>(PROFILE_KEY, (p) => (p ? { ...p, email: me.email } : p)),
  });
};
