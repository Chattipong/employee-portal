import { useQuery } from "@tanstack/react-query";
import { userApi } from "@/utils/axios";
import { IProfile } from "@/interface/IProfile";
import { PROFILE_KEY } from "@/constants/queryKeys";

/** The signed-in employee's profile. Shared by the header and the profile page. */
export const useProfile = () =>
  useQuery({
    queryKey: PROFILE_KEY,
    queryFn: async () => (await userApi.get<IProfile>("/api/v1/profile/me")).data,
  });
