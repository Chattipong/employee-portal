import { Navigate, Outlet, useLocation } from "react-router-dom";
import { useAppSelector } from "@/hooks/redux";
import { selectIsAuthenticated } from "@/slices/authSlice";
import { PATH } from "@/config/path";

/** Signed-in users only; remembers where they were headed. */
export function ProtectedRoute() {
  const authed = useAppSelector(selectIsAuthenticated);
  const location = useLocation();
  if (!authed) return <Navigate to={PATH.login} replace state={{ from: location.pathname }} />;
  return <Outlet />;
}

/** Login page: signed-in users are sent on to the app. */
export function GuestRoute() {
  const authed = useAppSelector(selectIsAuthenticated);
  if (authed) return <Navigate to={PATH.home} replace />;
  return <Outlet />;
}
