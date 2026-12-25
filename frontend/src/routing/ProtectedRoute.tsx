import { Navigate, Outlet, useLocation } from "react-router-dom";
import { useAppSelector } from "@/hooks/redux";
import { selectIsAuthenticated, selectUser } from "@/slices/authSlice";
import { canAccess, PATH } from "@/config/path";

/** Signed-in users only; remembers where they were headed. */
export function ProtectedRoute() {
  const authed = useAppSelector(selectIsAuthenticated);
  const location = useLocation();
  if (!authed) return <Navigate to={PATH.LOGIN} replace state={{ from: location.pathname }} />;
  return <Outlet />;
}

/** Login page: signed-in users are sent on to the app. */
export function GuestRoute() {
  const authed = useAppSelector(selectIsAuthenticated);
  if (authed) return <Navigate to={PATH.PROFILE} replace />;
  return <Outlet />;
}

/** Only users whose role matches `permission` (the server enforces it too); others go to their profile. */
export function RoleRoute({ permission }: { permission: string }) {
  const user = useAppSelector(selectUser);
  if (!canAccess(permission, user?.role)) return <Navigate to={PATH.PROFILE} replace />;
  return <Outlet />;
}
