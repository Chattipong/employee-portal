import { useMutation } from "@tanstack/react-query";
import { ILoginRequest, ILoginResponse } from "@/interface/IAuth";
import { tokensReceived } from "@/slices/authSlice";
import { userApi, isUnauthorized } from "@/utils/axios";
import { useAppDispatch } from "@/hooks/redux";

export const INVALID_CREDENTIALS_MESSAGE = "Invalid email or password";
export const GENERIC_LOGIN_ERROR = "Something went wrong, please try again";

/** Same message for every credential failure, as the server does. */
export function loginErrorMessage(err: unknown): string {
  return isUnauthorized(err) ? INVALID_CREDENTIALS_MESSAGE : GENERIC_LOGIN_ERROR;
}

export const useLoginMutation = () => {
  const dispatch = useAppDispatch();
  return useMutation<ILoginResponse, unknown, ILoginRequest>({
    mutationFn: (body) => userApi.post<ILoginResponse>("/api/v1/auth/login", body).then((r) => r.data),
    onSuccess: (data) => {
      dispatch(tokensReceived({ accessToken: data.access_token, refreshToken: data.refresh_token }));
    },
  });
};
