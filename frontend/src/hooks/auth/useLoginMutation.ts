import { useMutation } from "@tanstack/react-query";
import { ILoginRequest, ILoginResponse } from "@/interface/IAuth";
import { tokensReceived } from "@/slices/authSlice";
import { userApi, isUnauthorized, isTooManyRequests } from "@/utils/axios";
import { useAppDispatch } from "@/hooks/redux";
import { GENERIC_LOGIN_ERROR, INVALID_CREDENTIALS_MESSAGE, TOO_MANY_ATTEMPTS_MESSAGE } from "@/constants/auth";

/** Same message for every credential failure, as the server does. */
export function loginErrorMessage(err: unknown): string {
  if (isTooManyRequests(err)) return TOO_MANY_ATTEMPTS_MESSAGE;
  return isUnauthorized(err) ? INVALID_CREDENTIALS_MESSAGE : GENERIC_LOGIN_ERROR;
}

export const useLoginMutation = () => {
  const dispatch = useAppDispatch();
  return useMutation<ILoginResponse, unknown, ILoginRequest>({
    mutationFn: (body) => userApi.post<ILoginResponse>("/api/v1/auth/login", body).then((r) => r.data),
    onSuccess: (data) => {
      dispatch(tokensReceived({ accessToken: data.accessToken, refreshToken: data.refreshToken }));
    },
  });
};
