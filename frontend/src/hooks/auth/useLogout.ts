import { useCallback } from "react";
import { useNavigate } from "react-router-dom";
import { useQueryClient } from "@tanstack/react-query";
import { loggedOut, selectRefreshToken } from "@/slices/authSlice";
import { userApi } from "@/utils/axios";
import { useAppDispatch, useAppSelector } from "@/hooks/redux";
import { PATH } from "@/config/path";

export const useLogout = () => {
  const dispatch = useAppDispatch();
  const refreshToken = useAppSelector(selectRefreshToken);
  const qc = useQueryClient();
  const navigate = useNavigate();
  return useCallback(() => {
    // Revoke on the server, but never make the user wait for (or fail on) it.
    if (refreshToken) void userApi.post("/api/v1/auth/logout", { refresh_token: refreshToken }).catch(() => undefined);
    dispatch(loggedOut());
    qc.clear(); // never keep one user's data around for the next
    navigate(PATH.login, { replace: true });
  }, [dispatch, qc, navigate, refreshToken]);
};
